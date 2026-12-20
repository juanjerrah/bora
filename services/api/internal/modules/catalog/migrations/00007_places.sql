-- +goose Up
-- DER de 2026-12-19: o que places guardava em arrays e JSONB vira tabela. JSONB fica só para
-- texto traduzido ({"pt-BR": ..., "en-US": ..., "es-ES": ...}, P-25).

-- Domínios ----------------------------------------------------------------------------------

-- Os mesmos valores dos interesses do perfil (P-08).
CREATE TABLE catalog.categories (
    code     text     PRIMARY KEY CHECK (code ~ '^[a-z_]+$'),
    name     jsonb    NOT NULL DEFAULT '{}',
    position smallint NOT NULL DEFAULT 0
);
INSERT INTO catalog.categories (code, name, position) VALUES
    ('beaches', '{"pt-BR": "Praias", "en-US": "Beaches", "es-ES": "Playas"}', 1),
    ('nature', '{"pt-BR": "Natureza", "en-US": "Nature", "es-ES": "Naturaleza"}', 2),
    ('museums', '{"pt-BR": "Museus", "en-US": "Museums", "es-ES": "Museos"}', 3),
    ('food', '{"pt-BR": "Gastronomia", "en-US": "Food", "es-ES": "Gastronomía"}', 4),
    ('viewpoints', '{"pt-BR": "Mirantes", "en-US": "Viewpoints", "es-ES": "Miradores"}', 5),
    ('history', '{"pt-BR": "História", "en-US": "History", "es-ES": "Historia"}', 6),
    ('street_art', '{"pt-BR": "Arte de rua", "en-US": "Street art", "es-ES": "Arte urbano"}', 7),
    ('nightlife', '{"pt-BR": "Vida noturna", "en-US": "Nightlife", "es-ES": "Vida nocturna"}', 8),
    ('adventure', '{"pt-BR": "Aventura", "en-US": "Adventure", "es-ES": "Aventura"}', 9),
    ('shopping', '{"pt-BR": "Compras", "en-US": "Shopping", "es-ES": "Compras"}', 10);

-- Tipo do passeio ("Museu de arte"), antes texto traduzido repetido em cada passeio.
CREATE TABLE catalog.place_types (
    id   uuid  PRIMARY KEY DEFAULT gen_random_uuid(),
    slug text  NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
    name jsonb NOT NULL
);

-- Licenças das fotos (P-24): link e exigência de crédito dependem da licença, não da foto.
CREATE TABLE catalog.licenses (
    code            text    PRIMARY KEY, -- como a fonte escreve, ex.: CC BY-SA 4.0
    url             text    NOT NULL DEFAULT '',
    credit_required boolean NOT NULL
);

-- Bairros de cada cidade (base para agrupar o dia por região no Otimizar).
CREATE TABLE catalog.neighborhoods (
    id      uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    city_id uuid NOT NULL REFERENCES catalog.cities (id) ON DELETE CASCADE,
    name    text NOT NULL CHECK (name <> ''),
    UNIQUE (city_id, name),
    UNIQUE (id, city_id)
);

-- Filhas de places --------------------------------------------------------------------------

-- Alvo das FKs compostas: alternativa e bairro têm de ser da mesma cidade do passeio.
ALTER TABLE catalog.places ADD CONSTRAINT places_id_city_key UNIQUE (id, city_id);
ALTER TABLE catalog.places
    ADD COLUMN place_type_id   uuid REFERENCES catalog.place_types (id),
    ADD COLUMN neighborhood_id uuid,
    ADD CONSTRAINT places_bairro_da_cidade FOREIGN KEY (neighborhood_id, city_id)
        REFERENCES catalog.neighborhoods (id, city_id);
CREATE INDEX places_type_idx ON catalog.places (place_type_id);
CREATE INDEX places_neighborhood_idx ON catalog.places (neighborhood_id);

CREATE TABLE catalog.place_categories (
    place_id      uuid     NOT NULL REFERENCES catalog.places (id) ON DELETE CASCADE,
    category_code text     NOT NULL REFERENCES catalog.categories (code),
    position      smallint NOT NULL, -- a primeira é a principal
    PRIMARY KEY (place_id, category_code)
);
CREATE INDEX place_categories_category_idx ON catalog.place_categories (category_code);

CREATE TABLE catalog.place_season_months (
    place_id uuid     NOT NULL REFERENCES catalog.places (id) ON DELETE CASCADE,
    month    smallint NOT NULL CHECK (month BETWEEN 1 AND 12),
    PRIMARY KEY (place_id, month)
);
CREATE INDEX place_season_months_month_idx ON catalog.place_season_months (month);

-- Se o passeio cabe em cada período do dia (Refinar, P-21). reason vem quando não cabe bem.
CREATE TABLE catalog.place_period_fit (
    place_id uuid  NOT NULL REFERENCES catalog.places (id) ON DELETE CASCADE,
    period   text  NOT NULL CHECK (period IN ('full_day', 'morning', 'afternoon', 'night')),
    fit      text  NOT NULL CHECK (fit IN ('fits', 'adjust', 'no')),
    reason   jsonb NOT NULL DEFAULT '{}',
    PRIMARY KEY (place_id, period)
);

-- Antes, slugs em text[]: sem FK e quebrando quando um slug mudava.
CREATE TABLE catalog.place_alternatives (
    city_id        uuid     NOT NULL,
    place_id       uuid     NOT NULL,
    alternative_id uuid     NOT NULL,
    position       smallint NOT NULL,
    PRIMARY KEY (place_id, alternative_id),
    FOREIGN KEY (place_id, city_id) REFERENCES catalog.places (id, city_id) ON DELETE CASCADE,
    FOREIGN KEY (alternative_id, city_id) REFERENCES catalog.places (id, city_id) ON DELETE CASCADE,
    CONSTRAINT place_alternatives_outro_passeio CHECK (place_id <> alternative_id)
);
CREATE INDEX place_alternatives_alternative_idx ON catalog.place_alternatives (alternative_id);

-- A carga escreve os passeios em lotes, e um passeio pode citar como alternativa outro que só
-- chega num lote seguinte. A citação espera aqui e vira place_alternatives quando ele chega.
CREATE TABLE catalog.place_pending_alternatives (
    city_id  uuid     NOT NULL,
    place_id uuid     NOT NULL,
    slug     text     NOT NULL,
    position smallint NOT NULL,
    PRIMARY KEY (place_id, slug),
    FOREIGN KEY (place_id, city_id) REFERENCES catalog.places (id, city_id) ON DELETE CASCADE
);
CREATE INDEX place_pending_alternatives_slug_idx ON catalog.place_pending_alternatives (city_id, slug);

CREATE TABLE catalog.place_tips (
    place_id uuid     NOT NULL REFERENCES catalog.places (id) ON DELETE CASCADE,
    position smallint NOT NULL CHECK (position > 0),
    text     jsonb    NOT NULL,
    PRIMARY KEY (place_id, position)
);

-- Fonte e confiança de cada campo do passeio (P-23).
CREATE TABLE catalog.place_field_sources (
    place_id   uuid NOT NULL REFERENCES catalog.places (id) ON DELETE CASCADE,
    field      text NOT NULL,
    source     text NOT NULL DEFAULT '',
    confidence text NOT NULL DEFAULT '' CHECK (confidence IN ('', 'high', 'medium', 'low')),
    PRIMARY KEY (place_id, field)
);

-- Cópia da nota de reviews (evento reviews.stats_updated.v1). Fora de places para o evento não
-- disputar a trava de versão (updated_at) com quem edita o passeio no painel.
CREATE TABLE catalog.place_ratings (
    place_id     uuid          PRIMARY KEY REFERENCES catalog.places (id) ON DELETE CASCADE,
    rating_avg   numeric(2, 1),
    rating_count integer       NOT NULL DEFAULT 0 CHECK (rating_count >= 0),
    -- Quando reviews calculou a nota: um evento repetido não traz de volta uma nota velha.
    computed_at  timestamptz
);

-- Cópia dos dados ---------------------------------------------------------------------------

-- Categoria fora da lista (não deveria existir) entra com o próprio código como nome.
INSERT INTO catalog.categories (code, name, position)
SELECT DISTINCT c, jsonb_build_object('pt-BR', c), 99
FROM catalog.places, unnest(categories) c
WHERE c NOT IN (SELECT code FROM catalog.categories);

INSERT INTO catalog.place_categories (place_id, category_code, position)
SELECT p.id, c.code, min(c.n)
FROM catalog.places p, unnest(p.categories) WITH ORDINALITY AS c (code, n)
GROUP BY p.id, c.code;

INSERT INTO catalog.place_season_months (place_id, month)
SELECT DISTINCT p.id, m
FROM catalog.places p, unnest(p.season_months) m;

INSERT INTO catalog.place_period_fit (place_id, period, fit, reason)
SELECT p.id, f.key, f.value ->> 'status',
    CASE WHEN jsonb_typeof(f.value -> 'reason') = 'object' THEN f.value -> 'reason' ELSE '{}' END
FROM catalog.places p, jsonb_each(p.period_fit) f;

INSERT INTO catalog.place_alternatives (city_id, place_id, alternative_id, position)
SELECT p.city_id, p.id, alt.id, min(a.n)
FROM catalog.places p, unnest(p.alternatives) WITH ORDINALITY AS a (slug, n)
JOIN catalog.places alt ON alt.slug = a.slug
WHERE alt.city_id = p.city_id AND alt.id <> p.id
GROUP BY p.city_id, p.id, alt.id;

-- Slug que ainda não existe na cidade fica pendente, como a carga faz.
INSERT INTO catalog.place_pending_alternatives (city_id, place_id, slug, position)
SELECT p.city_id, p.id, a.slug, min(a.n)
FROM catalog.places p, unnest(p.alternatives) WITH ORDINALITY AS a (slug, n)
WHERE a.slug <> p.slug
  AND NOT EXISTS (SELECT 1 FROM catalog.places x WHERE x.city_id = p.city_id AND x.slug = a.slug)
GROUP BY p.city_id, p.id, a.slug;

-- {"pt-BR": ["a", "b"], "en-US": ["a", "b"]} vira uma linha por posição, com o texto de cada idioma.
INSERT INTO catalog.place_tips (place_id, position, text)
SELECT p.id, t.n, jsonb_object_agg(l.key, t.tip)
FROM catalog.places p, jsonb_each(p.tips) l, jsonb_array_elements_text(
    CASE WHEN jsonb_typeof(l.value) = 'array' THEN l.value ELSE '[]' END) WITH ORDINALITY AS t (tip, n)
GROUP BY p.id, t.n;

INSERT INTO catalog.place_field_sources (place_id, field, source, confidence)
SELECT p.id, s.key, coalesce(s.value ->> 'source', ''), coalesce(s.value ->> 'confidence', '')
FROM catalog.places p, jsonb_each(p.sources) s
WHERE jsonb_typeof(s.value) = 'object';

INSERT INTO catalog.place_ratings (place_id, rating_avg, rating_count, computed_at)
SELECT id, rating_avg, rating_count, rating_at
FROM catalog.places WHERE rating_count > 0 OR rating_at IS NOT NULL;

INSERT INTO catalog.neighborhoods (city_id, name)
SELECT DISTINCT city_id, neighborhood FROM catalog.places WHERE neighborhood <> '';

UPDATE catalog.places p SET neighborhood_id = n.id
FROM catalog.neighborhoods n
WHERE n.city_id = p.city_id AND n.name = p.neighborhood;

-- Um tipo por nome (português primeiro); vale a tradução mais comum. Nome que não vira slug
-- (ex.: só caracteres não latinos) deixa o passeio sem tipo.
CREATE TEMP TABLE place_kind ON COMMIT DROP AS
SELECT id AS place_id, kind, trim(BOTH '-' FROM regexp_replace(
        translate(lower(coalesce(nullif(kind ->> 'pt-BR', ''), nullif(kind ->> 'en-US', ''), nullif(kind ->> 'es-ES', ''))),
            'áàâãäéèêëíìîïóòôõöúùûüçñ', 'aaaaaeeeeiiiiooooouuuucn'),
        '[^a-z0-9]+', '-', 'g')) AS slug
FROM catalog.places
WHERE jsonb_typeof(kind) = 'object';

DELETE FROM place_kind WHERE slug IS NULL OR slug = '';

INSERT INTO catalog.place_types (slug, name)
SELECT DISTINCT ON (k.slug) k.slug, k.kind
FROM place_kind k
GROUP BY k.slug, k.kind
ORDER BY k.slug, count(*) DESC, k.kind::text;

UPDATE catalog.places p SET place_type_id = t.id
FROM place_kind k JOIN catalog.place_types t ON t.slug = k.slug
WHERE k.place_id = p.id;

-- Fotos: licença vira tabela; a fonte ganha pixabay (P-24).
INSERT INTO catalog.licenses (code, url, credit_required)
SELECT DISTINCT ON (license) license, license_url, credit_required
FROM catalog.place_photos
GROUP BY license, license_url, credit_required
ORDER BY license, count(*) DESC, license_url DESC;

ALTER TABLE catalog.place_photos
    DROP CONSTRAINT place_photos_source_check,
    ADD CONSTRAINT place_photos_source_check CHECK (source IN ('wikimedia', 'unsplash', 'pexels', 'pixabay')),
    ADD CONSTRAINT place_photos_license_fkey FOREIGN KEY (license) REFERENCES catalog.licenses (code),
    DROP COLUMN license_url,
    DROP COLUMN credit_required;

ALTER TABLE catalog.places
    DROP COLUMN kind,
    DROP COLUMN neighborhood,
    DROP COLUMN categories,
    DROP COLUMN tips,
    DROP COLUMN season_months,
    DROP COLUMN period_fit,
    DROP COLUMN alternatives,
    DROP COLUMN sources,
    DROP COLUMN rating_avg,
    DROP COLUMN rating_count,
    DROP COLUMN rating_at;

-- Leitura no formato da API: o passeio com listas e textos montados a partir das tabelas filhas.
-- É só uma visão; quem grava usa as tabelas.
CREATE VIEW catalog.place_rows AS
SELECT p.id, p.city_id, p.slug, p.status, p.name,
    coalesce(t.name, '{}') AS kind,
    coalesce(n.name, '') AS neighborhood,
    coalesce((SELECT array_agg(c.category_code ORDER BY c.position)
        FROM catalog.place_categories c WHERE c.place_id = p.id), '{}') AS categories,
    p.description, p.about,
    coalesce((SELECT jsonb_object_agg(x.lang, x.list) FROM (
            SELECT l.key AS lang, jsonb_agg(l.value ORDER BY tp.position) AS list
            FROM catalog.place_tips tp, jsonb_each(tp.text) l
            WHERE tp.place_id = p.id GROUP BY l.key) x), '{}') AS tips,
    p.geo, p.duration_min, p.duration_max, p.best_time, p.full_day,
    coalesce((SELECT array_agg(s.month ORDER BY s.month)
        FROM catalog.place_season_months s WHERE s.place_id = p.id), '{}') AS season_months,
    coalesce((SELECT jsonb_object_agg(f.period, jsonb_build_object('status', f.fit, 'reason', f.reason))
        FROM catalog.place_period_fit f WHERE f.place_id = p.id), '{}') AS period_fit,
    coalesce((SELECT array_agg(a.slug ORDER BY a.position, a.slug) FROM (
            SELECT alt.slug, pa.position FROM catalog.place_alternatives pa
            JOIN catalog.places alt ON alt.id = pa.alternative_id WHERE pa.place_id = p.id
            UNION ALL
            SELECT pp.slug, pp.position FROM catalog.place_pending_alternatives pp WHERE pp.place_id = p.id) a),
        '{}') AS alternatives,
    p.popularity, p.wikipedia_title, p.wikidata_id,
    coalesce((SELECT jsonb_object_agg(s.field, jsonb_build_object('source', s.source, 'confidence', s.confidence))
        FROM catalog.place_field_sources s WHERE s.place_id = p.id), '{}') AS sources,
    p.translation_sample, p.edited_at, p.reviewed_by, p.reviewed_at,
    r.rating_avg, coalesce(r.rating_count, 0) AS rating_count, r.computed_at AS rating_at,
    p.created_at, p.updated_at
FROM catalog.places p
LEFT JOIN catalog.place_types t ON t.id = p.place_type_id
LEFT JOIN catalog.neighborhoods n ON n.id = p.neighborhood_id
LEFT JOIN catalog.place_ratings r ON r.place_id = p.id;

-- +goose Down
ALTER TABLE catalog.places
    ADD COLUMN kind          jsonb         NOT NULL DEFAULT '{}',
    ADD COLUMN neighborhood  text          NOT NULL DEFAULT '',
    ADD COLUMN categories    text[]        NOT NULL DEFAULT '{}',
    ADD COLUMN tips          jsonb         NOT NULL DEFAULT '{}',
    ADD COLUMN season_months smallint[]    NOT NULL DEFAULT '{}',
    ADD COLUMN period_fit    jsonb         NOT NULL DEFAULT '{}',
    ADD COLUMN alternatives  text[]        NOT NULL DEFAULT '{}',
    ADD COLUMN sources       jsonb         NOT NULL DEFAULT '{}',
    ADD COLUMN rating_avg    numeric(2, 1),
    ADD COLUMN rating_count  integer       NOT NULL DEFAULT 0,
    ADD COLUMN rating_at     timestamptz;

UPDATE catalog.places p SET kind = v.kind, neighborhood = v.neighborhood, categories = v.categories,
    tips = v.tips, season_months = v.season_months, period_fit = v.period_fit, alternatives = v.alternatives,
    sources = v.sources, rating_avg = v.rating_avg, rating_count = v.rating_count, rating_at = v.rating_at
FROM catalog.place_rows v WHERE v.id = p.id;
DROP VIEW catalog.place_rows;

-- Sem default, como antes.
ALTER TABLE catalog.places
    ALTER COLUMN season_months DROP DEFAULT,
    ALTER COLUMN period_fit DROP DEFAULT;
CREATE INDEX places_categories_idx ON catalog.places USING gin (categories);

ALTER TABLE catalog.place_photos
    ADD COLUMN license_url     text    NOT NULL DEFAULT '',
    ADD COLUMN credit_required boolean NOT NULL DEFAULT false,
    DROP CONSTRAINT place_photos_license_fkey;
UPDATE catalog.place_photos f SET license_url = l.url, credit_required = l.credit_required
FROM catalog.licenses l WHERE l.code = f.license;
-- Volta ao CHECK antigo: foto do pixabay não cabe nele e sai.
DELETE FROM catalog.place_photos WHERE source = 'pixabay';
ALTER TABLE catalog.place_photos
    ALTER COLUMN credit_required DROP DEFAULT,
    DROP CONSTRAINT place_photos_source_check,
    ADD CONSTRAINT place_photos_source_check CHECK (source IN ('wikimedia', 'unsplash', 'pexels'));

DROP TABLE catalog.place_ratings;
DROP TABLE catalog.place_field_sources;
DROP TABLE catalog.place_tips;
DROP TABLE catalog.place_pending_alternatives;
DROP TABLE catalog.place_alternatives;
DROP TABLE catalog.place_period_fit;
DROP TABLE catalog.place_season_months;
DROP TABLE catalog.place_categories;
ALTER TABLE catalog.places
    DROP CONSTRAINT places_bairro_da_cidade,
    DROP COLUMN neighborhood_id,
    DROP COLUMN place_type_id,
    DROP CONSTRAINT places_id_city_key;
DROP TABLE catalog.neighborhoods;
DROP TABLE catalog.licenses;
DROP TABLE catalog.place_types;
DROP TABLE catalog.categories;
