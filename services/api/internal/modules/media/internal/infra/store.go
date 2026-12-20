// Package infra guarda as fotos no PostgreSQL.
package infra

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"bora/services/api/internal/modules/media/internal/photo"
)

// maxUnused limita as fotos enviadas e ainda sem avaliação, por pessoa e por dia.
const maxUnused = 30

// Erros que a camada HTTP traduz.
var (
	ErrNotFound = errors.New("foto não encontrada")
	ErrTooMany  = errors.New("fotos demais sem avaliação")
)

// Store guarda as fotos no schema media.
type Store struct{ DB *pgxpool.Pool }

// File é uma foto guardada, sem os bytes.
type File struct {
	ID            string
	Width, Height int
}

// CheckRoom apaga as sobras antigas da pessoa e diz se ela ainda pode enviar.
func (s *Store) CheckRoom(ctx context.Context, userID string) error {
	_, err := s.DB.Exec(ctx, `DELETE FROM media.media_files
		WHERE user_id = $1 AND NOT attached AND created_at < now() - interval '1 day'`, userID)
	if err != nil {
		return err
	}
	var n int
	err = s.DB.QueryRow(ctx, `SELECT count(*) FROM media.media_files WHERE user_id = $1 AND NOT attached`, userID).Scan(&n)
	if err == nil && n >= maxUnused {
		return ErrTooMany
	}
	return err
}

// Save guarda uma foto nova.
func (s *Store) Save(ctx context.Context, userID string, p photo.Photo) (File, error) {
	f := File{Width: p.Width, Height: p.Height}
	// Metadados e bytes numa transação só, em tabelas separadas.
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `INSERT INTO media.media_files (user_id, width, height) VALUES ($1, $2, $3)
			RETURNING id::text`, userID, p.Width, p.Height).Scan(&f.ID)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO media.media_blobs (media_id, variant, bytes) VALUES ($1, 'full', $2), ($1, 'thumb', $3)`,
			f.ID, p.Full, p.Thumb)
		return err
	})
	return f, err
}

// Bytes devolve o JPEG da foto ou da miniatura.
func (s *Store) Bytes(ctx context.Context, id string, thumb bool) ([]byte, error) {
	var b []byte
	err := s.DB.QueryRow(ctx, `SELECT bytes FROM media.media_blobs
		WHERE media_id = $1 AND variant = CASE WHEN $2 THEN 'thumb' ELSE 'full' END`, id, thumb).Scan(&b)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return b, err
}

// Files busca fotos em lote.
func (s *Store) Files(ctx context.Context, ids []string) ([]File, error) {
	rows, err := s.DB.Query(ctx, `SELECT id::text, width, height FROM media.media_files WHERE id = ANY($1::uuid[])`, ids)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[File])
}

// Claim marca as fotos como usadas. Devolve false, sem marcar nada, se alguma não é da pessoa.
func (s *Store) Claim(ctx context.Context, userID string, ids []string) (bool, error) {
	errMissing := errors.New("falta foto")
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE media.media_files SET attached = true WHERE user_id = $1 AND id = ANY($2::uuid[])`, userID, ids)
		if err == nil && int(tag.RowsAffected()) != len(ids) {
			return errMissing
		}
		return err
	})
	if errors.Is(err, errMissing) {
		return false, nil
	}
	return err == nil, err
}

// Delete apaga fotos da pessoa.
func (s *Store) Delete(ctx context.Context, userID string, ids []string) error {
	_, err := s.DB.Exec(ctx, `DELETE FROM media.media_files WHERE user_id = $1 AND id = ANY($2::uuid[])`, userID, ids)
	return err
}

// Purge apaga todas as fotos da pessoa.
func (s *Store) Purge(ctx context.Context, userID string) error {
	_, err := s.DB.Exec(ctx, `DELETE FROM media.media_files WHERE user_id = $1`, userID)
	return err
}
