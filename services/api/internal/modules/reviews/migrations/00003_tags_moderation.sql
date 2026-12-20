-- +goose Up
-- DER de 2026-12-19: tags e motivos viram tabelas de domínio, e a decisão da moderação deixa de
-- apagar as denúncias (P-13): elas ficam ligadas à decisão que as resolveu.

-- As tags mudam com a nota (RF-51): positive para 4 e 5, negative para 1 a 3.
CREATE TABLE reviews.review_tags (
    code     text     PRIMARY KEY CHECK (code ~ '^[a-z_]+$'),
    polarity text     NOT NULL CHECK (polarity IN ('positive', 'negative')),
    label    jsonb    NOT NULL DEFAULT '{}',
    position smallint NOT NULL DEFAULT 0
);
INSERT INTO reviews.review_tags (code, polarity, label, position) VALUES
    ('great_view', 'positive', '{"pt-BR": "Vista incrível", "en-US": "Great view", "es-ES": "Vista increíble"}', 1),
    ('worth_it', 'positive', '{"pt-BR": "Vale a pena", "en-US": "Worth it", "es-ES": "Merece la pena"}', 2),
    ('good_photos', 'positive', '{"pt-BR": "Boas fotos", "en-US": "Good photos", "es-ES": "Buenas fotos"}', 3),
    ('easy_access', 'positive', '{"pt-BR": "Fácil de chegar", "en-US": "Easy to get to", "es-ES": "Fácil acceso"}', 4),
    ('short_lines', 'positive', '{"pt-BR": "Fila curta", "en-US": "Short lines", "es-ES": "Filas cortas"}', 5),
    ('kid_friendly', 'positive', '{"pt-BR": "Bom para crianças", "en-US": "Kid-friendly", "es-ES": "Apto para niños"}', 6),
    ('long_lines', 'negative', '{"pt-BR": "Fila longa", "en-US": "Long lines", "es-ES": "Filas largas"}', 1),
    ('crowded', 'negative', '{"pt-BR": "Lotado", "en-US": "Crowded", "es-ES": "Abarrotado"}', 2),
    ('overpriced', 'negative', '{"pt-BR": "Caro demais", "en-US": "Overpriced", "es-ES": "Demasiado caro"}', 3),
    ('hard_access', 'negative', '{"pt-BR": "Difícil de chegar", "en-US": "Hard to get to", "es-ES": "Difícil acceso"}', 4),
    ('little_info', 'negative', '{"pt-BR": "Pouca informação", "en-US": "Little information", "es-ES": "Poca información"}', 5),
    ('poorly_kept', 'negative', '{"pt-BR": "Mal conservado", "en-US": "Poorly kept", "es-ES": "Mal conservado"}', 6);

CREATE TABLE reviews.review_tag_links (
    review_id uuid     NOT NULL REFERENCES reviews.reviews (id) ON DELETE CASCADE,
    tag_code  text     NOT NULL REFERENCES reviews.review_tags (code),
    position  smallint NOT NULL, -- ordem em que a pessoa marcou
    PRIMARY KEY (review_id, tag_code)
);
CREATE INDEX review_tag_links_tag_idx ON reviews.review_tag_links (tag_code);

INSERT INTO reviews.review_tag_links (review_id, tag_code, position)
SELECT r.id, t.code, min(t.n)
FROM reviews.reviews r, unnest(r.tags) WITH ORDINALITY AS t (code, n)
GROUP BY r.id, t.code;

ALTER TABLE reviews.reviews DROP COLUMN tags;

ALTER TABLE reviews.review_votes ADD COLUMN created_at timestamptz NOT NULL DEFAULT now();

CREATE TABLE reviews.report_reasons (
    code     text     PRIMARY KEY CHECK (code ~ '^[a-z_]+$'),
    label    jsonb    NOT NULL DEFAULT '{}',
    position smallint NOT NULL DEFAULT 0
);
INSERT INTO reviews.report_reasons (code, label, position) VALUES
    ('offensive', '{"pt-BR": "Ofensiva", "en-US": "Offensive", "es-ES": "Ofensiva"}', 1),
    ('spam', '{"pt-BR": "Spam ou propaganda", "en-US": "Spam or advertising", "es-ES": "Spam o publicidad"}', 2),
    ('privacy', '{"pt-BR": "Expõe alguém", "en-US": "Exposes someone", "es-ES": "Expone a alguien"}', 3),
    ('other', '{"pt-BR": "Outro motivo", "en-US": "Other reason", "es-ES": "Otro motivo"}', 4);

-- Cada decisão do painel sobre uma avaliação. outcome é a situação em que ela ficou.
CREATE TABLE reviews.moderation_decisions (
    id         uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    review_id  uuid        NOT NULL REFERENCES reviews.reviews (id) ON DELETE CASCADE,
    decided_by uuid, -- quem decidiu (id de identity, sem chave estrangeira, P-31)
    outcome    text        NOT NULL CHECK (outcome IN ('published', 'rejected')),
    note       text        NOT NULL DEFAULT '',
    decided_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX moderation_decisions_review_idx ON reviews.moderation_decisions (review_id, decided_at DESC);

ALTER TABLE reviews.review_reports
    DROP CONSTRAINT review_reports_reason_check,
    ADD CONSTRAINT review_reports_reason_fkey FOREIGN KEY (reason) REFERENCES reviews.report_reasons (code),
    ADD COLUMN decision_id uuid REFERENCES reviews.moderation_decisions (id) ON DELETE SET NULL;
-- Denúncias em aberto são as sem decisão.
CREATE INDEX review_reports_open_idx ON reviews.review_reports (review_id) WHERE decision_id IS NULL;

-- +goose Down
-- Volta ao formato em que a decisão apaga a denúncia.
DELETE FROM reviews.review_reports WHERE decision_id IS NOT NULL;
ALTER TABLE reviews.review_reports
    DROP COLUMN decision_id,
    DROP CONSTRAINT review_reports_reason_fkey,
    ADD CONSTRAINT review_reports_reason_check CHECK (reason IN ('offensive', 'spam', 'privacy', 'other'));
DROP TABLE reviews.moderation_decisions;
DROP TABLE reviews.report_reasons;

ALTER TABLE reviews.review_votes DROP COLUMN created_at;

ALTER TABLE reviews.reviews ADD COLUMN tags text[] NOT NULL DEFAULT '{}';
UPDATE reviews.reviews r SET tags = x.tags
FROM (SELECT review_id, array_agg(tag_code ORDER BY position) AS tags
      FROM reviews.review_tag_links GROUP BY review_id) x
WHERE x.review_id = r.id;

DROP TABLE reviews.review_tag_links;
DROP TABLE reviews.review_tags;
