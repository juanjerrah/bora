// Package infra guarda os roteiros no PostgreSQL.
package infra

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"bora/services/api/internal/modules/itinerary/internal/domain"
)

// Store implementa app.Store no schema itinerary.
type Store struct{ DB *pgxpool.Pool }

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// read lê roteiros com os itens, na ordem. where e suffix completam o SELECT de itineraries i.
func read(ctx context.Context, db querier, where, suffix string, args ...any) ([]domain.Itinerary, error) {
	rows, err := db.Query(ctx, `SELECT i.id::text, i.destination_id::text, i.days,
			coalesce(i.month, 0), coalesce(i.free_time, ''),
			(SELECT coalesce(jsonb_agg(jsonb_build_object('PlaceID', t.place_id, 'Day', coalesce(t.day, 0),
				'Period', coalesce(t.period, '')) ORDER BY t.position), '[]')
			FROM itinerary.itinerary_items t WHERE t.itinerary_id = i.id)
		FROM itinerary.itineraries i WHERE `+where+` `+suffix, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Itinerary, error) {
		var it domain.Itinerary
		err := row.Scan(&it.ID, &it.DestinationID, &it.Days, &it.Month, &it.FreeTime, &it.Items)
		return it, err
	})
}

func one(list []domain.Itinerary, err error) (domain.Itinerary, error) {
	if err != nil {
		return domain.Itinerary{}, err
	}
	if len(list) == 0 {
		return domain.Itinerary{}, domain.ErrNotFound
	}
	return list[0], nil
}

// List devolve os roteiros com passeios.
func (s *Store) List(ctx context.Context, userID string) ([]domain.Itinerary, error) {
	return read(ctx, s.DB, `i.user_id = $1
		AND EXISTS (SELECT 1 FROM itinerary.itinerary_items t WHERE t.itinerary_id = i.id)`,
		`ORDER BY i.updated_at DESC, i.id`, userID)
}

// Get devolve o roteiro da pessoa num destino.
func (s *Store) Get(ctx context.Context, userID, destinationID string) (domain.Itinerary, error) {
	return one(read(ctx, s.DB, `i.user_id = $1 AND i.destination_id = $2`, ``, userID, destinationID))
}

// Update aplica change com o roteiro travado: duas mudanças ao mesmo tempo entram uma por vez.
func (s *Store) Update(ctx context.Context, userID, destinationID string, change func(*domain.Itinerary) error) (domain.Itinerary, error) {
	var it domain.Itinerary
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		// A trava vem antes da leitura: numa leitura só, os itens seriam os de antes da espera.
		_, err := tx.Exec(ctx, `SELECT 1 FROM itinerary.itineraries WHERE user_id = $1 AND destination_id = $2 FOR UPDATE`, userID, destinationID)
		if err != nil {
			return err
		}
		it, err = apply(ctx, tx, userID, destinationID, change)
		return err
	})
	return it, err
}

// Upsert é o Update que cria o roteiro se ele não existe.
func (s *Store) Upsert(ctx context.Context, userID, destinationID string, change func(*domain.Itinerary) error) error {
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `INSERT INTO itinerary.itineraries (user_id, destination_id) VALUES ($1, $2)
			ON CONFLICT (user_id, destination_id) DO UPDATE SET updated_at = now()`, userID, destinationID)
		if err != nil {
			return err
		}
		_, err = apply(ctx, tx, userID, destinationID, change)
		return err
	})
}

func apply(ctx context.Context, tx pgx.Tx, userID, destinationID string, change func(*domain.Itinerary) error) (domain.Itinerary, error) {
	it, err := one(read(ctx, tx, `i.user_id = $1 AND i.destination_id = $2`, ``, userID, destinationID))
	if err != nil {
		return it, err
	}
	if err := change(&it); err != nil {
		return it, err
	}
	return it, save(ctx, tx, it)
}

// save regrava os itens: são poucas dezenas, e a ordem de quase todos muda junto.
func save(ctx context.Context, tx pgx.Tx, it domain.Itinerary) error {
	if _, err := tx.Exec(ctx, `UPDATE itinerary.itineraries SET days = $2, month = nullif($3::smallint, 0),
		free_time = nullif($4, ''), updated_at = now() WHERE id = $1`, it.ID, it.Days, it.Month, it.FreeTime); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM itinerary.itinerary_items WHERE itinerary_id = $1`, it.ID); err != nil {
		return err
	}
	ids, days, periods := make([]string, len(it.Items)), make([]int, len(it.Items)), make([]string, len(it.Items))
	for i, item := range it.Items {
		ids[i], days[i], periods[i] = item.PlaceID, item.Day, item.Period
	}
	_, err := tx.Exec(ctx, `INSERT INTO itinerary.itinerary_items (itinerary_id, place_id, day, period, position)
		SELECT $1, place_id, nullif(day, 0), nullif(period, ''), position
		FROM unnest($2::uuid[], $3::smallint[], $4::text[]) WITH ORDINALITY AS t (place_id, day, period, position)`,
		it.ID, ids, days, periods)
	return err
}

// Merge passa os roteiros de uma conta anônima para a conta a que ela se uniu (P-07). Se as duas
// têm roteiro no mesmo destino, os passeios que faltam entram em "Ainda sem dia".
func (s *Store) Merge(ctx context.Context, fromUserID, toUserID string) error {
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `SELECT 1 FROM itinerary.itineraries WHERE user_id = ANY($1::uuid[]) ORDER BY id FOR UPDATE`,
			[]string{fromUserID, toUserID})
		if err != nil {
			return err
		}
		from, err := read(ctx, tx, `i.user_id = $1`, `ORDER BY i.id`, fromUserID)
		if err != nil {
			return err
		}
		for _, src := range from {
			_, err := apply(ctx, tx, toUserID, src.DestinationID, func(dst *domain.Itinerary) error {
				for _, item := range src.Items {
					dst.Add(item.PlaceID)
				}
				return nil
			})
			sql, args := `DELETE FROM itinerary.itineraries WHERE id = $1`, []any{src.ID}
			if errors.Is(err, domain.ErrNotFound) {
				sql, args = `UPDATE itinerary.itineraries SET user_id = $2 WHERE id = $1`, append(args, toUserID)
			} else if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, sql, args...); err != nil {
				return err
			}
		}
		return nil
	})
}
