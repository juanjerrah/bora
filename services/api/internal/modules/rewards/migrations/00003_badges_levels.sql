-- +goose Up
-- DER de 2026-12-19: conquistas e níveis saem do código para tabelas, com nomes traduzidos
-- (P-26, nomes ainda pendentes). Os pontos continuam calculados das avaliações (P-11).

CREATE TABLE rewards.badges (
    code        text     PRIMARY KEY CHECK (code ~ '^[a-z_]+$'),
    name        jsonb    NOT NULL DEFAULT '{}',
    description jsonb    NOT NULL DEFAULT '{}',
    target      smallint NOT NULL CHECK (target > 0), -- quanto precisa para ganhar
    position    smallint NOT NULL DEFAULT 0 -- ordem na tela
);
INSERT INTO rewards.badges (code, name, target, position) VALUES
    ('first_match', '{"pt-BR": "Primeiro match", "en-US": "First match", "es-ES": "Primer match"}', 1, 1),
    ('ready_itinerary', '{"pt-BR": "Roteiro pronto", "en-US": "Itinerary ready", "es-ES": "Itinerario listo"}', 1, 2),
    ('sunset_hunter', '{"pt-BR": "Caçador de pôr do sol", "en-US": "Sunset hunter", "es-ES": "Cazador de atardeceres"}', 1, 3),
    ('backpacker', '{"pt-BR": "Mochileiro", "en-US": "Backpacker", "es-ES": "Mochilero"}', 3, 4);

-- Conquista ganha que saiu do código continua valendo: entra com meta 1.
INSERT INTO rewards.badges (code, target, position)
SELECT DISTINCT badge, 1, 99 FROM rewards.user_badges
WHERE badge NOT IN (SELECT code FROM rewards.badges);

ALTER TABLE rewards.user_badges
    ADD CONSTRAINT user_badges_badge_fkey FOREIGN KEY (badge) REFERENCES rewards.badges (code);

-- 6 níveis (P-26): o nível 4 começa em 30 pontos.
CREATE TABLE rewards.levels (
    level      smallint PRIMARY KEY CHECK (level > 0),
    min_points integer  NOT NULL UNIQUE CHECK (min_points >= 0),
    name       jsonb    NOT NULL DEFAULT '{}'
);
INSERT INTO rewards.levels (level, min_points) VALUES (1, 0), (2, 5), (3, 15), (4, 30), (5, 60), (6, 100);

-- +goose Down
DROP TABLE rewards.levels;
ALTER TABLE rewards.user_badges DROP CONSTRAINT user_badges_badge_fkey;
DROP TABLE rewards.badges;
