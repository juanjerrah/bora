// Package messaging mantém a conexão com o RabbitMQ e declara a topologia de eventos.
package messaging

import (
	"context"
	"errors"
	"sync"

	amqp "github.com/rabbitmq/amqp091-go"

	"bora/services/api/internal/platform/health"
)

// EventsExchange é a exchange (topic) por onde passam os eventos entre módulos.
// A chave de roteamento é o nome do evento, por exemplo "itinerary.item_added.v1".
const EventsExchange = "bora.events"

// Conn reconecta sob demanda: se o RabbitMQ cair, a próxima chamada tenta de novo.
type Conn struct {
	url  string
	mu   sync.Mutex
	conn *amqp.Connection
}

// New não conecta ainda; a primeira chamada a Get conecta.
func New(url string) *Conn { return &Conn{url: url} }

// Get devolve uma conexão aberta, reconectando se preciso.
func (c *Conn) Get(ctx context.Context) (*amqp.Connection, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn != nil && !c.conn.IsClosed() {
		return c.conn, nil
	}
	type result struct {
		conn *amqp.Connection
		err  error
	}
	ch := make(chan result, 1)
	go func() {
		conn, err := amqp.Dial(c.url)
		ch <- result{conn, err}
	}()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case r := <-ch:
		if r.err != nil {
			return nil, r.err
		}
		c.conn = r.conn
		return c.conn, nil
	}
}

// DeclareTopology cria a exchange de eventos (idempotente).
func (c *Conn) DeclareTopology(ctx context.Context) error {
	conn, err := c.Get(ctx)
	if err != nil {
		return err
	}
	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()
	return ch.ExchangeDeclare(EventsExchange, "topic", true, false, false, false, nil)
}

// Close fecha a conexão, se houver.
func (c *Conn) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.conn == nil || c.conn.IsClosed() {
		return nil
	}
	return c.conn.Close()
}

// Checker verifica se o RabbitMQ aceita conexão.
func (c *Conn) Checker() health.Checker {
	return health.CheckerFunc{N: "rabbitmq", Fn: func(ctx context.Context) error {
		conn, err := c.Get(ctx)
		if err != nil {
			return err
		}
		if conn.IsClosed() {
			return errors.New("conexão fechada")
		}
		return nil
	}}
}
