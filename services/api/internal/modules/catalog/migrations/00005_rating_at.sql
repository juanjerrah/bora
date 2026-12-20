-- +goose Up
-- Quando reviews calculou a nota copiada aqui: um evento repetido não traz de volta uma nota velha.
ALTER TABLE catalog.places ADD COLUMN rating_at timestamptz;

-- +goose Down
ALTER TABLE catalog.places DROP COLUMN rating_at;
