-- +goose Up
-- DER de 2026-12-19: país, estado e cidade deixam de dividir catalog.destinations.
-- Os ids continuam os mesmos, então os ids de cidade guardados em outros módulos seguem válidos.
-- Campos que não existem no tipo novo (ex.: popularidade de um país) não são copiados: só eram
-- usados na cidade.

CREATE TABLE catalog.countries (
    code        text        PRIMARY KEY CHECK (code ~ '^[A-Z]{2}$'), -- ISO 3166-1
    -- Id público, o mesmo de destinations: o app já pode ter guardado.
    id          uuid        NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    slug        text        NOT NULL UNIQUE,
    name        jsonb       NOT NULL,
    locative    jsonb       NOT NULL DEFAULT '{}', -- "no Brasil", para "Populares no Brasil"
    wikidata_id text        NOT NULL DEFAULT '',
    search_text text        NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX countries_search_idx ON catalog.countries USING gin (search_text gin_trgm_ops);

CREATE TABLE catalog.regions (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    country_code text        NOT NULL REFERENCES catalog.countries (code),
    slug         text        NOT NULL UNIQUE,
    code         text        NOT NULL DEFAULT '', -- UF, ex.: RJ
    name         jsonb       NOT NULL,
    search_text  text        NOT NULL DEFAULT '',
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    -- Alvo da FK composta de cities: o estado tem de ser do mesmo país da cidade.
    UNIQUE (id, country_code)
);
CREATE UNIQUE INDEX regions_code_key ON catalog.regions (country_code, code) WHERE code <> '';
CREATE INDEX regions_search_idx ON catalog.regions USING gin (search_text gin_trgm_ops);

CREATE TABLE catalog.cities (
    id              uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    slug            text        NOT NULL UNIQUE,
    country_code    text        NOT NULL REFERENCES catalog.countries (code),
    region_id       uuid, -- vazio quando o país não tem estado no catálogo
    iata_code       text        NOT NULL DEFAULT '', -- ex.: BKK
    name            jsonb       NOT NULL,
    tagline         jsonb       NOT NULL DEFAULT '{}',
    geo             geography(Point, 4326) NOT NULL,
    popularity      smallint    NOT NULL DEFAULT 0 CHECK (popularity BETWEEN 0 AND 100),
    -- Capa escolhida no painel: a URL de uma foto de passeio da cidade. Fica como URL de propósito:
    -- a escolha vale antes de a carga trazer a foto e sobrevive a uma nova carga (ver 00004).
    cover_photo_url text        NOT NULL DEFAULT '',
    status          text        NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'approved')),
    wikipedia_title text        NOT NULL DEFAULT '',
    wikidata_id     text        NOT NULL DEFAULT '',
    -- Nomes em todos os idiomas, sem acento e em minúsculas. Quem grava é o módulo.
    search_text     text        NOT NULL DEFAULT '',
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT cities_region_do_pais FOREIGN KEY (region_id, country_code) REFERENCES catalog.regions (id, country_code)
);
CREATE INDEX cities_geo_idx ON catalog.cities USING gist (geo);
CREATE INDEX cities_search_idx ON catalog.cities USING gin (search_text gin_trgm_ops);
CREATE INDEX cities_country_idx ON catalog.cities (country_code, status);
CREATE INDEX cities_region_idx ON catalog.cities (region_id);

-- Clima típico de cada mês (antes, 12 itens num JSONB).
CREATE TABLE catalog.city_climate (
    city_id    uuid     NOT NULL REFERENCES catalog.cities (id) ON DELETE CASCADE,
    month      smallint NOT NULL CHECK (month BETWEEN 1 AND 12),
    temp_min_c smallint NOT NULL,
    temp_max_c smallint NOT NULL,
    rain       text     NOT NULL CHECK (rain IN ('low', 'medium', 'high')),
    summary    jsonb    NOT NULL DEFAULT '{}',
    PRIMARY KEY (city_id, month)
);

-- Fonte e confiança de cada campo da cidade (P-23).
CREATE TABLE catalog.city_field_sources (
    city_id    uuid NOT NULL REFERENCES catalog.cities (id) ON DELETE CASCADE,
    field      text NOT NULL,
    source     text NOT NULL DEFAULT '',
    confidence text NOT NULL DEFAULT '' CHECK (confidence IN ('', 'high', 'medium', 'low')),
    PRIMARY KEY (city_id, field)
);

-- Listas editoriais do Início (P-04): antes, uma coluna por lista (world_rank, country_rank).
CREATE TABLE catalog.editorial_lists (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    code         text        NOT NULL UNIQUE, -- world ou country-BR
    country_code text        REFERENCES catalog.countries (code) ON DELETE CASCADE,
    title        jsonb       NOT NULL DEFAULT '{}',
    created_at   timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT editorial_lists_codigo CHECK (
        (code = 'world' AND country_code IS NULL) OR code = 'country-' || country_code)
);

-- Posições podem empatar: a ordem final desempata por popularidade e slug, como antes.
CREATE TABLE catalog.editorial_list_items (
    list_id  uuid     NOT NULL REFERENCES catalog.editorial_lists (id) ON DELETE CASCADE,
    city_id  uuid     NOT NULL REFERENCES catalog.cities (id) ON DELETE CASCADE,
    position smallint NOT NULL CHECK (position > 0),
    PRIMARY KEY (list_id, city_id)
);
CREATE INDEX editorial_list_items_order_idx ON catalog.editorial_list_items (list_id, position);
CREATE INDEX editorial_list_items_city_idx ON catalog.editorial_list_items (city_id);

-- Cópia dos dados ---------------------------------------------------------------------------

INSERT INTO catalog.countries (code, id, slug, name, locative, wikidata_id, search_text, created_at, updated_at)
SELECT country_code, id, slug, name, locative, wikidata_id, search_text, created_at, updated_at
FROM catalog.destinations WHERE kind = 'country';

INSERT INTO catalog.regions (id, country_code, slug, code, name, search_text, created_at, updated_at)
SELECT id, country_code, slug, code, name, search_text, created_at, updated_at
FROM catalog.destinations WHERE kind = 'region';

INSERT INTO catalog.cities (id, slug, country_code, region_id, iata_code, name, tagline, geo, popularity,
    cover_photo_url, status, wikipedia_title, wikidata_id, search_text, created_at, updated_at)
SELECT d.id, d.slug, d.country_code, r.id, d.code, d.name, d.tagline, d.geo, d.popularity,
    d.cover_photo_url, d.status, d.wikipedia_title, d.wikidata_id, d.search_text, d.created_at, d.updated_at
FROM catalog.destinations d
LEFT JOIN catalog.destinations r ON r.id = d.parent_id AND r.kind = 'region'
WHERE d.kind = 'city';

-- Um mês repetido no JSONB fica com o primeiro.
INSERT INTO catalog.city_climate (city_id, month, temp_min_c, temp_max_c, rain, summary)
SELECT DISTINCT ON (d.id, (m.v ->> 'month')::smallint)
    d.id, (m.v ->> 'month')::smallint, round((m.v ->> 'temp_min_c')::numeric), round((m.v ->> 'temp_max_c')::numeric),
    m.v ->> 'rain', CASE WHEN jsonb_typeof(m.v -> 'text') = 'object' THEN m.v -> 'text' ELSE '{}' END
FROM catalog.destinations d, jsonb_array_elements(d.climate) WITH ORDINALITY AS m (v, n)
WHERE d.kind = 'city'
ORDER BY d.id, (m.v ->> 'month')::smallint, m.n;

INSERT INTO catalog.city_field_sources (city_id, field, source, confidence)
SELECT d.id, s.key, coalesce(s.value ->> 'source', ''), coalesce(s.value ->> 'confidence', '')
FROM catalog.destinations d, jsonb_each(d.sources) s
WHERE d.kind = 'city' AND jsonb_typeof(s.value) = 'object';

INSERT INTO catalog.editorial_lists (code, title)
VALUES ('world', '{"pt-BR": "Populares no mundo", "en-US": "Popular worldwide", "es-ES": "Populares en el mundo"}');

INSERT INTO catalog.editorial_lists (code, country_code, title)
SELECT 'country-' || code, code, jsonb_strip_nulls(jsonb_build_object(
    'pt-BR', 'Populares ' || (locative ->> 'pt-BR'),
    'en-US', 'Popular ' || (locative ->> 'en-US'),
    'es-ES', 'Populares ' || (locative ->> 'es-ES')))
FROM catalog.countries;

INSERT INTO catalog.editorial_list_items (list_id, city_id, position)
SELECT l.id, d.id, d.world_rank
FROM catalog.destinations d JOIN catalog.editorial_lists l ON l.code = 'world'
WHERE d.kind = 'city' AND d.world_rank IS NOT NULL;

INSERT INTO catalog.editorial_list_items (list_id, city_id, position)
SELECT l.id, d.id, d.country_rank
FROM catalog.destinations d JOIN catalog.editorial_lists l ON l.code = 'country-' || d.country_code
WHERE d.kind = 'city' AND d.country_rank IS NOT NULL;

-- Passeios e cargas passam a apontar só para cidade --------------------------------------------

DROP VIEW catalog.live_cities;

ALTER TABLE catalog.places DROP CONSTRAINT places_destination_id_fkey;
ALTER TABLE catalog.places RENAME COLUMN destination_id TO city_id;
ALTER TABLE catalog.places RENAME CONSTRAINT places_destination_id_slug_key TO places_city_id_slug_key;
ALTER INDEX catalog.places_destination_idx RENAME TO places_city_idx;
ALTER TABLE catalog.places ADD CONSTRAINT places_city_id_fkey FOREIGN KEY (city_id) REFERENCES catalog.cities (id);

ALTER TABLE catalog.ingest_jobs DROP CONSTRAINT ingest_jobs_destination_id_fkey;
ALTER TABLE catalog.ingest_jobs RENAME COLUMN destination_id TO city_id;
ALTER INDEX catalog.ingest_jobs_destination_idx RENAME TO ingest_jobs_city_idx;
ALTER TABLE catalog.ingest_jobs ADD CONSTRAINT ingest_jobs_city_id_fkey FOREIGN KEY (city_id) REFERENCES catalog.cities (id);

DROP TABLE catalog.destinations;

-- O que o app enxerga: cidade aprovada que já tem passeio aprovado.
CREATE VIEW catalog.live_cities AS
SELECT c.*, (SELECT count(*) FROM catalog.places p WHERE p.city_id = c.id AND p.status = 'approved') AS places_count
FROM catalog.cities c
WHERE c.status = 'approved'
  AND EXISTS (SELECT 1 FROM catalog.places p WHERE p.city_id = c.id AND p.status = 'approved');

-- Leitura no formato da API: país, estado e cidade numa lista só, como o app já recebe (busca
-- RF-14, telas de país e de cidade). É só uma visão: os dados ficam nas tabelas acima. O filtro por
-- id ou por texto desce para cada parte e usa os índices de cada tabela.
CREATE VIEW catalog.destination_rows AS
SELECT co.id, co.slug, 'country'::text AS kind, NULL::uuid AS parent_id, co.code AS country_code, ''::text AS code,
    co.name, co.locative, '{}'::jsonb AS tagline, NULL::geography(Point, 4326) AS geo, '[]'::jsonb AS climate,
    0::smallint AS popularity, NULL::smallint AS country_rank, NULL::smallint AS world_rank,
    'approved'::text AS status, ''::text AS wikipedia_title, co.search_text, ''::text AS cover_photo_url, co.updated_at
FROM catalog.countries co
UNION ALL
SELECT r.id, r.slug, 'region', co.id, r.country_code, r.code, r.name, '{}', '{}', NULL, '[]', 0, NULL, NULL,
    'approved', '', r.search_text, '', r.updated_at
FROM catalog.regions r JOIN catalog.countries co ON co.code = r.country_code
UNION ALL
SELECT ci.id, ci.slug, 'city', coalesce(ci.region_id, co.id), ci.country_code, ci.iata_code, ci.name, '{}', ci.tagline,
    ci.geo,
    coalesce((SELECT jsonb_agg(jsonb_build_object('month', m.month, 'temp_min_c', m.temp_min_c,
            'temp_max_c', m.temp_max_c, 'rain', m.rain, 'text', m.summary) ORDER BY m.month)
        FROM catalog.city_climate m WHERE m.city_id = ci.id), '[]'),
    ci.popularity,
    (SELECT i.position FROM catalog.editorial_list_items i JOIN catalog.editorial_lists l ON l.id = i.list_id
        WHERE i.city_id = ci.id AND l.country_code = ci.country_code),
    (SELECT i.position FROM catalog.editorial_list_items i JOIN catalog.editorial_lists l ON l.id = i.list_id
        WHERE i.city_id = ci.id AND l.code = 'world'),
    ci.status, ci.wikipedia_title, ci.search_text, ci.cover_photo_url, ci.updated_at
FROM catalog.cities ci JOIN catalog.countries co ON co.code = ci.country_code;

-- +goose Down
DROP VIEW catalog.destination_rows;
DROP VIEW catalog.live_cities;

CREATE TABLE catalog.destinations (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug            text        NOT NULL UNIQUE,
    kind            text        NOT NULL CHECK (kind IN ('country', 'region', 'city')),
    parent_id       uuid        REFERENCES catalog.destinations (id),
    country_code    text        NOT NULL CHECK (country_code ~ '^[A-Z]{2}$'),
    code            text        NOT NULL DEFAULT '',
    name            jsonb       NOT NULL,
    locative        jsonb       NOT NULL DEFAULT '{}',
    tagline         jsonb       NOT NULL DEFAULT '{}',
    geo             geography(Point, 4326),
    climate         jsonb       NOT NULL DEFAULT '[]',
    popularity      smallint    NOT NULL DEFAULT 0 CHECK (popularity BETWEEN 0 AND 100),
    country_rank    smallint    CHECK (country_rank > 0),
    world_rank      smallint    CHECK (world_rank > 0),
    status          text        NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'approved')),
    wikipedia_title text        NOT NULL DEFAULT '',
    wikidata_id     text        NOT NULL DEFAULT '',
    sources         jsonb       NOT NULL DEFAULT '{}',
    search_text     text        NOT NULL DEFAULT '',
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    cover_photo_url text        NOT NULL DEFAULT '',
    CONSTRAINT destinations_city_com_geo CHECK (kind <> 'city' OR geo IS NOT NULL)
);
CREATE INDEX destinations_geo_idx ON catalog.destinations USING gist (geo);
CREATE INDEX destinations_search_idx ON catalog.destinations USING gin (search_text gin_trgm_ops);
CREATE INDEX destinations_parent_idx ON catalog.destinations (parent_id);
CREATE INDEX destinations_country_idx ON catalog.destinations (country_code, kind);

INSERT INTO catalog.destinations (id, slug, kind, country_code, name, locative, status, wikidata_id, search_text,
    created_at, updated_at)
SELECT id, slug, 'country', code, name, locative, 'approved', wikidata_id, search_text, created_at, updated_at
FROM catalog.countries;

INSERT INTO catalog.destinations (id, slug, kind, parent_id, country_code, code, name, status, search_text,
    created_at, updated_at)
SELECT r.id, r.slug, 'region', c.id, r.country_code, r.code, r.name, 'approved', r.search_text, r.created_at, r.updated_at
FROM catalog.regions r JOIN catalog.countries c ON c.code = r.country_code;

INSERT INTO catalog.destinations (id, slug, kind, parent_id, country_code, code, name, tagline, geo, climate,
    popularity, country_rank, world_rank, status, wikipedia_title, wikidata_id, sources, search_text,
    created_at, updated_at, cover_photo_url)
SELECT ci.id, ci.slug, 'city', coalesce(ci.region_id, co.id), ci.country_code, ci.iata_code, ci.name, ci.tagline, ci.geo,
    coalesce((SELECT jsonb_agg(jsonb_build_object('month', m.month, 'temp_min_c', m.temp_min_c,
            'temp_max_c', m.temp_max_c, 'rain', m.rain, 'text', m.summary) ORDER BY m.month)
        FROM catalog.city_climate m WHERE m.city_id = ci.id), '[]'),
    ci.popularity,
    (SELECT i.position FROM catalog.editorial_list_items i JOIN catalog.editorial_lists l ON l.id = i.list_id
        WHERE i.city_id = ci.id AND l.code = 'country-' || ci.country_code),
    (SELECT i.position FROM catalog.editorial_list_items i JOIN catalog.editorial_lists l ON l.id = i.list_id
        WHERE i.city_id = ci.id AND l.code = 'world'),
    ci.status, ci.wikipedia_title, ci.wikidata_id,
    coalesce((SELECT jsonb_object_agg(s.field, jsonb_build_object('source', s.source, 'confidence', s.confidence))
        FROM catalog.city_field_sources s WHERE s.city_id = ci.id), '{}'),
    ci.search_text, ci.created_at, ci.updated_at, ci.cover_photo_url
FROM catalog.cities ci JOIN catalog.countries co ON co.code = ci.country_code;

ALTER TABLE catalog.places DROP CONSTRAINT places_city_id_fkey;
ALTER TABLE catalog.places RENAME COLUMN city_id TO destination_id;
ALTER TABLE catalog.places RENAME CONSTRAINT places_city_id_slug_key TO places_destination_id_slug_key;
ALTER INDEX catalog.places_city_idx RENAME TO places_destination_idx;
ALTER TABLE catalog.places ADD CONSTRAINT places_destination_id_fkey
    FOREIGN KEY (destination_id) REFERENCES catalog.destinations (id);

ALTER TABLE catalog.ingest_jobs DROP CONSTRAINT ingest_jobs_city_id_fkey;
ALTER TABLE catalog.ingest_jobs RENAME COLUMN city_id TO destination_id;
ALTER INDEX catalog.ingest_jobs_city_idx RENAME TO ingest_jobs_destination_idx;
ALTER TABLE catalog.ingest_jobs ADD CONSTRAINT ingest_jobs_destination_id_fkey
    FOREIGN KEY (destination_id) REFERENCES catalog.destinations (id);

DROP TABLE catalog.editorial_list_items;
DROP TABLE catalog.editorial_lists;
DROP TABLE catalog.city_field_sources;
DROP TABLE catalog.city_climate;
DROP TABLE catalog.cities;
DROP TABLE catalog.regions;
DROP TABLE catalog.countries;

CREATE VIEW catalog.live_cities AS
SELECT d.*, (SELECT count(*) FROM catalog.places p WHERE p.destination_id = d.id AND p.status = 'approved') AS places_count
FROM catalog.destinations d
WHERE d.kind = 'city' AND d.status = 'approved'
  AND EXISTS (SELECT 1 FROM catalog.places p WHERE p.destination_id = d.id AND p.status = 'approved');
