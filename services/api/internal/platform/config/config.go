// Package config lê a configuração do processo a partir de variáveis de ambiente.
package config

import (
	"fmt"
	"os"
	"time"
)

// Config reúne tudo o que a API e o worker precisam para subir.
type Config struct {
	Env             string
	Version         string
	HTTPAddr        string
	DatabaseURL     string
	RedisURL        string
	RabbitMQURL     string
	LogLevel        string
	LogFormat       string
	ShutdownTimeout time.Duration
}

// Load monta a Config com padrões que batem com o Docker Compose local.
func Load(defaultAddr string) (Config, error) {
	c := Config{
		Env:         get("BORA_ENV", "local"),
		Version:     get("BORA_VERSION", "dev"),
		HTTPAddr:    get("HTTP_ADDR", defaultAddr),
		DatabaseURL: get("DATABASE_URL", "postgres://bora:bora@localhost:5432/bora?sslmode=disable"),
		RedisURL:    get("REDIS_URL", "redis://localhost:6379/0"),
		RabbitMQURL: get("RABBITMQ_URL", "amqp://bora:bora@localhost:5672/"),
		LogLevel:    get("LOG_LEVEL", "info"),
		LogFormat:   get("LOG_FORMAT", "text"),
	}
	d, err := time.ParseDuration(get("SHUTDOWN_TIMEOUT", "15s"))
	if err != nil {
		return Config{}, fmt.Errorf("SHUTDOWN_TIMEOUT inválido: %w", err)
	}
	c.ShutdownTimeout = d
	if c.Env != "local" && c.Env != "test" && c.LogFormat == "text" {
		c.LogFormat = "json"
	}
	return c, nil
}

func get(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
