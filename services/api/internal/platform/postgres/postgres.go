// Package postgres abre o pool de conexões (pgx). Cada módulo usa só o próprio schema.
package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"bora/services/api/internal/platform/health"
)

// Open cria o pool. A conexão real só acontece no primeiro uso,
// então a API sobe mesmo com o banco fora (e /readyz mostra isso).
func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("DATABASE_URL inválida: %w", err)
	}
	cfg.ConnConfig.RuntimeParams["application_name"] = "bora-api"
	return pgxpool.NewWithConfig(ctx, cfg)
}

// Checker verifica se o banco responde.
func Checker(p *pgxpool.Pool) health.Checker {
	return health.CheckerFunc{N: "postgres", Fn: p.Ping}
}
