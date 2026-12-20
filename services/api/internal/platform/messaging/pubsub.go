package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"bora/services/api/internal/platform/events"
)

const (
	retryDelay      = 10 * time.Second
	maxAttempts     = 5
	attemptHeader   = "x-bora-attempt"
	confirmTimeout  = 5 * time.Second
	defaultPrefetch = 10
)

// Subscription liga uma fila de tarefa a eventos da exchange bora.events.
type Subscription struct {
	Queue  string   // ex.: "email.otp"
	Events []string // nomes dos eventos, ex.: "identity.otp_requested.v1"
	// Workers é quantas mensagens o processo trata ao mesmo tempo (padrão 1).
	Workers int
	// Prefetch é quantas mensagens cada worker reserva (padrão 10). Use 1 em tarefa demorada:
	// o RabbitMQ derruba o canal de quem segura uma mensagem por mais de 30 minutos.
	Prefetch int
	// Handle pode receber o mesmo evento mais de uma vez. Erro faz a mensagem voltar
	// depois de retryDelay; na última tentativa ela vai para a fila <Queue>.dead.
	Handle func(ctx context.Context, e events.Envelope) error
}

// DeclareSubscription cria a fila, a de espera (<q>.retry) e a de mensagens mortas (<q>.dead).
func (c *Conn) DeclareSubscription(ctx context.Context, s Subscription) error {
	conn, err := c.Get(ctx)
	if err != nil {
		return err
	}
	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer func() { _ = ch.Close() }()
	if _, err := ch.QueueDeclare(s.Queue, true, false, false, false, nil); err != nil {
		return err
	}
	if _, err := ch.QueueDeclare(s.Queue+".dead", true, false, false, false, nil); err != nil {
		return err
	}
	// A mensagem espera aqui até o TTL e o broker a devolve para a fila principal.
	_, err = ch.QueueDeclare(s.Queue+".retry", true, false, false, false, amqp.Table{
		"x-message-ttl":             retryDelay.Milliseconds(),
		"x-dead-letter-exchange":    "",
		"x-dead-letter-routing-key": s.Queue,
	})
	if err != nil {
		return err
	}
	for _, name := range s.Events {
		if err := ch.QueueBind(s.Queue, name, EventsExchange, false, nil); err != nil {
			return err
		}
	}
	return nil
}

// Consume processa a fila até ctx ser cancelado, reconectando quando o broker cai.
func (c *Conn) Consume(ctx context.Context, s Subscription, log *slog.Logger) {
	log = log.With("queue", s.Queue)
	var wg sync.WaitGroup
	for range max(s.Workers, 1) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.consumeLoop(ctx, s, log)
		}()
	}
	wg.Wait()
}

func (c *Conn) consumeLoop(ctx context.Context, s Subscription, log *slog.Logger) {
	for ctx.Err() == nil {
		err := c.consumeOnce(ctx, s, log)
		if ctx.Err() != nil {
			return
		}
		log.Warn("consumidor parou, reconectando", "error", err)
		select {
		case <-ctx.Done():
		case <-time.After(2 * time.Second):
		}
	}
}

func (c *Conn) consumeOnce(ctx context.Context, s Subscription, log *slog.Logger) error {
	conn, err := c.Get(ctx)
	if err != nil {
		return err
	}
	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer func() { _ = ch.Close() }()
	prefetch := s.Prefetch
	if prefetch == 0 {
		prefetch = defaultPrefetch
	}
	if err := ch.Qos(prefetch, 0, false); err != nil {
		return err
	}
	if err := ch.Confirm(false); err != nil {
		return err
	}
	msgs, err := ch.ConsumeWithContext(ctx, s.Queue, "", false, false, false, false, nil)
	if err != nil {
		return err
	}
	for m := range msgs {
		if err := handle(ctx, ch, s, m, log); err != nil {
			return err
		}
	}
	return errors.New("canal fechado")
}

func handle(ctx context.Context, ch *amqp.Channel, s Subscription, m amqp.Delivery, log *slog.Logger) error {
	var e events.Envelope
	err := json.Unmarshal(m.Body, &e)
	attempt := attemptOf(m.Headers)
	target := s.Queue + ".retry"
	if err != nil {
		target = s.Queue + ".dead" // corpo ilegível não melhora tentando de novo
	} else if err = s.Handle(ctx, e); err == nil {
		return m.Ack(false)
	} else if attempt >= maxAttempts {
		target = s.Queue + ".dead"
	}
	log.Warn("evento não processado", "event", e.Name, "id", e.ID, "attempt", attempt, "to", target, "error", err)

	// Só confirma a original depois que a cópia está a salvo na outra fila.
	err = publishConfirmed(ctx, ch, "", target, amqp.Publishing{
		ContentType:  m.ContentType,
		DeliveryMode: amqp.Persistent,
		MessageId:    m.MessageId,
		Headers:      amqp.Table{attemptHeader: int32(attempt + 1)},
		Body:         m.Body,
	})
	if err != nil {
		return err
	}
	return m.Ack(false)
}

func attemptOf(h amqp.Table) int {
	if n, ok := h[attemptHeader].(int32); ok {
		return int(n)
	}
	return 1
}

// Publisher publica na exchange de eventos e espera a confirmação do broker.
type Publisher struct {
	conn *Conn
	mu   sync.Mutex
	ch   *amqp.Channel
}

// NewPublisher cria um Publisher; o canal é aberto no primeiro uso.
func NewPublisher(c *Conn) *Publisher { return &Publisher{conn: c} }

// Publish envia o envelope com a chave de roteamento igual ao nome do evento.
func (p *Publisher) Publish(ctx context.Context, e events.Envelope) error {
	body, err := json.Marshal(e)
	if err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.ch == nil || p.ch.IsClosed() {
		conn, err := p.conn.Get(ctx)
		if err != nil {
			return err
		}
		ch, err := conn.Channel()
		if err != nil {
			return err
		}
		if err := ch.Confirm(false); err != nil {
			_ = ch.Close()
			return err
		}
		p.ch = ch
	}
	err = publishConfirmed(ctx, p.ch, EventsExchange, e.Name, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		MessageId:    e.ID,
		Timestamp:    e.OccurredAt,
		Body:         body,
	})
	if err != nil {
		_ = p.ch.Close()
		p.ch = nil
	}
	return err
}

func publishConfirmed(ctx context.Context, ch *amqp.Channel, exchange, key string, msg amqp.Publishing) error {
	ctx, cancel := context.WithTimeout(ctx, confirmTimeout)
	defer cancel()
	conf, err := ch.PublishWithDeferredConfirmWithContext(ctx, exchange, key, false, false, msg)
	if err != nil {
		return err
	}
	ok, err := conf.WaitContext(ctx)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("broker recusou a mensagem %s", msg.MessageId)
	}
	return nil
}

// Decoded lê o payload do evento em T antes de chamar fn.
func Decoded[T any](fn func(ctx context.Context, payload T) error) func(context.Context, events.Envelope) error {
	return func(ctx context.Context, e events.Envelope) error {
		var p T
		if err := json.Unmarshal(e.Payload, &p); err != nil {
			return err
		}
		return fn(ctx, p)
	}
}
