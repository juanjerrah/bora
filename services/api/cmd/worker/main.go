// Comando worker roda os trabalhos em segundo plano: publicar o outbox,
// consumir eventos e, mais tarde, a carga de catálogo por IA.
// Na Fase 1 ele só declara a topologia no RabbitMQ e expõe health check.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"bora/services/api/internal/platform/config"
	"bora/services/api/internal/platform/health"
	"bora/services/api/internal/platform/httpx"
	"bora/services/api/internal/platform/logging"
	"bora/services/api/internal/platform/messaging"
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

	go declareWithRetry(ctx, mq, log)

	reg := health.NewRegistry(cfg.Version)
	reg.Add(postgres.Checker(db), mq.Checker())
	mux := http.NewServeMux()
	reg.Register(mux)
	return httpx.Serve(ctx, cfg.HTTPAddr, mux, cfg.ShutdownTimeout, log)
}

// declareWithRetry tenta declarar a exchange até o RabbitMQ responder.
func declareWithRetry(ctx context.Context, mq *messaging.Conn, log interface {
	Info(string, ...any)
	Warn(string, ...any)
}) {
	backoff := time.Second
	for {
		cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err := mq.DeclareTopology(cctx)
		cancel()
		if err == nil {
			log.Info("topologia declarada", "exchange", messaging.EventsExchange)
			return
		}
		log.Warn("rabbitmq indisponível, tentando de novo", "error", err, "em", backoff)
		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}
		if backoff < 30*time.Second {
			backoff *= 2
		}
	}
}
