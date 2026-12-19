-- +goose Up
-- Países, estados e cidades na mesma tabela: a busca (RF-14) procura nos três.
CREATE TABLE catalog.destinations (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug            text        NOT NULL UNIQUE,
    kind            text        NOT NULL CHECK (kind IN ('country', 'region', 'city')),
    parent_id       uuid        REFERENCES catalog.destinations (id),
    country_code    text        NOT NULL CHECK (country_code ~ '^[A-Z]{2}$'),
    -- Sigla curta: aeroporto na cidade (BKK), UF no estado (RJ).
    code            text        NOT NULL DEFAULT '',
    -- Textos por idioma: {"pt-BR": "...", "en-US": "...", "es-ES": "..."} (P-25).
    name            jsonb       NOT NULL,
    -- Só em países: "no Brasil", "na França", para montar "Populares no Brasil".
    locative        jsonb       NOT NULL DEFAULT '{}',
    tagline         jsonb       NOT NULL DEFAULT '{}',
    geo             geography(Point, 4326),
    -- 12 itens: {"month", "temp_min_c", "temp_max_c", "rain", "text": {...}}.
    climate         jsonb       NOT NULL DEFAULT '[]',
    popularity      smallint    NOT NULL DEFAULT 0 CHECK (popularity BETWEEN 0 AND 100),
    -- Posição nas listas editoriais do Início (P-04). Vazio = fora da lista.
    country_rank    smallint    CHECK (country_rank > 0),
    world_rank      smallint    CHECK (world_rank > 0),
    status          text        NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'approved')),
    wikipedia_title text        NOT NULL DEFAULT '',
    wikidata_id     text        NOT NULL DEFAULT '',
    sources         jsonb       NOT NULL DEFAULT '{}',
    -- Nomes em todos os idiomas, sem acento e em minúsculas. Quem grava é o módulo.
    search_text     text        NOT NULL DEFAULT '',
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT destinations_city_com_geo CHECK (kind <> 'city' OR geo IS NOT NULL)
);
CREATE INDEX destinations_geo_idx ON catalog.destinations USING gist (geo);
CREATE INDEX destinations_search_idx ON catalog.destinations USING gin (search_text gin_trgm_ops);
CREATE INDEX destinations_parent_idx ON catalog.destinations (parent_id);
CREATE INDEX destinations_country_idx ON catalog.destinations (country_code, kind);

CREATE TABLE catalog.places (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    destination_id     uuid        NOT NULL REFERENCES catalog.destinations (id),
    slug               text        NOT NULL,
    status             text        NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'approved', 'rejected')),
    name               jsonb       NOT NULL,
    kind               jsonb       NOT NULL DEFAULT '{}', -- "Museu de arte"
    neighborhood       text        NOT NULL DEFAULT '',
    categories         text[]      NOT NULL DEFAULT '{}', -- mesmos valores dos interesses do perfil (P-08)
    description        jsonb       NOT NULL DEFAULT '{}',
    about              jsonb       NOT NULL DEFAULT '{}',
    tips               jsonb       NOT NULL DEFAULT '{}', -- lista por idioma
    geo                geography(Point, 4326),
    duration_min       integer     NOT NULL CHECK (duration_min > 0), -- minutos
    duration_max       integer     NOT NULL,
    best_time          text        NOT NULL,
    -- Atributos que o Refinar usa (P-21).
    full_day           boolean     NOT NULL DEFAULT false,
    season_months      smallint[]  NOT NULL,
    period_fit         jsonb       NOT NULL,
    alternatives       text[]      NOT NULL DEFAULT '{}', -- slugs no mesmo destino
    popularity         smallint    NOT NULL DEFAULT 0 CHECK (popularity BETWEEN 0 AND 100),
    wikipedia_title    text        NOT NULL DEFAULT '',
    wikidata_id        text        NOT NULL DEFAULT '',
    sources            jsonb       NOT NULL DEFAULT '{}', -- fonte e confiança por campo (P-23)
    translation_sample boolean     NOT NULL DEFAULT false, -- en e es entram na amostra de revisão (P-25)
    edited_at          timestamptz,                       -- mexido por gente: a carga não sobrescreve
    reviewed_by        uuid,
    reviewed_at        timestamptz,
    rating_avg         numeric(2, 1),                     -- cópia mantida por evento de reviews
    rating_count       integer     NOT NULL DEFAULT 0,
    created_at         timestamptz NOT NULL DEFAULT now(),
    updated_at         timestamptz NOT NULL DEFAULT now(),
    UNIQUE (destination_id, slug),
    CONSTRAINT places_duracao CHECK (duration_max >= duration_min),
    CONSTRAINT places_aprovado_com_geo CHECK (status <> 'approved' OR geo IS NOT NULL)
);
CREATE INDEX places_destination_idx ON catalog.places (destination_id, status, popularity DESC);
CREATE INDEX places_categories_idx ON catalog.places USING gin (categories);
CREATE INDEX places_geo_idx ON catalog.places USING gist (geo) WHERE status = 'approved';

CREATE TABLE catalog.place_photos (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    place_id        uuid        NOT NULL REFERENCES catalog.places (id) ON DELETE CASCADE,
    position        integer     NOT NULL,
    url             text        NOT NULL,
    thumb_url       text        NOT NULL,
    page_url        text        NOT NULL,
    width           integer     NOT NULL,
    height          integer     NOT NULL,
    source          text        NOT NULL CHECK (source IN ('wikimedia', 'unsplash', 'pexels')),
    author          text        NOT NULL,
    license         text        NOT NULL,
    license_url     text        NOT NULL DEFAULT '',
    credit_required boolean     NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (place_id, url)
);
CREATE INDEX place_photos_order_idx ON catalog.place_photos (place_id, position);

-- Uma carga por cidade, dividida em tarefas que a fila processa e repete uma a uma.
CREATE TABLE catalog.ingest_jobs (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    destination_id uuid        NOT NULL REFERENCES catalog.destinations (id),
    requested_by   uuid,
    target_places  integer     NOT NULL,
    status         text        NOT NULL DEFAULT 'running' CHECK (status IN ('running', 'done', 'failed')),
    model          text        NOT NULL DEFAULT '',
    input_tokens   bigint      NOT NULL DEFAULT 0,
    output_tokens  bigint      NOT NULL DEFAULT 0,
    created_at     timestamptz NOT NULL DEFAULT now(),
    finished_at    timestamptz
);
CREATE UNIQUE INDEX ingest_jobs_uma_por_cidade ON catalog.ingest_jobs (destination_id) WHERE status = 'running';
CREATE INDEX ingest_jobs_destination_idx ON catalog.ingest_jobs (destination_id, created_at DESC);

CREATE TABLE catalog.ingest_tasks (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id     uuid        NOT NULL REFERENCES catalog.ingest_jobs (id) ON DELETE CASCADE,
    kind       text        NOT NULL CHECK (kind IN ('outline', 'places', 'photos')),
    payload    jsonb       NOT NULL DEFAULT '{}',
    status     text        NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'running', 'done', 'failed')),
    attempts   integer     NOT NULL DEFAULT 0,
    error      text        NOT NULL DEFAULT '',
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX ingest_tasks_job_idx ON catalog.ingest_tasks (job_id);

-- O que o app enxerga: cidade aprovada que já tem passeio aprovado.
CREATE VIEW catalog.live_cities AS
SELECT d.*, (SELECT count(*) FROM catalog.places p WHERE p.destination_id = d.id AND p.status = 'approved') AS places_count
FROM catalog.destinations d
WHERE d.kind = 'city' AND d.status = 'approved'
  AND EXISTS (SELECT 1 FROM catalog.places p WHERE p.destination_id = d.id AND p.status = 'approved');

-- +goose Down
DROP VIEW catalog.live_cities;
DROP TABLE catalog.ingest_tasks;
DROP TABLE catalog.ingest_jobs;
DROP TABLE catalog.place_photos;
DROP TABLE catalog.places;
DROP TABLE catalog.destinations;
