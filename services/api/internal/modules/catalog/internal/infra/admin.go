package infra

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"bora/services/api/internal/modules/catalog/internal/app"
	"bora/services/api/internal/modules/catalog/internal/domain"
	"bora/services/api/internal/platform/outbox"
)

// Eventos publicados. Contratos em packages/events/schemas/catalog.
const (
	EventTaskQueued    = "catalog.ingest_task_queued.v1"
	EventPhotosQueued  = "catalog.photos_task_queued.v1"
	eventPlaceApproved = "catalog.place_approved.v1"
	eventPlaceUpdated  = "catalog.place_updated.v1"
	eventPlaceRemoved  = "catalog.place_unpublished.v1"
)

// AdminDestinations lista todas as cidades com o andamento da revisão.
func (s *Store) AdminDestinations(ctx context.Context) ([]app.AdminDestination, error) {
	// As milhares de cidades da lista sob demanda só entram no painel depois de carregadas.
	return s.adminDestinations(ctx, `(j.id IS NOT NULL OR n.approved + n.drafts > 0
		OR NOT EXISTS (SELECT 1 FROM catalog.cities o WHERE o.id = d.id AND o.on_demand))`)
}

// AdminDestination devolve uma cidade.
func (s *Store) AdminDestination(ctx context.Context, id string) (app.AdminDestination, error) {
	return one(s.adminDestinations(ctx, "d.id = $1", id))
}

func (s *Store) adminDestinations(ctx context.Context, where string, args ...any) ([]app.AdminDestination, error) {
	rows, err := s.DB.Query(ctx, `SELECT `+destinationColumns+`,
			n.drafts, n.approved, n.rejected,
			j.id::text, j.status, j.target_places, j.model, j.input_tokens, j.output_tokens, j.created_at, j.finished_at,
			t.total, t.done, t.failed, t.errors
		FROM catalog.destination_rows d`+destinationJoins+`
		CROSS JOIN LATERAL (SELECT count(*) FILTER (WHERE status = 'draft') AS drafts,
				count(*) FILTER (WHERE status = 'approved') AS approved,
				count(*) FILTER (WHERE status = 'rejected') AS rejected
			FROM catalog.places WHERE city_id = d.id) n
		LEFT JOIN LATERAL (SELECT * FROM catalog.ingest_jobs WHERE city_id = d.id ORDER BY created_at DESC LIMIT 1) j ON true
		CROSS JOIN LATERAL (SELECT count(*) AS total, count(*) FILTER (WHERE status = 'done') AS done,
				count(*) FILTER (WHERE status = 'failed') AS failed,
				coalesce((array_agg(DISTINCT error) FILTER (WHERE error <> ''))[1:5], '{}') AS errors
			FROM catalog.ingest_tasks WHERE job_id = j.id) t
		WHERE d.kind = 'city' AND `+where+`
		ORDER BY d.popularity DESC, d.slug`, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (app.AdminDestination, error) {
		var a app.AdminDestination
		var j app.Job
		var id, status, model *string
		var target *int
		var in, out *int64
		created := &j.CreatedAt
		d, err := scanDestination(row, &a.Drafts, &a.Approved, &a.Rejected,
			&id, &status, &target, &model, &in, &out, &created, &j.FinishedAt, &j.Total, &j.Done, &j.Failed, &j.Errors)
		a.Destination = d
		a.PlacesCount = a.Approved
		if err == nil && id != nil {
			j.ID, j.Status, j.Target, j.Model, j.InputTokens, j.OutputTokens = *id, *status, *target, *model, *in, *out
			j.CreatedAt = *created
			a.LastJob = &j
		}
		return a, err
	})
}

// SaveDestination grava os campos que o painel edita. Só cidade é editável.
func (s *Store) SaveDestination(ctx context.Context, d domain.Destination) error {
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if err := lockVersion(ctx, tx, "cities", d.ID, d.UpdatedAt); err != nil {
			return err
		}
		var country string
		err := tx.QueryRow(ctx, `UPDATE catalog.cities SET name = $2, tagline = $3, popularity = $4, status = $5,
				search_text = $6, updated_at = now()
			WHERE id = $1 RETURNING country_code`,
			d.ID, d.Name, d.Tagline, d.Popularity, d.Status, domain.SearchText(d.Name)).Scan(&country)
		if err != nil {
			return err
		}
		if err := setListPosition(ctx, tx, "country-"+country, d.ID, d.CountryRank); err != nil {
			return err
		}
		return setListPosition(ctx, tx, "world", d.ID, d.WorldRank)
	})
}

// setListPosition põe a cidade na posição dada de uma lista editorial do Início (P-04), ou a tira
// da lista quando position é nil.
func setListPosition(ctx context.Context, tx pgx.Tx, list, cityID string, position *int) error {
	if position == nil {
		_, err := tx.Exec(ctx, `DELETE FROM catalog.editorial_list_items i USING catalog.editorial_lists l
			WHERE l.id = i.list_id AND l.code = $1 AND i.city_id = $2`, list, cityID)
		return err
	}
	// A lista de um país entra no catálogo junto com a primeira cidade posicionada nela.
	_, err := tx.Exec(ctx, `INSERT INTO catalog.editorial_lists (code, country_code)
		VALUES ($1, nullif(substr($1, 9), '')) ON CONFLICT (code) DO NOTHING`, list)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO catalog.editorial_list_items (list_id, city_id, position)
		SELECT id, $2, $3 FROM catalog.editorial_lists WHERE code = $1
		ON CONFLICT (list_id, city_id) DO UPDATE SET position = excluded.position`, list, cityID, *position)
	return err
}

// AdminPlaces é a fila de revisão.
func (s *Store) AdminPlaces(ctx context.Context, f app.PlaceFilter) ([]domain.Place, int, error) {
	return s.page(ctx, `SELECT `+placeColumns+`, count(*) OVER ()
		FROM catalog.place_rows p JOIN catalog.cities d ON d.id = p.city_id
		WHERE ($1 = '' OR p.city_id::text = $1) AND ($2 = '' OR p.status = $2) AND (NOT $3 OR p.translation_sample)
		ORDER BY p.popularity DESC, p.slug LIMIT $4 OFFSET $5`, f.DestinationID, f.Status, f.Sample, f.Limit, f.Offset)
}

// AdminPlace devolve um passeio em qualquer situação.
func (s *Store) AdminPlace(ctx context.Context, id string) (domain.Place, error) {
	return s.place(ctx, s.DB, "true", id)
}

// SavePlace grava a edição do painel.
func (s *Store) SavePlace(ctx context.Context, p domain.Place) error {
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if err := lockVersion(ctx, tx, "places", p.ID, p.UpdatedAt); err != nil {
			return err
		}
		var cityID string
		if err := tx.QueryRow(ctx, `SELECT city_id::text FROM catalog.places WHERE id = $1`, p.ID).Scan(&cityID); err != nil {
			return err
		}
		// No painel o nome do tipo vale para todos os passeios dele.
		typeID, err := placeType(ctx, tx, p.Kind, true)
		if err != nil {
			return err
		}
		neighborhoodID, err := neighborhood(ctx, tx, cityID, p.Neighborhood)
		if err != nil {
			return err
		}
		lat, lng := coords(p.Geo)
		_, err = tx.Exec(ctx, `UPDATE catalog.places SET name = $2, place_type_id = $3, neighborhood_id = $4,
				description = $5, about = $6,
				geo = ST_SetSRID(ST_MakePoint($7::float8, $8::float8), 4326)::geography,
				duration_min = $9, duration_max = $10, best_time = $11, full_day = $12, popularity = $13,
				edited_at = now(), updated_at = now()
			WHERE id = $1`,
			p.ID, p.Name, typeID, neighborhoodID, p.Description, p.About, lng, lat,
			p.DurationMin, p.DurationMax, p.BestTime, p.FullDay, p.Popularity)
		if err != nil {
			return err
		}
		if err := saveDetails(ctx, tx, p.ID, p); err != nil {
			return err
		}
		return s.publishUpdate(ctx, tx, p.ID)
	})
}

// SetPlaceStatus muda a situação depois de check aprovar o passeio travado.
func (s *Store) SetPlaceStatus(ctx context.Context, id, status, reviewer string, check func(domain.Place) error) error {
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT 1 FROM catalog.places WHERE id = $1 FOR UPDATE`, id); err != nil {
			return err
		}
		p, err := s.place(ctx, tx, "true", id)
		if err != nil {
			return err
		}
		if err := check(p); err != nil {
			return err
		}
		if p.Status == status {
			return nil
		}
		_, err = tx.Exec(ctx, `UPDATE catalog.places SET status = $2, reviewed_by = $3, reviewed_at = now(), updated_at = now()
			WHERE id = $1`, id, status, reviewer)
		if err != nil {
			return err
		}
		switch {
		case status == domain.StatusApproved:
			return outbox.Write(ctx, tx, s.Module, eventPlaceApproved, placeEvent(p))
		case p.Status == domain.StatusApproved:
			return outbox.Write(ctx, tx, s.Module, eventPlaceRemoved, map[string]any{"place_id": p.ID, "destination_id": p.DestinationID})
		}
		return nil
	})
}

// SetPlacePhotos deixa só as fotos da lista, nesta ordem.
func (s *Store) SetPlacePhotos(ctx context.Context, placeID string, photoIDs []string) error {
	return pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		// A trava evita cruzar com a tarefa de fotos da carga.
		tag, err := tx.Exec(ctx, `UPDATE catalog.places SET edited_at = now(), updated_at = now() WHERE id = $1`, placeID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return app.ErrNotFound
		}
		if _, err := tx.Exec(ctx, `DELETE FROM catalog.place_photos WHERE place_id = $1 AND id <> ALL ($2::uuid[])`, placeID, list(photoIDs)); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE catalog.place_photos SET position = array_position($2::uuid[], id) WHERE place_id = $1`, placeID, list(photoIDs))
		if err != nil {
			return err
		}
		return s.publishUpdate(ctx, tx, placeID)
	})
}

// publishUpdate avisa os outros módulos quando o passeio publicado muda.
func (s *Store) publishUpdate(ctx context.Context, tx pgx.Tx, placeID string) error {
	p, err := s.place(ctx, tx, "true", placeID)
	if err != nil || p.Status != domain.StatusApproved {
		return err
	}
	return outbox.Write(ctx, tx, s.Module, eventPlaceUpdated, placeEvent(p))
}

// placeEvent leva o que o roteiro copia (nome e foto) e o que o baralho usa para ordenar.
func placeEvent(p domain.Place) map[string]any {
	e := map[string]any{
		"place_id": p.ID, "destination_id": p.DestinationID, "name": p.Name, "categories": p.Categories,
		"popularity": p.Popularity, "thumb_url": nil,
	}
	if len(p.Photos) > 0 {
		e["thumb_url"] = p.Photos[0].ThumbURL
	}
	return e
}

// StartJob cria a carga e a primeira tarefa.
func (s *Store) StartJob(ctx context.Context, destinationID, requestedBy string, target int) error {
	return started(pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		var job string
		err := tx.QueryRow(ctx, `INSERT INTO catalog.ingest_jobs (city_id, requested_by, target_places)
			SELECT id, nullif($2, '')::uuid, $3 FROM catalog.cities WHERE id = $1
			RETURNING id::text`, destinationID, requestedBy, target).Scan(&job)
		if errors.Is(err, pgx.ErrNoRows) {
			return app.ErrNotFound
		}
		if err != nil {
			return err
		}
		return s.queue(ctx, tx, job, app.NewTask{Kind: app.TaskOutline, Payload: struct{}{}})
	}))
}

// started traduz a recusa do índice que deixa uma carga por cidade.
func started(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return app.ErrAlreadyRunning
	}
	return err
}

// lockVersion trava a linha e confere se ninguém a mudou desde que a tela foi aberta.
func lockVersion(ctx context.Context, tx pgx.Tx, table, id string, seen any) error {
	var same bool
	err := tx.QueryRow(ctx, `SELECT updated_at = $2 FROM `+pgx.Identifier{"catalog", table}.Sanitize()+` WHERE id = $1 FOR UPDATE`, id, seen).Scan(&same)
	if errors.Is(err, pgx.ErrNoRows) {
		return app.ErrNotFound
	}
	if err == nil && !same {
		return app.ErrConflict
	}
	return err
}

func coords(p *domain.Point) (lat, lng *float64) {
	if p == nil {
		return nil, nil
	}
	return &p.Lat, &p.Lng
}

// list troca nil por lista vazia.
func list(v []string) []string { return slices.Concat([]string{}, v) }
