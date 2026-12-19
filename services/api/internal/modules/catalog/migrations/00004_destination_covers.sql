-- +goose Up
-- Capa da cidade: a URL de uma foto de passeio dela. Vazia, ou se a foto não existe, a capa é a
-- primeira foto do passeio mais popular. A URL sobrevive a uma nova carga; o id da foto, não.
ALTER TABLE catalog.destinations ADD COLUMN cover_photo_url text NOT NULL DEFAULT '';

-- Só as cidades em que a capa automática não representava bem a cidade.
UPDATE catalog.destinations d SET cover_photo_url = v.url
FROM (VALUES
    ('paris', 'https://thumb.wikimedia.org/wikipedia/commons/thumb/8/8e/Arc_de_Triomphe_de_l%27%C3%89toile_at_night_vertical_fix.jpg/1280px-Arc_de_Triomphe_de_l%27%C3%89toile_at_night_vertical_fix.jpg'), -- arco-do-triunfo
    ('londres', 'https://thumb.wikimedia.org/wikipedia/commons/thumb/7/75/London%2C_Elizabeth_Tower_--_2016_--_4804.jpg/1280px-London%2C_Elizabeth_Tower_--_2016_--_4804.jpg'), -- abadia-de-westminster
    ('salvador', 'https://thumb.wikimedia.org/wikipedia/commons/thumb/9/9c/Elevador_Lacerda_Salvador_Bahia_Outubro_Rosa_2021-1851.jpg/1280px-Elevador_Lacerda_Salvador_Bahia_Outubro_Rosa_2021-1851.jpg'), -- elevador-lacerda
    ('sao-paulo', 'https://thumb.wikimedia.org/wikipedia/commons/thumb/7/75/Vista_a%C3%A9rea_de_la_Avenida_Paulista_de_S%C3%A3o_Paulo_05.jpg/1280px-Vista_a%C3%A9rea_de_la_Avenida_Paulista_de_S%C3%A3o_Paulo_05.jpg'), -- museu-de-arte-de-sao-paulo
    ('amsterda', 'https://thumb.wikimedia.org/wikipedia/commons/thumb/7/70/Amsterdam_Prinsengracht_Wallpaper.jpg/1280px-Amsterdam_Prinsengracht_Wallpaper.jpg'), -- canais-de-amsterda
    ('orlando', 'https://thumb.wikimedia.org/wikipedia/commons/thumb/9/9a/Cinderella_Castle_January_2021_Portrait.jpg/1280px-Cinderella_Castle_January_2021_Portrait.jpg'), -- magic-kingdom
    ('hong-kong', 'https://thumb.wikimedia.org/wikipedia/commons/thumb/3/3a/Hongkong_von_oben_%28Sommer_2025%29.jpg/1280px-Hongkong_von_oben_%28Sommer_2025%29.jpg'), -- pico-victoria
    ('florianopolis', 'https://thumb.wikimedia.org/wikipedia/commons/thumb/1/1d/Vista_da_praia_da_Ilha_do_Campeche.jpg/1280px-Vista_da_praia_da_Ilha_do_Campeche.jpg'), -- ilha-do-campeche
    ('marraquexe', 'https://thumb.wikimedia.org/wikipedia/commons/thumb/5/57/Le_jardin_des_majorelle_16.JPG/1280px-Le_jardin_des_majorelle_16.JPG'), -- jardim-majorelle
    ('miami', 'https://thumb.wikimedia.org/wikipedia/commons/thumb/7/77/Lifeguard_stand%2C_Miami_Beach.jpg/1280px-Lifeguard_stand%2C_Miami_Beach.jpg'), -- south-beach
    ('cidade-do-mexico', 'https://thumb.wikimedia.org/wikipedia/commons/thumb/6/6e/Panor%C3%A1micas_CDMX_IMG_4013_%2825660958945%29.jpg/1280px-Panor%C3%A1micas_CDMX_IMG_4013_%2825660958945%29.jpg'), -- zocalo
    ('atenas', 'https://thumb.wikimedia.org/wikipedia/commons/thumb/2/2c/1029_Acropolis_of_Athens_in_Greece_at_night_Photo_by_Giles_Laurent.jpg/1280px-1029_Acropolis_of_Athens_in_Greece_at_night_Photo_by_Giles_Laurent.jpg') -- acropole-de-atenas
) AS v (slug, url)
WHERE d.slug = v.slug AND d.kind = 'city';

-- A view fixa as colunas na criação: recriar para ela enxergar a nova.
DROP VIEW catalog.live_cities;
CREATE VIEW catalog.live_cities AS
SELECT d.*, (SELECT count(*) FROM catalog.places p WHERE p.destination_id = d.id AND p.status = 'approved') AS places_count
FROM catalog.destinations d
WHERE d.kind = 'city' AND d.status = 'approved'
  AND EXISTS (SELECT 1 FROM catalog.places p WHERE p.destination_id = d.id AND p.status = 'approved');

-- +goose Down
DROP VIEW catalog.live_cities;
ALTER TABLE catalog.destinations DROP COLUMN cover_photo_url;
CREATE VIEW catalog.live_cities AS
SELECT d.*, (SELECT count(*) FROM catalog.places p WHERE p.destination_id = d.id AND p.status = 'approved') AS places_count
FROM catalog.destinations d
WHERE d.kind = 'city' AND d.status = 'approved'
  AND EXISTS (SELECT 1 FROM catalog.places p WHERE p.destination_id = d.id AND p.status = 'approved');
