-- +goose Up
-- A viagem como a pessoa a descreveu no Refinar (RF-47). Vazio = ainda não refinou. Os dias já
-- estão em days.
ALTER TABLE itinerary.itineraries
    ADD COLUMN month     smallint CHECK (month BETWEEN 1 AND 12),
    ADD COLUMN free_time text     CHECK (free_time IN ('full_day', 'morning', 'afternoon', 'night')),
    ADD CONSTRAINT itineraries_viagem_completa CHECK ((month IS NULL) = (free_time IS NULL));

-- +goose Down
ALTER TABLE itinerary.itineraries
    DROP COLUMN month,
    DROP COLUMN free_time;
