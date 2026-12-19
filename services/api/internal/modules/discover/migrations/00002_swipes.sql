-- +goose Up
-- A última decisão de cada pessoa sobre cada passeio (P-08). user_id, place_id e destination_id
-- são ids de outros módulos, sem chave estrangeira (P-31).
CREATE TABLE discover.swipes (
    user_id        uuid        NOT NULL,
    place_id       uuid        NOT NULL,
    destination_id uuid        NOT NULL,
    decision       text        NOT NULL CHECK (decision IN ('add', 'skip')),
    decided_at     timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, place_id)
);
CREATE INDEX swipes_destination_idx ON discover.swipes (user_id, destination_id);

-- +goose Down
DROP TABLE discover.swipes;
