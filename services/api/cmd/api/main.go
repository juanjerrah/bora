// Comando api sobe a API REST do Bora.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"bora/services/api/cmd/api/wiring"
	"bora/services/api/internal/platform/authn"
	"bora/services/api/internal/platform/cache"
	"bora/services/api/internal/platform/config"
	"bora/services/api/internal/platform/health"
	"bora/services/api/internal/platform/httpx"
	"bora/services/api/internal/platform/logging"
	"bora/services/api/internal/platform/messaging"
	"bora/services/api/internal/platform/module"
	"bora/services/api/internal/platform/postgres"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "api:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load(":8080")
	if err != nil {
		return err
	}
	if err := cfg.ValidateAuth(); err != nil {
		return err
	}
	log := logging.New(cfg.LogLevel, cfg.LogFormat, "api")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	rdb, err := cache.Open(cfg.RedisURL)
	if err != nil {
		return err
	}
	defer rdb.Close()

	mq := messaging.New(cfg.RabbitMQURL)
	defer mq.Close()

	reg := health.NewRegistry(cfg.Version)
	reg.Add(postgres.Checker(db), cache.Checker(rdb), mq.Checker())

	mux := http.NewServeMux()
	reg.Register(mux)
	mods, verifier := wiring.Modules(module.Deps{Log: log, DB: db, Cache: rdb}, cfg)
	wiring.Routes(mux, mods)

	handler := httpx.Chain(mux,
		httpx.WithRequestID(),
		httpx.WithRecover(log),
		httpx.WithLogging(log),
		authn.Middleware(verifier),
	)
	log.Info("api pronta", "env", cfg.Env, "version", cfg.Version, "modules", len(mods))
	return httpx.Serve(ctx, cfg.HTTPAddr, handler, cfg.ShutdownTimeout, log)
}
