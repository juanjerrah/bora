package infra

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"bora/services/api/internal/modules/catalog/internal/app"
	"bora/services/api/internal/modules/catalog/internal/domain"
	"bora/services/api/internal/platform/outbox"
)

// Loading diz em que pé está a carga sob demanda de uma cidade. Vazio: a cidade não é carregada sob
// demanda ou já terminou.
func (s *Store) Loading(ctx context.Context, destinationID string) (app.Loading, error) {
	var l app.Loading
	err := s.DB.QueryRow(ctx, `SELECT
			CASE WHEN j.status = 'running' THEN 'running'
				WHEN EXISTS (SELECT 1 FROM catalog.places p WHERE p.city_id = c.id AND p.status = 'approved') THEN ''
				WHEN j.status IS NULL THEN 'idle' ELSE 'failed' END,
			CASE WHEN j.status IS DISTINCT FROM 'running' THEN ''
				WHEN EXISTS (SELECT 1 FROM catalog.ingest_tasks t WHERE t.job_id = j.id AND t.kind = 'outline'
					AND t.status <> 'done') THEN 'searching'
				WHEN NOT EXISTS (SELECT 1 FROM catalog.ingest_tasks t WHERE t.job_id = j.id AND t.kind = 'photos') THEN 'writing'
				ELSE 'photos' END
		FROM catalog.cities c
		LEFT JOIN LATERAL (SELECT id, status FROM catalog.ingest_jobs
			WHERE city_id = c.id AND (on_demand OR status = 'running') ORDER BY created_at DESC LIMIT 1) j ON true
		WHERE c.id = $1 AND c.on_demand`, destinationID).Scan(&l.Status, &l.Stage)
	if errors.Is(err, pgx.ErrNoRows) {
		return l, nil
	}
	return l, err
}

// StartOnDemand cria a carga sob demanda. Cidade que já tem passeio publicado não faz nada. perDay
// limita quantas começam em 24 horas, somando todo mundo.
func (s *Store) StartOnDemand(ctx context.Context, destinationID, requestedBy string, target, perDay int) error {
	return started(pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		// A trava faz os pedidos simultâneos contarem uns aos outros no limite do dia.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext('catalog.on_demand'))`); err != nil {
			return err
		}
		var ready, running bool
		var today int
		err := tx.QueryRow(ctx, `SELECT
				EXISTS (SELECT 1 FROM catalog.places WHERE city_id = c.id AND status = 'approved'),
				EXISTS (SELECT 1 FROM catalog.ingest_jobs WHERE city_id = c.id AND status = 'running'),
				(SELECT count(*) FROM catalog.ingest_jobs WHERE on_demand AND created_at > now() - interval '24 hours')
			FROM catalog.cities c WHERE c.id = $1 AND c.on_demand`, destinationID).Scan(&ready, &running, &today)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return app.ErrNotFound
		case err != nil || ready:
			return err
		case running:
			return app.ErrAlreadyRunning
		case today >= perDay:
			return app.ErrDailyLimit
		}
		var job string
		err = tx.QueryRow(ctx, `INSERT INTO catalog.ingest_jobs (city_id, requested_by, target_places, on_demand)
			VALUES ($1, nullif($2, '')::uuid, $3, true) RETURNING id::text`, destinationID, requestedBy, target).Scan(&job)
		if err != nil {
			return err
		}
		return s.queue(ctx, tx, job, app.NewTask{Kind: app.TaskOutline, Payload: struct{}{}})
	}))
}

// publishLoaded põe no ar o passeio que tem foto e tudo o que a aprovação exige. O resto fica em
// rascunho, à espera de uma pessoa. reviewed_at continua vazio: ninguém revisou.
func (s *Store) publishLoaded(ctx context.Context, tx pgx.Tx, placeID string) error {
	p, err := s.place(ctx, tx, "true", placeID)
	if errors.Is(err, app.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if p.Status != domain.StatusDraft || len(p.Photos) == 0 || p.ValidateApproval() != nil {
		return nil
	}
	tag, err := tx.Exec(ctx, `UPDATE catalog.places SET status = 'approved', updated_at = now()
		WHERE id = $1 AND status = 'draft' AND edited_at IS NULL AND reviewed_at IS NULL`, placeID)
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE catalog.cities SET status = 'approved', updated_at = now()
		WHERE id = $1 AND status = 'draft' AND on_demand`, p.DestinationID)
	if err != nil {
		return err
	}
	return outbox.Write(ctx, tx, s.Module, eventPlaceApproved, placeEvent(p))
}
