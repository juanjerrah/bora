// Package infra guarda as conquistas no PostgreSQL.
package infra

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Store implementa app.Store no schema rewards.
type Store struct{ DB *pgxpool.Pool }

// Earn guarda as conquistas novas e devolve todas.
func (s *Store) Earn(ctx context.Context, userID string, badges []string) (map[string]time.Time, error) {
	if len(badges) > 0 {
		_, err := s.DB.Exec(ctx, `INSERT INTO rewards.user_badges (user_id, badge) SELECT $1, unnest($2::text[])
			ON CONFLICT DO NOTHING`, userID, badges)
		if err != nil {
			return nil, err
		}
	}
	rows, err := s.DB.Query(ctx, `SELECT badge, earned_at FROM rewards.user_badges WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	out := map[string]time.Time{}
	var badge string
	var at time.Time
	_, err = pgx.ForEachRow(rows, []any{&badge, &at}, func() error {
		out[badge] = at
		return nil
	})
	return out, err
}

// Purge apaga as conquistas da pessoa.
func (s *Store) Purge(ctx context.Context, userID string) error {
	_, err := s.DB.Exec(ctx, `DELETE FROM rewards.user_badges WHERE user_id = $1`, userID)
	return err
}
