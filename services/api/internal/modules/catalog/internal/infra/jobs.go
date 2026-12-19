package infra

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"bora/services/api/internal/modules/catalog/internal/app"
	"bora/services/api/internal/modules/catalog/internal/domain"
	"bora/services/api/internal/platform/outbox"
)

// queue cria uma tarefa e avisa o worker na mesma transação.
func (s *Store) queue(ctx context.Context, tx pgx.Tx, jobID string, t app.NewTask) error {
	var id string
	err := tx.QueryRow(ctx, `INSERT INTO catalog.ingest_tasks (job_id, kind, payload) VALUES ($1, $2, $3) RETURNING id::text`,
		jobID, t.Kind, t.Payload).Scan(&id)
	if err != nil {
		return err
	}
	event := EventTaskQueued
	if t.Kind == app.TaskPhotos {
		event = EventPhotosQueued
	}
	return outbox.Write(ctx, tx, s.Module, event, map[string]string{"task_id": id})
}

// Claim marca a tarefa como em andamento e conta a tentativa.
func (s *Store) Claim(ctx context.Context, taskID string) (app.Task, bool, error) {
	t := app.Task{ID: taskID}
	err := s.DB.QueryRow(ctx, `WITH claimed AS (
			UPDATE catalog.ingest_tasks SET status = 'running', attempts = attempts + 1, updated_at = now()
			WHERE id = $1 AND status IN ('queued', 'running') RETURNING *)
		SELECT t.job_id::text, t.kind, t.payload, t.attempts, j.target_places, d.id::text, d.slug, d.name, coalesce(c.name, '{}')
		FROM claimed t JOIN catalog.ingest_jobs j ON j.id = t.job_id
		JOIN catalog.destinations d ON d.id = j.destination_id
		LEFT JOIN catalog.destinations c ON c.kind = 'country' AND c.country_code = d.country_code`, taskID).
		Scan(&t.JobID, &t.Kind, &t.Payload, &t.Attempts, &t.Target, &t.City.ID, &t.City.Slug, &t.City.Name, &t.City.CountryName)
	if errors.Is(err, pgx.ErrNoRows) {
		return t, false, nil
	}
	return t, err == nil, err
}

// Finish grava o resultado, cria as próximas tarefas e fecha a carga se era a última.
func (s *Store) Finish(ctx context.Context, t app.Task, r app.Result) error {
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		// A trava na carga põe em fila tarefas que terminam juntas, para só uma fechar a carga.
		if _, err := tx.Exec(ctx, `SELECT 1 FROM catalog.ingest_jobs WHERE id = $1 FOR UPDATE`, t.JobID); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `UPDATE catalog.ingest_tasks SET status = 'done', error = '', updated_at = now()
			WHERE id = $1 AND status = 'running'`, t.ID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return nil // outra entrega da mesma mensagem já terminou
		}
		if r.Outline != nil {
			// Só preenche: a cidade já revisada fica como está.
			_, err := tx.Exec(ctx, `UPDATE catalog.destinations SET
					tagline = CASE WHEN tagline = '{}' THEN $2::jsonb ELSE tagline END,
					climate = $3, sources = sources || jsonb_build_object('climate', $4::jsonb), updated_at = now()
				WHERE id = $1 AND status = 'draft'`,
				t.City.ID, r.Outline.Tagline, r.Outline.Climate, domain.Source{Source: r.Model, Confidence: "medium"})
			if err != nil {
				return err
			}
		}
		for _, p := range r.Places {
			id, err := upsertDraft(ctx, tx, p)
			if err != nil {
				return err
			}
			if id == "" {
				continue
			}
			if err := s.queue(ctx, tx, t.JobID, app.NewTask{Kind: app.TaskPhotos, Payload: map[string]string{"place_id": id}}); err != nil {
				return err
			}
		}
		if err := addPhotos(ctx, tx, r.PlaceID, r.Photos); err != nil {
			return err
		}
		for _, n := range r.Next {
			if err := s.queue(ctx, tx, t.JobID, n); err != nil {
				return err
			}
		}
		_, err = tx.Exec(ctx, `UPDATE catalog.ingest_jobs SET input_tokens = input_tokens + $2, output_tokens = output_tokens + $3,
			model = CASE WHEN $4 = '' THEN model ELSE $4 END WHERE id = $1`, t.JobID, r.Usage.InputTokens, r.Usage.OutputTokens, r.Model)
		if err != nil {
			return err
		}
		return closeJob(ctx, tx, t.JobID)
	})
}

// upsertDraft grava o passeio sem tocar no que uma pessoa já revisou ou editou; nesse caso
// devolve id vazio.
func upsertDraft(ctx context.Context, tx pgx.Tx, p domain.Place) (string, error) {
	lat, lng := coords(p.Geo)
	var id string
	err := tx.QueryRow(ctx, `INSERT INTO catalog.places AS p (destination_id, slug, name, kind, neighborhood, categories,
			description, about, tips, geo, duration_min, duration_max, best_time, full_day, season_months, period_fit,
			alternatives, popularity, wikipedia_title, wikidata_id, sources, translation_sample)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, ST_SetSRID(ST_MakePoint($10::float8, $11::float8), 4326)::geography,
			$12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23)
		ON CONFLICT (destination_id, slug) DO UPDATE SET name = excluded.name, kind = excluded.kind,
			neighborhood = excluded.neighborhood, categories = excluded.categories, description = excluded.description,
			about = excluded.about, tips = excluded.tips, geo = excluded.geo, duration_min = excluded.duration_min,
			duration_max = excluded.duration_max, best_time = excluded.best_time, full_day = excluded.full_day,
			season_months = excluded.season_months, period_fit = excluded.period_fit, alternatives = excluded.alternatives,
			popularity = excluded.popularity, wikipedia_title = excluded.wikipedia_title, wikidata_id = excluded.wikidata_id,
			sources = excluded.sources, updated_at = now()
		WHERE p.status = 'draft' AND p.edited_at IS NULL
		RETURNING id::text`,
		p.DestinationID, p.Slug, p.Name, p.Kind, p.Neighborhood, p.Categories, p.Description, p.About, p.Tips, lng, lat,
		p.DurationMin, p.DurationMax, p.BestTime, p.FullDay, p.SeasonMonths, p.PeriodFit, list(p.Alternatives), p.Popularity,
		p.WikipediaTitle, p.WikidataID, p.Sources, p.TranslationSample).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return id, err
}

// addPhotos só preenche passeio que ainda não tem foto nem passou por gente: quem revisou
// pode ter apagado as fotos de propósito.
func addPhotos(ctx context.Context, tx pgx.Tx, placeID string, photos []domain.Photo) error {
	if len(photos) == 0 {
		return nil
	}
	var fill bool
	err := tx.QueryRow(ctx, `SELECT p.edited_at IS NULL AND NOT EXISTS (SELECT 1 FROM catalog.place_photos WHERE place_id = p.id)
		FROM catalog.places p WHERE p.id = $1 FOR UPDATE`, placeID).Scan(&fill)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil || !fill {
		return err
	}
	for i, f := range photos {
		_, err := tx.Exec(ctx, `INSERT INTO catalog.place_photos
				(place_id, position, url, thumb_url, page_url, width, height, source, author, license, license_url, credit_required)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) ON CONFLICT (place_id, url) DO NOTHING`,
			placeID, i+1, f.URL, f.ThumbURL, f.PageURL, f.Width, f.Height, f.Source, f.Author, f.License, f.LicenseURL, f.CreditRequired)
		if err != nil {
			return err
		}
	}
	return nil
}

// closeJob encerra a carga quando não resta tarefa aberta.
func closeJob(ctx context.Context, tx pgx.Tx, jobID string) error {
	_, err := tx.Exec(ctx, `UPDATE catalog.ingest_jobs j SET finished_at = now(),
			status = CASE WHEN EXISTS (SELECT 1 FROM catalog.ingest_tasks WHERE job_id = j.id AND status = 'failed')
				THEN 'failed' ELSE 'done' END
		WHERE j.id = $1 AND j.status = 'running'
			AND NOT EXISTS (SELECT 1 FROM catalog.ingest_tasks WHERE job_id = j.id AND status IN ('queued', 'running'))`, jobID)
	return err
}

// Fail guarda o erro. Com giveUp a tarefa termina como falha; sem, volta para a fila.
func (s *Store) Fail(ctx context.Context, t app.Task, cause error, giveUp bool) error {
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT 1 FROM catalog.ingest_jobs WHERE id = $1 FOR UPDATE`, t.JobID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE catalog.ingest_tasks SET status = CASE WHEN $3 THEN 'failed' ELSE 'queued' END,
			error = left($2, 500), updated_at = now() WHERE id = $1 AND status = 'running'`, t.ID, cause.Error(), giveUp)
		if err != nil || !giveUp {
			return err
		}
		return closeJob(ctx, tx, t.JobID)
	})
}

// Release devolve a tarefa à fila sem contar a tentativa.
func (s *Store) Release(ctx context.Context, t app.Task) error {
	_, err := s.DB.Exec(ctx, `UPDATE catalog.ingest_tasks SET status = 'queued', attempts = greatest(attempts - 1, 0), updated_at = now()
		WHERE id = $1 AND status = 'running'`, t.ID)
	return err
}

// PhotoTarget devolve o passeio que vai receber fotos.
func (s *Store) PhotoTarget(ctx context.Context, placeID string) (domain.Place, error) {
	return s.place(ctx, s.DB, "true", placeID)
}
