-- +goose Up
-- DER de 2026-12-19: o id guardado é sempre de cidade (catalog.cities). Mesmo valor, nome novo.
-- Continua sendo cópia deliberada: o baralho filtra por cidade sem consultar outro módulo.
ALTER TABLE discover.swipes RENAME COLUMN destination_id TO city_id;
ALTER INDEX discover.swipes_destination_idx RENAME TO swipes_city_idx;

-- +goose Down
ALTER INDEX discover.swipes_city_idx RENAME TO swipes_destination_idx;
ALTER TABLE discover.swipes RENAME COLUMN city_id TO destination_id;
