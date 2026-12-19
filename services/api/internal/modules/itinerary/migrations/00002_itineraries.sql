-- +goose Up
-- Um roteiro por pessoa e destino (P-05). user_id, destination_id e place_id são ids de outros
-- módulos, sem chave estrangeira (P-31).
CREATE TABLE itinerary.itineraries (
    id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        uuid        NOT NULL,
    destination_id uuid        NOT NULL,
    days           smallint    NOT NULL DEFAULT 1 CHECK (days BETWEEN 1 AND 14),
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, destination_id)
);

CREATE TABLE itinerary.itinerary_items (
    itinerary_id uuid     NOT NULL REFERENCES itinerary.itineraries (id) ON DELETE CASCADE,
    place_id     uuid     NOT NULL,
    -- Vazio = "Ainda sem dia" (RF-31).
    day          smallint CHECK (day BETWEEN 1 AND 14),
    period       text     CHECK (period IN ('morning', 'afternoon', 'sunset', 'night')),
    position     integer  NOT NULL, -- ordem no roteiro inteiro
    PRIMARY KEY (itinerary_id, place_id),
    CONSTRAINT itinerary_items_dia_com_periodo CHECK ((day IS NULL) = (period IS NULL))
);

-- +goose Down
DROP TABLE itinerary.itinerary_items;
DROP TABLE itinerary.itineraries;
