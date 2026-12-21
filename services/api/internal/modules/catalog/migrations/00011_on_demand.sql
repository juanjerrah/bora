-- +goose Up
-- Carga sob demanda: a cidade entra na busca sem passeios (on_demand) e a primeira pessoa que abre o
-- baralho dela dispara a carga. O que passa nas conferências é publicado sem revisão, e fica sem
-- reviewed_at para o painel saber que ninguém olhou.
ALTER TABLE catalog.cities ADD COLUMN on_demand boolean NOT NULL DEFAULT false;

ALTER TABLE catalog.ingest_jobs ADD COLUMN on_demand boolean NOT NULL DEFAULT false;
CREATE INDEX ingest_jobs_on_demand_idx ON catalog.ingest_jobs (created_at) WHERE on_demand;

ALTER TABLE catalog.place_photos DROP CONSTRAINT place_photos_source_check;
ALTER TABLE catalog.place_photos ADD CONSTRAINT place_photos_source_check
    CHECK (source IN ('wikimedia', 'unsplash', 'pexels', 'pixabay', 'google'));

-- O que o Google Maps diz do passeio. Fica separado do catálogo e da nota do Bora (place_ratings)
-- porque os termos do Google limitam guardar estes dados: em produção basta esvaziar a tabela.
CREATE TABLE catalog.place_google (
    place_id     uuid        PRIMARY KEY REFERENCES catalog.places (id) ON DELETE CASCADE,
    google_id    text        NOT NULL,
    rating       real        CHECK (rating BETWEEN 1 AND 5),
    rating_count integer     NOT NULL DEFAULT 0 CHECK (rating_count >= 0),
    maps_url     text        NOT NULL DEFAULT '',
    hours        jsonb, -- regularOpeningHours.periods, como veio
    photos       jsonb       NOT NULL DEFAULT '[]', -- só autor e tamanho: a foto é pedida ao Google ao ser vista
    fetched_at   timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE catalog.place_google;
DELETE FROM catalog.place_photos WHERE source = 'google';
ALTER TABLE catalog.place_photos DROP CONSTRAINT place_photos_source_check;
ALTER TABLE catalog.place_photos ADD CONSTRAINT place_photos_source_check
    CHECK (source IN ('wikimedia', 'unsplash', 'pexels', 'pixabay'));
ALTER TABLE catalog.ingest_jobs DROP COLUMN on_demand;
ALTER TABLE catalog.cities DROP COLUMN on_demand;
