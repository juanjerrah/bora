// Package infra guarda as decisões do swipe no PostgreSQL.
package infra

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"bora/services/api/internal/modules/discover/internal/app"
)

// Store implementa app.Store no schema discover.
type Store struct{ DB *pgxpool.Pool }

// Save grava a decisão, trocando a anterior.
func (s *Store) Save(ctx context.Context, userID string, w app.Swipe) error {
	_, err := s.DB.Exec(ctx, `INSERT INTO discover.swipes (user_id, place_id, city_id, decision) VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, place_id) DO UPDATE
		SET city_id = excluded.city_id, decision = excluded.decision, decided_at = now()`,
		userID, w.PlaceID, w.DestinationID, w.Decision)
	return err
}

// Get busca a decisão sobre um passeio.
func (s *Store) Get(ctx context.Context, userID, placeID string) (app.Swipe, bool, error) {
	w := app.Swipe{PlaceID: placeID}
	err := s.DB.QueryRow(ctx, `SELECT city_id::text, decision FROM discover.swipes WHERE user_id = $1 AND place_id = $2`,
		userID, placeID).Scan(&w.DestinationID, &w.Decision)
	if errors.Is(err, pgx.ErrNoRows) {
		return w, false, nil
	}
	return w, err == nil, err
}

// Delete apaga a decisão.
func (s *Store) Delete(ctx context.Context, userID, placeID string) error {
	_, err := s.DB.Exec(ctx, `DELETE FROM discover.swipes WHERE user_id = $1 AND place_id = $2`, userID, placeID)
	return err
}

// Seen lista os passeios já decididos num destino.
func (s *Store) Seen(ctx context.Context, userID, destinationID string) (map[string]bool, error) {
	rows, err := s.DB.Query(ctx, `SELECT place_id::text FROM discover.swipes WHERE user_id = $1 AND city_id = $2`, userID, destinationID)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		seen[id] = true
	}
	return seen, err
}

// Forget apaga as decisões do destino, menos as dos passeios em keep.
func (s *Store) Forget(ctx context.Context, userID, destinationID string, keep []string) error {
	if keep == nil {
		keep = []string{} // um array nulo no banco não casaria com nada
	}
	_, err := s.DB.Exec(ctx, `DELETE FROM discover.swipes
		WHERE user_id = $1 AND city_id = $2 AND place_id <> ALL($3::uuid[])`, userID, destinationID, keep)
	return err
}

// Merge passa as decisões de uma conta anônima para a conta a que ela se uniu (P-07). Onde as
// duas decidiram, vale a da conta.
func (s *Store) Merge(ctx context.Context, fromUserID, toUserID string) error {
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO discover.swipes (user_id, place_id, city_id, decision, decided_at)
			SELECT $2, place_id, city_id, decision, decided_at FROM discover.swipes WHERE user_id = $1
			ON CONFLICT (user_id, place_id) DO NOTHING`, fromUserID, toUserID)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `DELETE FROM discover.swipes WHERE user_id = $1`, fromUserID)
		return err
	})
}

// Purge apaga as decisões da pessoa.
func (s *Store) Purge(ctx context.Context, userID string) error {
	_, err := s.DB.Exec(ctx, `DELETE FROM discover.swipes WHERE user_id = $1`, userID)
	return err
}
