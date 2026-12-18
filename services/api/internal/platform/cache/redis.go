// Package cache abre o cliente Redis.
package cache

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"bora/services/api/internal/platform/health"
)

// Open cria o cliente a partir de uma URL redis://.
func Open(url string) (*redis.Client, error) {
	opt, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("REDIS_URL inválida: %w", err)
	}
	opt.DialTimeout = time.Second
	opt.MaxRetries = 1
	return redis.NewClient(opt), nil
}

// Checker verifica se o Redis responde.
func Checker(c *redis.Client) health.Checker {
	return health.CheckerFunc{N: "redis", Fn: func(ctx context.Context) error { return c.Ping(ctx).Err() }}
}
