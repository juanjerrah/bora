// Package outbox grava eventos na mesma transação da mudança e os publica depois (P-31).
package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"bora/services/api/internal/platform/events"
)

// SecretKey é a chave do payload que não fica guardada: depois de publicar, o relay a
// apaga da linha do outbox. Use para o que só o consumidor precisa ver (ex.: código de login).
const SecretKey = "secret"

const batchSize = 100

// Write grava um evento no outbox do módulo, dentro da transação tx.
func Write(ctx context.Context, tx pgx.Tx, module, name string, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("evento %s: %w", name, err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO `+table(module)+` (name, payload) VALUES ($1, $2)`, name, body)
	if err != nil {
		return fmt.Errorf("evento %s: %w", name, err)
	}
	return nil
}

// Publisher entrega um evento e só volta sem erro quando o broker confirmou.
type Publisher interface {
	Publish(ctx context.Context, e events.Envelope) error
}

// Relay publica os eventos pendentes de cada módulo.
type Relay struct {
	DB       *pgxpool.Pool
	Pub      Publisher
	Modules  []string
	Interval time.Duration
	Log      *slog.Logger
}

// Run publica até ctx ser cancelado. A entrega é "pelo menos uma vez":
// se o processo cair entre publicar e marcar, o evento sai de novo.
func (r *Relay) Run(ctx context.Context) {
	t := time.NewTicker(r.Interval)
	defer t.Stop()
	for {
		for _, m := range r.Modules {
			for {
				n, err := r.flush(ctx, m)
				if err != nil && ctx.Err() == nil {
					r.Log.Warn("outbox não publicado, tentando de novo", "module", m, "error", err)
				}
				if err != nil || n < batchSize {
					break
				}
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// flush publica um lote do módulo. SKIP LOCKED deixa vários workers rodarem juntos.
func (r *Relay) flush(ctx context.Context, module string) (int, error) {
	tx, err := r.DB.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()

	rows, err := tx.Query(ctx, `SELECT id::text, name, payload, occurred_at FROM `+table(module)+`
		WHERE published_at IS NULL ORDER BY occurred_at LIMIT $1 FOR UPDATE SKIP LOCKED`, batchSize)
	if err != nil {
		return 0, err
	}
	batch, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (events.Envelope, error) {
		e := events.Envelope{Source: module}
		err := row.Scan(&e.ID, &e.Name, &e.Payload, &e.OccurredAt)
		e.OccurredAt = e.OccurredAt.UTC()
		return e, err
	})
	if err != nil || len(batch) == 0 {
		return 0, err
	}

	// O que já saiu é marcado mesmo que um evento do meio do lote falhe.
	var ids []string
	var pubErr error
	for _, e := range batch {
		if pubErr = r.Pub.Publish(ctx, e); pubErr != nil {
			break
		}
		ids = append(ids, e.ID)
	}
	if len(ids) > 0 {
		_, err = tx.Exec(ctx, `UPDATE `+table(module)+`
			SET published_at = now(), payload = payload - $2::text WHERE id = ANY($1::uuid[])`, ids, SecretKey)
		if err != nil {
			return 0, err
		}
		if err := tx.Commit(ctx); err != nil {
			return 0, err
		}
	}
	return len(ids), pubErr
}

func table(module string) string { return pgx.Identifier{module, "outbox"}.Sanitize() }
