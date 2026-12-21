-- +goose Up
-- Cidades turísticas do Nordeste. Entram como rascunho: textos, clima, passeios e fotos vêm da
-- carga (ingest_jobs), e a pessoa aprova depois.
INSERT INTO catalog.cities (slug, country_code, region_id, iata_code, name, geo, popularity, wikipedia_title, wikidata_id, search_text)
SELECT v.slug, 'BR', r.id, v.iata, v.name::jsonb, ST_SetSRID(ST_MakePoint(v.lng, v.lat), 4326)::geography,
    v.popularity, v.title, v.qid, v.search
FROM (VALUES
    ('porto-seguro', 'br-ba', 'BPS', '{"pt-BR": "Porto Seguro", "en-US": "Porto Seguro", "es-ES": "Porto Seguro"}', -16.45000, -39.06500, 65, '', 'Q499922', 'porto seguro'),
    ('trancoso', 'br-ba', '', '{"pt-BR": "Trancoso", "en-US": "Trancoso", "es-ES": "Trancoso"}', -16.59253, -39.10281, 66, '', 'Q938536', 'trancoso'),
    ('caraiva', 'br-ba', '', '{"pt-BR": "Caraíva", "en-US": "Caraíva", "es-ES": "Caraíva"}', -16.80803, -39.14919, 60, '', 'Q2494176', 'caraiva'),
    ('morro-de-sao-paulo', 'br-ba', '', '{"pt-BR": "Morro de São Paulo", "en-US": "Morro de São Paulo", "es-ES": "Morro de São Paulo"}', -13.38170, -38.91420, 67, '', 'Q1948586', 'morro de sao paulo'),
    ('boipeba', 'br-ba', '', '{"pt-BR": "Boipeba", "en-US": "Boipeba", "es-ES": "Boipeba"}', -13.59170, -38.93330, 58, '', 'Q9009740', 'boipeba'),
    ('itacare', 'br-ba', '', '{"pt-BR": "Itacaré", "en-US": "Itacaré", "es-ES": "Itacaré"}', -14.27780, -38.99694, 65, '', 'Q985513', 'itacare'),
    ('ilheus', 'br-ba', 'IOS', '{"pt-BR": "Ilhéus", "en-US": "Ilhéus", "es-ES": "Ilhéus"}', -14.78890, -39.04889, 59, '', 'Q373705', 'ilheus'),
    ('barra-grande', 'br-ba', '', '{"pt-BR": "Barra Grande", "en-US": "Barra Grande", "es-ES": "Barra Grande"}', -13.89390, -38.94970, 61, '', '', 'barra grande'),
    ('lencois', 'br-ba', 'LEC', '{"pt-BR": "Lençóis", "en-US": "Lençóis", "es-ES": "Lençóis"}', -12.56278, -41.39000, 68, '', 'Q1762223', 'lencois'),
    ('praia-do-forte', 'br-ba', '', '{"pt-BR": "Praia do Forte", "en-US": "Praia do Forte", "es-ES": "Praia do Forte"}', -12.57860, -38.00220, 63, '', 'Q1015958', 'praia do forte'),
    ('cachoeira', 'br-ba', '', '{"pt-BR": "Cachoeira", "en-US": "Cachoeira", "es-ES": "Cachoeira"}', -12.61778, -38.95583, 49, '', 'Q985576', 'cachoeira'),
    ('aracaju', 'br-se', 'AJU', '{"pt-BR": "Aracaju", "en-US": "Aracaju", "es-ES": "Aracaju"}', -10.91000, -37.07000, 56, 'Aracaju', 'Q170578', 'aracaju'),
    ('sao-cristovao', 'br-se', '', '{"pt-BR": "São Cristóvão", "en-US": "São Cristóvão", "es-ES": "São Cristóvão"}', -11.01500, -37.20583, 42, '', 'Q839003', 'sao cristovao'),
    ('caninde-de-sao-francisco', 'br-se', '', '{"pt-BR": "Canindé de São Francisco", "en-US": "Canindé de São Francisco", "es-ES": "Canindé de São Francisco"}', -9.64194, -37.78778, 53, 'Canindé de São Francisco', 'Q1807399', 'caninde de sao francisco'),
    ('maceio', 'br-al', 'MCZ', '{"pt-BR": "Maceió", "en-US": "Maceió", "es-ES": "Maceió"}', -9.66583, -35.73500, 70, 'Maceió', 'Q168888', 'maceio'),
    ('maragogi', 'br-al', '', '{"pt-BR": "Maragogi", "en-US": "Maragogi", "es-ES": "Maragogi"}', -9.01222, -35.22250, 67, 'Maragogi', 'Q971736', 'maragogi'),
    ('sao-miguel-dos-milagres', 'br-al', '', '{"pt-BR": "São Miguel dos Milagres", "en-US": "São Miguel dos Milagres", "es-ES": "São Miguel dos Milagres"}', -9.26583, -35.37278, 64, 'São Miguel dos Milagres', 'Q740975', 'sao miguel dos milagres'),
    ('marechal-deodoro', 'br-al', '', '{"pt-BR": "Marechal Deodoro", "en-US": "Marechal Deodoro", "es-ES": "Marechal Deodoro"}', -9.71000, -35.89500, 54, 'Marechal Deodoro, Alagoas', 'Q985275', 'marechal deodoro'),
    ('piranhas', 'br-al', '', '{"pt-BR": "Piranhas", "en-US": "Piranhas", "es-ES": "Piranhas"}', -9.62389, -37.75694, 56, 'Piranhas, Alagoas', 'Q1998967', 'piranhas'),
    ('penedo', 'br-al', '', '{"pt-BR": "Penedo", "en-US": "Penedo", "es-ES": "Penedo"}', -10.29000, -36.58583, 48, '', 'Q1772658', 'penedo'),
    ('olinda', 'br-pe', '', '{"pt-BR": "Olinda", "en-US": "Olinda", "es-ES": "Olinda"}', -8.00000, -34.88333, 65, 'Olinda', 'Q28301', 'olinda'),
    ('porto-de-galinhas', 'br-pe', '', '{"pt-BR": "Porto de Galinhas", "en-US": "Porto de Galinhas", "es-ES": "Porto de Galinhas"}', -8.50111, -35.00000, 72, 'Porto de Galinhas', 'Q2334856', 'porto de galinhas'),
    ('fernando-de-noronha', 'br-pe', 'FEN', '{"pt-BR": "Fernando de Noronha", "en-US": "Fernando de Noronha", "es-ES": "Fernando de Noronha"}', -3.85500, -32.42500, 76, 'Fernando de Noronha', 'Q175057', 'fernando de noronha'),
    ('tamandare', 'br-pe', '', '{"pt-BR": "Tamandaré", "en-US": "Tamandaré", "es-ES": "Tamandaré"}', -8.76000, -35.10500, 60, 'Tamandaré', 'Q2011531', 'tamandare'),
    ('caruaru', 'br-pe', 'CAU', '{"pt-BR": "Caruaru", "en-US": "Caruaru", "es-ES": "Caruaru"}', -8.28278, -35.97583, 51, 'Caruaru', 'Q622830', 'caruaru'),
    ('gravata', 'br-pe', '', '{"pt-BR": "Gravatá", "en-US": "Gravatá", "es-ES": "Gravatá"}', -8.20083, -35.56500, 48, '', 'Q535373', 'gravata'),
    ('garanhuns', 'br-pe', '', '{"pt-BR": "Garanhuns", "en-US": "Garanhuns", "es-ES": "Garanhuns"}', -8.89028, -36.49278, 48, 'Garanhuns', 'Q771575', 'garanhuns'),
    ('petrolina', 'br-pe', 'PNZ', '{"pt-BR": "Petrolina", "en-US": "Petrolina", "es-ES": "Petrolina"}', -9.38250, -40.50222, 51, 'Petrolina', 'Q842143', 'petrolina'),
    ('cabo-de-santo-agostinho', 'br-pe', '', '{"pt-BR": "Cabo de Santo Agostinho", "en-US": "Cabo de Santo Agostinho", "es-ES": "Cabo de Santo Agostinho"}', -8.28972, -35.03000, 50, 'Cabo de Santo Agostinho', 'Q1637538', 'cabo de santo agostinho'),
    ('joao-pessoa', 'br-pb', 'JPA', '{"pt-BR": "João Pessoa", "en-US": "João Pessoa", "es-ES": "João Pessoa"}', -7.12000, -34.88000, 66, 'João Pessoa, Paraíba', 'Q167436', 'joao pessoa'),
    ('conde', 'br-pb', '', '{"pt-BR": "Conde", "en-US": "Conde", "es-ES": "Conde"}', -7.26000, -34.90778, 58, 'Conde, Paraíba', 'Q1999780', 'conde'),
    ('campina-grande', 'br-pb', 'CPV', '{"pt-BR": "Campina Grande", "en-US": "Campina Grande", "es-ES": "Campina Grande"}', -7.23056, -35.88111, 53, 'Campina Grande', 'Q193016', 'campina grande'),
    ('cabaceiras', 'br-pb', '', '{"pt-BR": "Cabaceiras", "en-US": "Cabaceiras", "es-ES": "Cabaceiras"}', -7.48889, -36.28690, 47, 'Cabaceiras', 'Q606068', 'cabaceiras'),
    ('natal', 'br-rn', 'NAT', '{"pt-BR": "Natal", "en-US": "Natal", "es-ES": "Natal"}', -5.78333, -35.20000, 71, 'Natal, Rio Grande do Norte', 'Q131620', 'natal'),
    ('pipa', 'br-rn', '', '{"pt-BR": "Praia da Pipa", "en-US": "Pipa", "es-ES": "Pipa"}', -6.22758, -35.04765, 71, 'Pipa Beach', 'Q3178225', 'praia da pipa pipa'),
    ('sao-miguel-do-gostoso', 'br-rn', '', '{"pt-BR": "São Miguel do Gostoso", "en-US": "São Miguel do Gostoso", "es-ES": "São Miguel do Gostoso"}', -5.11667, -35.63333, 60, 'São Miguel do Gostoso', 'Q988901', 'sao miguel do gostoso'),
    ('galinhos', 'br-rn', '', '{"pt-BR": "Galinhos", "en-US": "Galinhos", "es-ES": "Galinhos"}', -5.11389, -36.28000, 49, 'Galinhos', 'Q1788257', 'galinhos'),
    ('mossoro', 'br-rn', 'MVF', '{"pt-BR": "Mossoró", "en-US": "Mossoró", "es-ES": "Mossoró"}', -5.18778, -37.34389, 44, 'Mossoró', 'Q694845', 'mossoro'),
    ('jericoacoara', 'br-ce', 'JJD', '{"pt-BR": "Jericoacoara", "en-US": "Jericoacoara", "es-ES": "Jericoacoara"}', -2.79361, -40.50806, 76, 'Jijoca de Jericoacoara', 'Q1367980', 'jericoacoara'),
    ('canoa-quebrada', 'br-ce', 'ARX', '{"pt-BR": "Canoa Quebrada", "en-US": "Canoa Quebrada", "es-ES": "Canoa Quebrada"}', -4.52833, -37.69278, 63, 'Canoa Quebrada', 'Q2936442', 'canoa quebrada'),
    ('juazeiro-do-norte', 'br-ce', 'JDO', '{"pt-BR": "Juazeiro do Norte", "en-US": "Juazeiro do Norte", "es-ES": "Juazeiro do Norte"}', -7.22417, -39.31306, 53, 'Juazeiro do Norte', 'Q817227', 'juazeiro do norte'),
    ('guaramiranga', 'br-ce', '', '{"pt-BR": "Guaramiranga", "en-US": "Guaramiranga", "es-ES": "Guaramiranga"}', -4.26278, -38.93278, 52, 'Guaramiranga', 'Q1761441', 'guaramiranga'),
    ('ubajara', 'br-ce', '', '{"pt-BR": "Ubajara", "en-US": "Ubajara", "es-ES": "Ubajara"}', -3.85000, -40.93333, 51, 'Ubajara', 'Q1821314', 'ubajara'),
    ('teresina', 'br-pi', 'THE', '{"pt-BR": "Teresina", "en-US": "Teresina", "es-ES": "Teresina"}', -5.09028, -42.81667, 49, 'Teresina', 'Q165341', 'teresina'),
    ('parnaiba', 'br-pi', 'PHB', '{"pt-BR": "Parnaíba", "en-US": "Parnaíba", "es-ES": "Parnaíba"}', -2.90500, -41.77694, 60, 'Parnaíba', 'Q1643864', 'parnaiba'),
    ('barra-grande-do-piaui', 'br-pi', '', '{"pt-BR": "Barra Grande (Piauí)", "en-US": "Barra Grande, Piauí", "es-ES": "Barra Grande (Piauí)"}', -2.92970, -41.40940, 56, '', '', 'barra grande piaui'),
    ('sao-raimundo-nonato', 'br-pi', 'NSR', '{"pt-BR": "São Raimundo Nonato", "en-US": "São Raimundo Nonato", "es-ES": "São Raimundo Nonato"}', -9.01500, -42.69889, 54, 'São Raimundo Nonato', 'Q1935702', 'sao raimundo nonato'),
    ('piripiri', 'br-pi', '', '{"pt-BR": "Piripiri", "en-US": "Piripiri", "es-ES": "Piripiri"}', -4.27330, -41.77690, 42, '', 'Q5200206', 'piripiri'),
    ('sao-luis', 'br-ma', 'SLZ', '{"pt-BR": "São Luís", "en-US": "São Luís", "es-ES": "São Luís"}', -2.52830, -44.30440, 64, 'São Luís, Maranhão', 'Q28441', 'sao luis'),
    ('barreirinhas', 'br-ma', 'BRB', '{"pt-BR": "Barreirinhas", "en-US": "Barreirinhas", "es-ES": "Barreirinhas"}', -2.74690, -42.82640, 75, 'Barreirinhas', 'Q2040600', 'barreirinhas'),
    ('santo-amaro-do-maranhao', 'br-ma', '', '{"pt-BR": "Santo Amaro do Maranhão", "en-US": "Santo Amaro do Maranhão", "es-ES": "Santo Amaro do Maranhão"}', -2.50000, -43.25390, 62, 'Santo Amaro do Maranhão', 'Q665255', 'santo amaro do maranhao'),
    ('alcantara', 'br-ma', '', '{"pt-BR": "Alcântara", "en-US": "Alcântara", "es-ES": "Alcântara"}', -2.40889, -44.41500, 47, 'Alcântara, Maranhão', 'Q939522', 'alcantara'),
    ('carolina', 'br-ma', 'CLN', '{"pt-BR": "Carolina", "en-US": "Carolina", "es-ES": "Carolina"}', -7.33278, -47.46890, 59, 'Carolina, Maranhão', 'Q651807', 'carolina')
) AS v (slug, region, iata, name, lat, lng, popularity, title, qid, search)
JOIN catalog.regions r ON r.slug = v.region
ON CONFLICT (slug) DO NOTHING;

INSERT INTO catalog.city_field_sources (city_id, field, source, confidence)
SELECT c.id, 'geo', 'wikipedia', 'high'
FROM catalog.cities c
WHERE c.wikidata_id <> '' AND NOT EXISTS (SELECT 1 FROM catalog.city_field_sources s WHERE s.city_id = c.id AND s.field = 'geo');

-- +goose Down
DELETE FROM catalog.cities WHERE status = 'draft' AND slug IN (
    'porto-seguro', 'trancoso', 'caraiva', 'morro-de-sao-paulo', 'boipeba', 'itacare',
    'ilheus', 'barra-grande', 'lencois', 'praia-do-forte', 'cachoeira', 'aracaju',
    'sao-cristovao', 'caninde-de-sao-francisco', 'maceio', 'maragogi', 'sao-miguel-dos-milagres', 'marechal-deodoro',
    'piranhas', 'penedo', 'olinda', 'porto-de-galinhas', 'fernando-de-noronha', 'tamandare',
    'caruaru', 'gravata', 'garanhuns', 'petrolina', 'cabo-de-santo-agostinho', 'joao-pessoa',
    'conde', 'campina-grande', 'cabaceiras', 'natal', 'pipa', 'sao-miguel-do-gostoso',
    'galinhos', 'mossoro', 'jericoacoara', 'canoa-quebrada', 'juazeiro-do-norte', 'guaramiranga',
    'ubajara', 'teresina', 'parnaiba', 'barra-grande-do-piaui', 'sao-raimundo-nonato', 'piripiri',
    'sao-luis', 'barreirinhas', 'santo-amaro-do-maranhao', 'alcantara', 'carolina'
);
