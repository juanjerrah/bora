-- +goose Up
-- Fotos enviadas pelas pessoas, já reduzidas e sem os dados da câmera. Ficam no banco até haver
-- uma nuvem escolhida (P-27). user_id é id de outro módulo, sem chave estrangeira (P-31).
CREATE TABLE media.media_files (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid        NOT NULL,
    width      integer     NOT NULL,
    height     integer     NOT NULL,
    full_jpeg  bytea       NOT NULL,
    thumb_jpeg bytea       NOT NULL,
    -- Falso até alguma avaliação usar a foto. O que sobra de formulário abandonado é apagado.
    attached   boolean     NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX media_files_user_idx ON media.media_files (user_id, attached);
-- JPEG não comprime mais: evita o trabalho de tentar.
ALTER TABLE media.media_files
    ALTER COLUMN full_jpeg SET STORAGE EXTERNAL,
    ALTER COLUMN thumb_jpeg SET STORAGE EXTERNAL;

-- +goose Down
DROP TABLE media.media_files;
