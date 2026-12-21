-- +goose Up
-- Quantas vezes uma cidade foi aberta pela busca, por dia: "Destinos em alta" soma os últimos 7.
-- Só a contagem, sem quem abriu.
CREATE TABLE catalog.city_search_hits (
    city_id uuid     NOT NULL REFERENCES catalog.cities (id) ON DELETE CASCADE,
    day     date     NOT NULL DEFAULT current_date,
    hits    integer  NOT NULL DEFAULT 1 CHECK (hits > 0),
    PRIMARY KEY (city_id, day)
);
CREATE INDEX city_search_hits_day_idx ON catalog.city_search_hits (day);

-- +goose Down
DROP TABLE catalog.city_search_hits;
