-- +goose Up
-- DER de 2026-12-19: interesses saem do text[] e o aceite dos Termos passa a dizer qual versão
-- foi aceita. category_code guarda códigos do catálogo, sem chave estrangeira (P-31).

CREATE TABLE identity.user_interests (
    user_id       uuid     NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    category_code text     NOT NULL CHECK (category_code ~ '^[a-z_]+$'),
    position      smallint NOT NULL, -- ordem em que a pessoa escolheu
    PRIMARY KEY (user_id, category_code)
);

INSERT INTO identity.user_interests (user_id, category_code, position)
SELECT u.id, i.code, min(i.n)
FROM identity.users u, unnest(u.interests) WITH ORDINALITY AS i (code, n)
GROUP BY u.id, i.code;

-- Versões dos Termos de Uso e da Política de Privacidade (RF-06).
CREATE TABLE identity.legal_documents (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    kind         text        NOT NULL CHECK (kind IN ('terms', 'privacy')),
    version      text        NOT NULL,
    published_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (kind, version)
);
INSERT INTO identity.legal_documents (kind, version, published_at) VALUES
    ('terms', '1', '2026-12-18T00:00:00-03:00'),
    ('privacy', '1', '2026-12-18T00:00:00-03:00');

CREATE TABLE identity.user_consents (
    user_id     uuid        NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    document_id uuid        NOT NULL REFERENCES identity.legal_documents (id),
    accepted_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, document_id)
);
CREATE INDEX user_consents_document_idx ON identity.user_consents (document_id);

-- Quem aceitou até hoje aceitou a versão 1 dos dois documentos, na mesma tela.
INSERT INTO identity.user_consents (user_id, document_id, accepted_at)
SELECT u.id, d.id, u.terms_accepted_at
FROM identity.users u CROSS JOIN identity.legal_documents d
WHERE u.terms_accepted_at IS NOT NULL;

ALTER TABLE identity.users
    DROP COLUMN interests,
    DROP COLUMN terms_accepted_at;

-- +goose Down
ALTER TABLE identity.users
    ADD COLUMN interests         text[]      NOT NULL DEFAULT '{}',
    ADD COLUMN terms_accepted_at timestamptz;

UPDATE identity.users u SET
    interests = coalesce((SELECT array_agg(i.category_code ORDER BY i.position)
        FROM identity.user_interests i WHERE i.user_id = u.id), '{}'),
    terms_accepted_at = (SELECT min(c.accepted_at) FROM identity.user_consents c
        JOIN identity.legal_documents d ON d.id = c.document_id
        WHERE c.user_id = u.id AND d.kind = 'terms');

DROP TABLE identity.user_consents;
DROP TABLE identity.legal_documents;
DROP TABLE identity.user_interests;
