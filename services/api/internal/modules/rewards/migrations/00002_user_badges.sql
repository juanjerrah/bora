-- +goose Up
-- Conquista ganha não se perde, mesmo que a pessoa depois apague a avaliação ou o roteiro. Os pontos
-- não são guardados: saem das avaliações no ar (P-11). user_id é id de outro módulo (P-31).
CREATE TABLE rewards.user_badges (
    user_id   uuid        NOT NULL,
    badge     text        NOT NULL,
    earned_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, badge)
);

-- +goose Down
DROP TABLE rewards.user_badges;
