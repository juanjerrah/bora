-- +goose Up
-- DER de 2026-12-19: a viagem descrita no Refinar (RF-47) vira entidade 1:1 opcional. Antes eram
-- duas colunas que ficavam vazias juntas. É aqui que entram os dados do Otimizar, se aprovado.
-- O id de destino é sempre de cidade (catalog.cities): mesmo valor, nome novo.

ALTER TABLE itinerary.itineraries RENAME COLUMN destination_id TO city_id;
ALTER TABLE itinerary.itineraries
    RENAME CONSTRAINT itineraries_user_id_destination_id_key TO itineraries_user_id_city_id_key;

CREATE TABLE itinerary.trip_preferences (
    itinerary_id uuid        PRIMARY KEY REFERENCES itinerary.itineraries (id) ON DELETE CASCADE,
    month        smallint    NOT NULL CHECK (month BETWEEN 1 AND 12),
    free_time    text        NOT NULL CHECK (free_time IN ('full_day', 'morning', 'afternoon', 'night')),
    updated_at   timestamptz NOT NULL DEFAULT now()
);

INSERT INTO itinerary.trip_preferences (itinerary_id, month, free_time, updated_at)
SELECT id, month, free_time, updated_at
FROM itinerary.itineraries WHERE month IS NOT NULL;

ALTER TABLE itinerary.itineraries
    DROP CONSTRAINT itineraries_viagem_completa,
    DROP COLUMN month,
    DROP COLUMN free_time;

-- +goose Down
ALTER TABLE itinerary.itineraries
    ADD COLUMN month     smallint CHECK (month BETWEEN 1 AND 12),
    ADD COLUMN free_time text     CHECK (free_time IN ('full_day', 'morning', 'afternoon', 'night')),
    ADD CONSTRAINT itineraries_viagem_completa CHECK ((month IS NULL) = (free_time IS NULL));

UPDATE itinerary.itineraries i SET month = t.month, free_time = t.free_time
FROM itinerary.trip_preferences t WHERE t.itinerary_id = i.id;

DROP TABLE itinerary.trip_preferences;

ALTER TABLE itinerary.itineraries
    RENAME CONSTRAINT itineraries_user_id_city_id_key TO itineraries_user_id_destination_id_key;
ALTER TABLE itinerary.itineraries RENAME COLUMN city_id TO destination_id;
