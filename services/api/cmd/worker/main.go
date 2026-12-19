// Comando worker roda os trabalhos em segundo plano: publicar o outbox,
// consumir eventos e, mais tarde, a carga de catálogo por IA.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"bora/services/api/cmd/worker/wiring"
	"bora/services/api/internal/platform/config"
	"bora/services/api/internal/platform/health"
	"bora/services/api/internal/platform/httpx"
	"bora/services/api/internal/platform/logging"
	"bora/services/api/internal/platform/messaging"
	"bora/services/api/internal/platform/module"
	"bora/services/api/internal/platform/outbox"
	"bora/services/api/internal/platform/postgres"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "worker:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(":8081")
	if err != nil {
		return err
	}
	log := logging.New(cfg.LogLevel, cfg.LogFormat, "worker")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	mq := messaging.New(cfg.RabbitMQURL)
	defer mq.Close()

	subs := wiring.Subscriptions(module.Deps{Log: log, DB: db}, cfg)
	relay := &outbox.Relay{
		DB: db, Pub: messaging.NewPublisher(mq), Modules: wiring.OutboxModules(),
		Interval: 500 * time.Millisecond, Log: log,
	}
	var wg sync.WaitGroup
	defer wg.Wait()
	wg.Add(1)
	go func() {
		defer wg.Done()
		// As filas precisam existir antes da primeira publicação: evento sem fila se perde.
		if !declareWithRetry(ctx, mq, subs, log) {
			return
		}
		for _, s := range subs {
			wg.Add(1)
			go func() {
				defer wg.Done()
				mq.Consume(ctx, s, log)
			}()
		}
		relay.Run(ctx)
	}()

	reg := health.NewRegistry(cfg.Version)
	reg.Add(postgres.Checker(db), mq.Checker())
	mux := http.NewServeMux()
	reg.Register(mux)
	return httpx.Serve(ctx, cfg.HTTPAddr, mux, cfg.ShutdownTimeout, log)
}

// declareWithRetry tenta declarar a exchange e as filas até o RabbitMQ responder.
// Devolve false se ctx for cancelado antes.
func declareWithRetry(ctx context.Context, mq *messaging.Conn, subs []messaging.Subscription, log *slog.Logger) bool {
	backoff := time.Second
	for {
		err := declare(ctx, mq, subs)
		if err == nil {
			log.Info("topologia declarada", "exchange", messaging.EventsExchange, "queues", len(subs))
			return true
		}
		log.Warn("rabbitmq indisponível, tentando de novo", "error", err, "em", backoff)
		select {
		case <-ctx.Done():
			return false
		case <-time.After(backoff):
		}
		if backoff < 30*time.Second {
			backoff *= 2
		}
	}
}

func declare(ctx context.Context, mq *messaging.Conn, subs []messaging.Subscription) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := mq.DeclareTopology(ctx); err != nil {
		return err
	}
	for _, s := range subs {
		if err := mq.DeclareSubscription(ctx, s); err != nil {
			return err
		}
	}
	return nil
}
