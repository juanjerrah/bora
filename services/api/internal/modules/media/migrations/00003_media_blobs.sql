-- +goose Up
-- DER de 2026-12-19: os bytes saem da tabela de metadados. Listar fotos não lê mais o TOAST, e
-- quando houver nuvem (P-27) basta preencher storage_key e esvaziar media_blobs.

CREATE TABLE media.media_blobs (
    media_id uuid  NOT NULL REFERENCES media.media_files (id) ON DELETE CASCADE,
    variant  text  NOT NULL CHECK (variant IN ('full', 'thumb')),
    bytes    bytea NOT NULL,
    PRIMARY KEY (media_id, variant)
);
-- JPEG não comprime mais: evita o trabalho de tentar.
ALTER TABLE media.media_blobs ALTER COLUMN bytes SET STORAGE EXTERNAL;

INSERT INTO media.media_blobs (media_id, variant, bytes)
SELECT id, 'full', full_jpeg FROM media.media_files
UNION ALL
SELECT id, 'thumb', thumb_jpeg FROM media.media_files;

ALTER TABLE media.media_files
    ADD COLUMN storage_key text, -- chave na nuvem; vazio enquanto os bytes ficam no banco
    DROP COLUMN full_jpeg,
    DROP COLUMN thumb_jpeg;

-- +goose Down
ALTER TABLE media.media_files
    ADD COLUMN full_jpeg  bytea,
    ADD COLUMN thumb_jpeg bytea;

UPDATE media.media_files f SET
    full_jpeg = (SELECT bytes FROM media.media_blobs WHERE media_id = f.id AND variant = 'full'),
    thumb_jpeg = (SELECT bytes FROM media.media_blobs WHERE media_id = f.id AND variant = 'thumb');

-- Foto que só existe na nuvem não cabe no formato antigo.
DELETE FROM media.media_files WHERE full_jpeg IS NULL OR thumb_jpeg IS NULL;

ALTER TABLE media.media_files
    ALTER COLUMN full_jpeg SET NOT NULL,
    ALTER COLUMN thumb_jpeg SET NOT NULL,
    ALTER COLUMN full_jpeg SET STORAGE EXTERNAL,
    ALTER COLUMN thumb_jpeg SET STORAGE EXTERNAL,
    DROP COLUMN storage_key;

DROP TABLE media.media_blobs;
