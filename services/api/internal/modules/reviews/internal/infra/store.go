// Package infra guarda as avaliações no PostgreSQL.
package infra

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"bora/services/api/internal/modules/reviews/internal/app"
	"bora/services/api/internal/modules/reviews/internal/domain"
	"bora/services/api/internal/platform/outbox"
)

// eventStats leva a média e o total de um passeio. Contrato em packages/events/schemas/reviews.
const eventStats = "reviews.stats_updated.v1"

// Store implementa app.Store no schema reviews.
type Store struct {
	DB     *pgxpool.Pool
	Module string // schema do outbox
}

// columns espera r (avaliação) e, em $1, quem está lendo.
const columns = `r.id::text, r.place_id::text, r.user_id::text, r.rating,
	ARRAY(SELECT l.tag_code FROM reviews.review_tag_links l WHERE l.review_id = r.id ORDER BY l.position),
	r.body, r.status, r.created_at,
	ARRAY(SELECT f.media_id::text FROM reviews.review_photos f WHERE f.review_id = r.id ORDER BY f.position),
	(SELECT count(*) FROM reviews.review_votes v WHERE v.review_id = r.id),
	EXISTS (SELECT 1 FROM reviews.review_votes v WHERE v.review_id = r.id AND v.user_id = $1)`

func scan(row pgx.CollectableRow, extra ...any) (domain.Review, error) {
	var r domain.Review
	err := row.Scan(append([]any{
		&r.ID, &r.PlaceID, &r.UserID, &r.Rating, &r.Tags, &r.Text, &r.Status, &r.CreatedAt,
		&r.PhotoIDs, &r.Helpful, &r.HelpfulByMe,
	}, extra...)...)
	return r, err
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func read(ctx context.Context, db querier, viewerID, where string, args ...any) ([]domain.Review, error) {
	rows, err := db.Query(ctx, `SELECT `+columns+` FROM reviews.reviews r WHERE `+where, append([]any{viewerID}, args...)...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Review, error) { return scan(row) })
}

// lockPlace põe em fila as mudanças de um passeio: a média de cada uma já conta a anterior.
func lockPlace(ctx context.Context, tx pgx.Tx, placeID string) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('reviews:' || $1, 0))`, placeID)
	return err
}

// publishStats avisa a média do passeio. Precisa da trava de lockPlace.
func (s *Store) publishStats(ctx context.Context, tx pgx.Tx, placeID string) error {
	var avg *float64
	var n int
	var at time.Time
	err := tx.QueryRow(ctx, `SELECT round(avg(rating), 1)::float8, count(*), clock_timestamp()
		FROM reviews.reviews WHERE place_id = $1 AND status = 'published'`, placeID).Scan(&avg, &n, &at)
	if err != nil {
		return err
	}
	// Com repetição na fila, um evento velho pode chegar depois; computed_at desempata.
	return outbox.Write(ctx, tx, s.Module, eventStats, map[string]any{
		"place_id": placeID, "average": avg, "count": n, "computed_at": at.UTC(),
	})
}

// Save cria ou troca a avaliação. O que já foi segurado ou recusado só volta ao ar pelo painel.
func (s *Store) Save(ctx context.Context, userID, placeID string, d domain.Draft, suspicious bool) (domain.Review, []string, error) {
	var out domain.Review
	var dropped []string
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if err := lockPlace(ctx, tx, placeID); err != nil {
			return err
		}
		before, err := read(ctx, tx, userID, `r.user_id = $1 AND r.place_id = $2`, placeID)
		if err != nil {
			return err
		}
		status := domain.Published
		if suspicious {
			status = domain.Pending
		}
		if len(before) == 0 {
			var today int
			err := tx.QueryRow(ctx, `SELECT count(*) FROM reviews.reviews WHERE user_id = $1 AND created_at > now() - interval '1 day'`, userID).Scan(&today)
			if err != nil {
				return err
			}
			if today >= domain.DailyLimit {
				return domain.ErrDailyLimit
			}
		} else if before[0].Status != domain.Published {
			status = domain.Pending
		}
		var id string
		err = tx.QueryRow(ctx, `INSERT INTO reviews.reviews (user_id, place_id, rating, body, status) VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (user_id, place_id) DO UPDATE
			SET rating = excluded.rating, body = excluded.body, status = excluded.status, updated_at = now()
			RETURNING id::text`, userID, placeID, d.Rating, d.Text, status).Scan(&id)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM reviews.review_tag_links WHERE review_id = $1`, id); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO reviews.review_tag_links (review_id, tag_code, position)
			SELECT $1::uuid, t.code, min(t.n) FROM unnest($2::text[]) WITH ORDINALITY AS t (code, n) GROUP BY t.code`,
			id, d.Tags)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM reviews.review_photos WHERE review_id = $1`, id); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO reviews.review_photos (review_id, media_id, position)
			SELECT $1, media_id, position FROM unnest($2::uuid[]) WITH ORDINALITY AS t (media_id, position)`, id, d.PhotoIDs)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrInvalid // a foto já está em outra avaliação
		}
		if err != nil {
			return err
		}
		after, err := read(ctx, tx, userID, `r.id = $2`, id)
		if err != nil {
			return err
		}
		out = after[0]
		if len(before) > 0 {
			dropped = slices.DeleteFunc(before[0].PhotoIDs, func(p string) bool { return slices.Contains(d.PhotoIDs, p) })
		}
		return s.publishStats(ctx, tx, placeID)
	})
	return out, dropped, err
}

// Delete apaga a avaliação e devolve as fotos dela.
func (s *Store) Delete(ctx context.Context, userID, placeID string) ([]string, error) {
	var photos []string
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if err := lockPlace(ctx, tx, placeID); err != nil {
			return err
		}
		list, err := read(ctx, tx, userID, `r.user_id = $1 AND r.place_id = $2`, placeID)
		if err != nil || len(list) == 0 {
			return err
		}
		photos = list[0].PhotoIDs
		if _, err := tx.Exec(ctx, `DELETE FROM reviews.reviews WHERE id = $1`, list[0].ID); err != nil {
			return err
		}
		return s.publishStats(ctx, tx, placeID)
	})
	return photos, err
}

// Mine busca a avaliação da pessoa sobre um passeio.
func (s *Store) Mine(ctx context.Context, userID, placeID string) (domain.Review, bool, error) {
	list, err := read(ctx, s.DB, userID, `r.user_id = $1 AND r.place_id = $2`, placeID)
	if err != nil || len(list) == 0 {
		return domain.Review{}, false, err
	}
	return list[0], true, nil
}

// ByUser lista as avaliações da pessoa, em qualquer estado.
func (s *Store) ByUser(ctx context.Context, userID string) ([]domain.Review, error) {
	return read(ctx, s.DB, userID, `r.user_id = $1 ORDER BY r.created_at DESC, r.id`)
}

var filters = map[app.Filter]string{
	app.All:      `true`,
	app.Photos:   `EXISTS (SELECT 1 FROM reviews.review_photos f WHERE f.review_id = r.id)`,
	app.Five:     `r.rating = 5`,
	app.Critical: `r.rating <= 3`,
}

// List lista as publicadas de um passeio.
func (s *Store) List(ctx context.Context, placeID, viewerID string, f app.Filter, limit, offset int) ([]domain.Review, int, error) {
	total := 0
	rows, err := s.DB.Query(ctx, `SELECT `+columns+`, count(*) OVER () FROM reviews.reviews r
		WHERE r.place_id = $2 AND r.status = 'published' AND `+filters[f]+`
		ORDER BY r.created_at DESC, r.id LIMIT $3 OFFSET $4`, viewerID, placeID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Review, error) { return scan(row, &total) })
	return list, total, err
}

// Summary resume as notas de um passeio.
func (s *Store) Summary(ctx context.Context, placeID string) (app.Summary, error) {
	var out app.Summary
	rows, err := s.DB.Query(ctx, `SELECT rating, count(*) FROM reviews.reviews
		WHERE place_id = $1 AND status = 'published' GROUP BY rating`, placeID)
	if err != nil {
		return out, err
	}
	sum, rating, n := 0, 0, 0
	_, err = pgx.ForEachRow(rows, []any{&rating, &n}, func() error {
		out.Stars[rating-1] = n
		out.Count += n
		sum += rating * n
		return nil
	})
	if out.Count > 0 {
		out.Average = float64((sum*20+out.Count)/(2*out.Count)) / 10 // uma casa, arredondando o meio para cima
	}
	return out, err
}

// target acha uma avaliação publicada de outra pessoa: na própria não se vota nem se denuncia.
func target(ctx context.Context, tx pgx.Tx, reviewID, userID string) (placeID string, err error) {
	var owner string
	err = tx.QueryRow(ctx, `SELECT place_id::text, user_id::text FROM reviews.reviews WHERE id = $1 AND status = 'published'`, reviewID).
		Scan(&placeID, &owner)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", domain.ErrNotFound
	}
	if err == nil && owner == userID {
		return "", domain.ErrInvalid
	}
	return placeID, err
}

// Vote marca ou desmarca "Útil". Repetir não muda nada.
func (s *Store) Vote(ctx context.Context, reviewID, userID string, on bool) error {
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if _, err := target(ctx, tx, reviewID, userID); err != nil {
			return err
		}
		sql := `DELETE FROM reviews.review_votes WHERE review_id = $1 AND user_id = $2`
		if on {
			sql = `INSERT INTO reviews.review_votes (review_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`
		}
		_, err := tx.Exec(ctx, sql, reviewID, userID)
		return err
	})
}

// Report guarda a denúncia. Com gente suficiente denunciando, tira a avaliação do ar até a revisão.
func (s *Store) Report(ctx context.Context, reviewID, userID, reason string) error {
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		placeID, err := target(ctx, tx, reviewID, userID)
		if err != nil {
			return err
		}
		if err := lockPlace(ctx, tx, placeID); err != nil {
			return err
		}
		// Denunciar de novo depois de uma decisão reabre a denúncia.
		_, err = tx.Exec(ctx, `INSERT INTO reviews.review_reports AS p (review_id, user_id, reason) VALUES ($1, $2, $3)
			ON CONFLICT (review_id, user_id) DO UPDATE SET reason = excluded.reason, decision_id = NULL,
				created_at = CASE WHEN p.decision_id IS NULL THEN p.created_at ELSE now() END`, reviewID, userID, reason)
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `UPDATE reviews.reviews SET status = 'pending', updated_at = now()
			WHERE id = $1 AND status = 'published'
				AND (SELECT count(*) FROM reviews.review_reports WHERE review_id = $1 AND decision_id IS NULL) >= $2`, reviewID, domain.HideAfter)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		return s.publishStats(ctx, tx, placeID)
	})
}

// Queue lista o que está segurado ou denunciado.
func (s *Store) Queue(ctx context.Context, limit, offset int) ([]app.Queued, int, error) {
	total := 0
	rows, err := s.DB.Query(ctx, `SELECT `+columns+`, count(*) OVER (),
			(SELECT coalesce(jsonb_object_agg(reason, n), '{}') FROM (SELECT reason, count(*) AS n
				FROM reviews.review_reports p WHERE p.review_id = r.id AND p.decision_id IS NULL GROUP BY reason) x)
		FROM reviews.reviews r
		WHERE r.status = 'pending'
			OR EXISTS (SELECT 1 FROM reviews.review_reports p WHERE p.review_id = r.id AND p.decision_id IS NULL)
		ORDER BY r.updated_at, r.id LIMIT $2 OFFSET $3`, nil, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (app.Queued, error) {
		var q app.Queued
		r, err := scan(row, &total, &q.Reports)
		q.Review = r
		return q, err
	})
	return list, total, err
}

// Moderate grava a decisão do painel e fecha as denúncias em aberto.
func (s *Store) Moderate(ctx context.Context, reviewID, status string) error {
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var placeID string
		err := tx.QueryRow(ctx, `SELECT place_id::text FROM reviews.reviews WHERE id = $1`, reviewID).Scan(&placeID)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		if err := lockPlace(ctx, tx, placeID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE reviews.reviews SET status = $2, updated_at = now() WHERE id = $1`, reviewID, status); err != nil {
			return err
		}
		// A decisão fica registrada e as denúncias em aberto passam a apontar para ela.
		_, err = tx.Exec(ctx, `WITH d AS (INSERT INTO reviews.moderation_decisions (review_id, outcome) VALUES ($1, $2)
				RETURNING id)
			UPDATE reviews.review_reports SET decision_id = (SELECT id FROM d) WHERE review_id = $1 AND decision_id IS NULL`,
			reviewID, status)
		if err != nil {
			return err
		}
		return s.publishStats(ctx, tx, placeID)
	})
}

// Purge apaga tudo o que a pessoa fez. As fotos são do módulo media, que também ouve a exclusão.
func (s *Store) Purge(ctx context.Context, userID string) error {
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		for _, table := range []string{"review_votes", "review_reports"} {
			if _, err := tx.Exec(ctx, `DELETE FROM reviews.`+table+` WHERE user_id = $1`, userID); err != nil {
				return err
			}
		}
		rows, err := tx.Query(ctx, `SELECT place_id::text FROM reviews.reviews WHERE user_id = $1 ORDER BY place_id`, userID)
		if err != nil {
			return err
		}
		places, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		for _, id := range places {
			if err := lockPlace(ctx, tx, id); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `DELETE FROM reviews.reviews WHERE user_id = $1 AND place_id = $2`, userID, id); err != nil {
				return err
			}
			if err := s.publishStats(ctx, tx, id); err != nil {
				return err
			}
		}
		return nil
	})
}
