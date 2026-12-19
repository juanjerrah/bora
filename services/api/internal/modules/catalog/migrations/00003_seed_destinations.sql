-- +goose Up
-- As 50 cidades da primeira carga (P-22), com seus países e estados. Coordenadas e nomes vêm da
-- Wikipedia e do Wikidata; posições nas listas são editoriais (P-04) e mudam no painel.
-- As cidades nascem como rascunho: só aparecem no app depois da revisão.
INSERT INTO catalog.destinations (slug, kind, country_code, name, locative, status, search_text) VALUES
    ('pais-br', 'country', 'BR', '{"pt-BR": "Brasil", "en-US": "Brazil", "es-ES": "Brasil"}', '{"pt-BR": "no Brasil", "en-US": "in Brazil", "es-ES": "en Brasil"}', 'approved', 'brasil brazil'),
    ('pais-th', 'country', 'TH', '{"pt-BR": "Tailândia", "en-US": "Thailand", "es-ES": "Tailandia"}', '{"pt-BR": "na Tailândia", "en-US": "in Thailand", "es-ES": "en Tailandia"}', 'approved', 'tailandia thailand tailandia'),
    ('pais-tr', 'country', 'TR', '{"pt-BR": "Turquia", "en-US": "Türkiye", "es-ES": "Turquía"}', '{"pt-BR": "na Turquia", "en-US": "in Türkiye", "es-ES": "en Turquía"}', 'approved', 'turquia turkiye turquia'),
    ('pais-gb', 'country', 'GB', '{"pt-BR": "Reino Unido", "en-US": "United Kingdom", "es-ES": "Reino Unido"}', '{"pt-BR": "no Reino Unido", "en-US": "in the United Kingdom", "es-ES": "en Reino Unido"}', 'approved', 'reino unido united kingdom'),
    ('pais-fr', 'country', 'FR', '{"pt-BR": "França", "en-US": "France", "es-ES": "Francia"}', '{"pt-BR": "na França", "en-US": "in France", "es-ES": "en Francia"}', 'approved', 'franca france francia'),
    ('pais-hk', 'country', 'HK', '{"pt-BR": "Hong Kong, China", "en-US": "Hong Kong, China", "es-ES": "Hong Kong, China"}', '{"pt-BR": "em Hong Kong", "en-US": "in Hong Kong", "es-ES": "en Hong Kong"}', 'approved', 'hong kong china'),
    ('pais-ae', 'country', 'AE', '{"pt-BR": "Emirados Árabes Unidos", "en-US": "United Arab Emirates", "es-ES": "Emiratos Árabes Unidos"}', '{"pt-BR": "nos Emirados Árabes Unidos", "en-US": "in the United Arab Emirates", "es-ES": "en Emiratos Árabes Unidos"}', 'approved', 'emirados arabes unidos united arab emirates emiratos arabes unidos'),
    ('pais-jp', 'country', 'JP', '{"pt-BR": "Japão", "en-US": "Japan", "es-ES": "Japón"}', '{"pt-BR": "no Japão", "en-US": "in Japan", "es-ES": "en Japón"}', 'approved', 'japao japan japon'),
    ('pais-it', 'country', 'IT', '{"pt-BR": "Itália", "en-US": "Italy", "es-ES": "Italia"}', '{"pt-BR": "na Itália", "en-US": "in Italy", "es-ES": "en Italia"}', 'approved', 'italia italy italia'),
    ('pais-us', 'country', 'US', '{"pt-BR": "Estados Unidos", "en-US": "United States", "es-ES": "Estados Unidos"}', '{"pt-BR": "nos Estados Unidos", "en-US": "in the United States", "es-ES": "en Estados Unidos"}', 'approved', 'estados unidos united states'),
    ('pais-sg', 'country', 'SG', '{"pt-BR": "Singapura", "en-US": "Singapore", "es-ES": "Singapur"}', '{"pt-BR": "em Singapura", "en-US": "in Singapore", "es-ES": "en Singapur"}', 'approved', 'singapura singapore singapur'),
    ('pais-es', 'country', 'ES', '{"pt-BR": "Espanha", "en-US": "Spain", "es-ES": "España"}', '{"pt-BR": "na Espanha", "en-US": "in Spain", "es-ES": "en España"}', 'approved', 'espanha spain espana'),
    ('pais-pt', 'country', 'PT', '{"pt-BR": "Portugal", "en-US": "Portugal", "es-ES": "Portugal"}', '{"pt-BR": "em Portugal", "en-US": "in Portugal", "es-ES": "en Portugal"}', 'approved', 'portugal'),
    ('pais-nl', 'country', 'NL', '{"pt-BR": "Países Baixos", "en-US": "Netherlands", "es-ES": "Países Bajos"}', '{"pt-BR": "nos Países Baixos", "en-US": "in the Netherlands", "es-ES": "en Países Bajos"}', 'approved', 'paises baixos netherlands paises bajos'),
    ('pais-de', 'country', 'DE', '{"pt-BR": "Alemanha", "en-US": "Germany", "es-ES": "Alemania"}', '{"pt-BR": "na Alemanha", "en-US": "in Germany", "es-ES": "en Alemania"}', 'approved', 'alemanha germany alemania'),
    ('pais-cz', 'country', 'CZ', '{"pt-BR": "Tchéquia", "en-US": "Czechia", "es-ES": "Chequia"}', '{"pt-BR": "na Tchéquia", "en-US": "in Czechia", "es-ES": "en Chequia"}', 'approved', 'tchequia czechia chequia'),
    ('pais-at', 'country', 'AT', '{"pt-BR": "Áustria", "en-US": "Austria", "es-ES": "Austria"}', '{"pt-BR": "na Áustria", "en-US": "in Austria", "es-ES": "en Austria"}', 'approved', 'austria austria'),
    ('pais-hu', 'country', 'HU', '{"pt-BR": "Hungria", "en-US": "Hungary", "es-ES": "Hungría"}', '{"pt-BR": "na Hungria", "en-US": "in Hungary", "es-ES": "en Hungría"}', 'approved', 'hungria hungary hungria'),
    ('pais-gr', 'country', 'GR', '{"pt-BR": "Grécia", "en-US": "Greece", "es-ES": "Grecia"}', '{"pt-BR": "na Grécia", "en-US": "in Greece", "es-ES": "en Grecia"}', 'approved', 'grecia greece grecia'),
    ('pais-ar', 'country', 'AR', '{"pt-BR": "Argentina", "en-US": "Argentina", "es-ES": "Argentina"}', '{"pt-BR": "na Argentina", "en-US": "in Argentina", "es-ES": "en Argentina"}', 'approved', 'argentina'),
    ('pais-cl', 'country', 'CL', '{"pt-BR": "Chile", "en-US": "Chile", "es-ES": "Chile"}', '{"pt-BR": "no Chile", "en-US": "in Chile", "es-ES": "en Chile"}', 'approved', 'chile'),
    ('pais-pe', 'country', 'PE', '{"pt-BR": "Peru", "en-US": "Peru", "es-ES": "Perú"}', '{"pt-BR": "no Peru", "en-US": "in Peru", "es-ES": "en Perú"}', 'approved', 'peru peru'),
    ('pais-co', 'country', 'CO', '{"pt-BR": "Colômbia", "en-US": "Colombia", "es-ES": "Colombia"}', '{"pt-BR": "na Colômbia", "en-US": "in Colombia", "es-ES": "en Colombia"}', 'approved', 'colombia colombia'),
    ('pais-mx', 'country', 'MX', '{"pt-BR": "México", "en-US": "Mexico", "es-ES": "México"}', '{"pt-BR": "no México", "en-US": "in Mexico", "es-ES": "en México"}', 'approved', 'mexico mexico'),
    ('pais-ca', 'country', 'CA', '{"pt-BR": "Canadá", "en-US": "Canada", "es-ES": "Canadá"}', '{"pt-BR": "no Canadá", "en-US": "in Canada", "es-ES": "en Canadá"}', 'approved', 'canada canada'),
    ('pais-kr', 'country', 'KR', '{"pt-BR": "Coreia do Sul", "en-US": "South Korea", "es-ES": "Corea del Sur"}', '{"pt-BR": "na Coreia do Sul", "en-US": "in South Korea", "es-ES": "en Corea del Sur"}', 'approved', 'coreia do sul south korea corea del sur'),
    ('pais-ma', 'country', 'MA', '{"pt-BR": "Marrocos", "en-US": "Morocco", "es-ES": "Marruecos"}', '{"pt-BR": "no Marrocos", "en-US": "in Morocco", "es-ES": "en Marruecos"}', 'approved', 'marrocos morocco marruecos'),
    ('pais-za', 'country', 'ZA', '{"pt-BR": "África do Sul", "en-US": "South Africa", "es-ES": "Sudáfrica"}', '{"pt-BR": "na África do Sul", "en-US": "in South Africa", "es-ES": "en Sudáfrica"}', 'approved', 'africa do sul south africa sudafrica');

INSERT INTO catalog.destinations (slug, kind, country_code, code, name, status, search_text, parent_id)
SELECT v.slug, 'region', v.cc, v.code, v.name::jsonb, 'approved', v.search, c.id
FROM (VALUES
    ('br-rj', 'BR', 'RJ', '{"pt-BR": "Rio de Janeiro", "en-US": "Rio de Janeiro", "es-ES": "Río de Janeiro"}', 'rio de janeiro rio de janeiro'),
    ('br-sp', 'BR', 'SP', '{"pt-BR": "São Paulo", "en-US": "São Paulo", "es-ES": "São Paulo"}', 'sao paulo'),
    ('br-sc', 'BR', 'SC', '{"pt-BR": "Santa Catarina", "en-US": "Santa Catarina", "es-ES": "Santa Catarina"}', 'santa catarina'),
    ('br-rs', 'BR', 'RS', '{"pt-BR": "Rio Grande do Sul", "en-US": "Rio Grande do Sul", "es-ES": "Rio Grande do Sul"}', 'rio grande do sul'),
    ('br-ba', 'BR', 'BA', '{"pt-BR": "Bahia", "en-US": "Bahia", "es-ES": "Bahía"}', 'bahia bahia'),
    ('br-pr', 'BR', 'PR', '{"pt-BR": "Paraná", "en-US": "Paraná", "es-ES": "Paraná"}', 'parana'),
    ('br-pe', 'BR', 'PE', '{"pt-BR": "Pernambuco", "en-US": "Pernambuco", "es-ES": "Pernambuco"}', 'pernambuco'),
    ('br-ce', 'BR', 'CE', '{"pt-BR": "Ceará", "en-US": "Ceará", "es-ES": "Ceará"}', 'ceara'),
    ('us-ny', 'US', 'NY', '{"pt-BR": "Nova York", "en-US": "New York", "es-ES": "Nueva York"}', 'nova york new york nueva york'),
    ('us-fl', 'US', 'FL', '{"pt-BR": "Flórida", "en-US": "Florida", "es-ES": "Florida"}', 'florida florida'),
    ('us-ca', 'US', 'CA', '{"pt-BR": "Califórnia", "en-US": "California", "es-ES": "California"}', 'california california'),
    ('us-nv', 'US', 'NV', '{"pt-BR": "Nevada", "en-US": "Nevada", "es-ES": "Nevada"}', 'nevada'),
    ('ca-on', 'CA', 'ON', '{"pt-BR": "Ontário", "en-US": "Ontario", "es-ES": "Ontario"}', 'ontario ontario'),
    ('ar-rn', 'AR', 'RN', '{"pt-BR": "Río Negro", "en-US": "Río Negro", "es-ES": "Río Negro"}', 'rio negro'),
    ('mx-roo', 'MX', 'ROO', '{"pt-BR": "Quintana Roo", "en-US": "Quintana Roo", "es-ES": "Quintana Roo"}', 'quintana roo'),
    ('es-ct', 'ES', 'CT', '{"pt-BR": "Catalunha", "en-US": "Catalonia", "es-ES": "Cataluña"}', 'catalunha catalonia cataluna'),
    ('it-to', 'IT', 'TO', '{"pt-BR": "Toscana", "en-US": "Tuscany", "es-ES": "Toscana"}', 'toscana tuscany'),
    ('it-ve', 'IT', 'VE', '{"pt-BR": "Vêneto", "en-US": "Veneto", "es-ES": "Véneto"}', 'veneto veneto veneto'),
    ('it-lo', 'IT', 'LO', '{"pt-BR": "Lombardia", "en-US": "Lombardy", "es-ES": "Lombardía"}', 'lombardia lombardy lombardia')
) AS v (slug, cc, code, name, search)
JOIN catalog.destinations c ON c.kind = 'country' AND c.country_code = v.cc;

INSERT INTO catalog.destinations
    (slug, kind, parent_id, country_code, code, name, geo, popularity, country_rank, world_rank, wikipedia_title, wikidata_id, sources, search_text)
SELECT v.slug, 'city', p.id, p.country_code, v.code, v.name::jsonb, ST_SetSRID(ST_MakePoint(v.lng, v.lat), 4326)::geography,
    v.popularity, v.country_rank, v.world_rank, v.title, v.qid, '{"geo": {"source": "wikipedia", "confidence": "high"}}', v.search
FROM (VALUES
    ('rio-de-janeiro', 'br-rj', 'RIO', '{"pt-BR": "Rio de Janeiro", "en-US": "Rio de Janeiro", "es-ES": "Río de Janeiro"}', -22.91111, -43.20556, 95, 1, NULL::int, 'Rio de Janeiro', 'Q8678', 'rio de janeiro rio de janeiro'),
    ('sao-paulo', 'br-sp', 'SAO', '{"pt-BR": "São Paulo", "en-US": "São Paulo", "es-ES": "São Paulo"}', -23.55000, -46.63333, 88, 2, NULL::int, 'São Paulo', 'Q174', 'sao paulo'),
    ('florianopolis', 'br-sc', 'FLN', '{"pt-BR": "Florianópolis", "en-US": "Florianópolis", "es-ES": "Florianópolis"}', -27.59255, -48.55816, 76, 3, NULL::int, 'Florianópolis', 'Q132997', 'florianopolis'),
    ('gramado', 'br-rs', 'GRA', '{"pt-BR": "Gramado", "en-US": "Gramado", "es-ES": "Gramado"}', -29.40000, -50.86667, 74, 4, NULL::int, 'Gramado', 'Q694833', 'gramado'),
    ('salvador', 'br-ba', 'SSA', '{"pt-BR": "Salvador", "en-US": "Salvador", "es-ES": "Salvador"}', -12.97472, -38.47667, 80, 5, NULL::int, 'Salvador, Bahia', 'Q36947', 'salvador'),
    ('foz-do-iguacu', 'br-pr', 'IGU', '{"pt-BR": "Foz do Iguaçu", "en-US": "Foz do Iguaçu", "es-ES": "Foz do Iguaçu"}', -25.54000, -54.58750, 78, 6, NULL::int, 'Foz do Iguaçu', 'Q202316', 'foz do iguacu'),
    ('recife', 'br-pe', 'REC', '{"pt-BR": "Recife", "en-US": "Recife", "es-ES": "Recife"}', -8.05000, -34.90000, 68, 7, NULL::int, 'Recife', 'Q48344', 'recife'),
    ('fortaleza', 'br-ce', 'FOR', '{"pt-BR": "Fortaleza", "en-US": "Fortaleza", "es-ES": "Fortaleza"}', -3.72750, -38.52750, 70, 8, NULL::int, 'Fortaleza', 'Q43463', 'fortaleza'),
    ('bangkok', 'pais-th', 'BKK', '{"pt-BR": "Bancoque", "en-US": "Bangkok", "es-ES": "Bangkok"}', 13.75250, 100.49417, 98, 1, 1, 'Bangkok', 'Q1861', 'bancoque bangkok'),
    ('istambul', 'pais-tr', 'IST', '{"pt-BR": "Istambul", "en-US": "Istanbul", "es-ES": "Estambul"}', 41.01361, 28.95500, 97, 1, 2, 'Istanbul', 'Q406', 'istambul istanbul estambul'),
    ('londres', 'pais-gb', 'LON', '{"pt-BR": "Londres", "en-US": "London", "es-ES": "Londres"}', 51.50722, -0.12750, 97, 1, 3, 'London', 'Q84', 'londres london'),
    ('paris', 'pais-fr', 'PAR', '{"pt-BR": "Paris", "en-US": "Paris", "es-ES": "París"}', 48.85670, 2.35220, 99, 1, 4, 'Paris', 'Q90', 'paris paris'),
    ('hong-kong', 'pais-hk', 'HKG', '{"pt-BR": "Hong Kong", "en-US": "Hong Kong", "es-ES": "Hong Kong"}', 22.30000, 114.20000, 92, 1, 5, 'Hong Kong', 'Q8646', 'hong kong'),
    ('dubai', 'pais-ae', 'DXB', '{"pt-BR": "Dubai", "en-US": "Dubai", "es-ES": "Dubái"}', 25.20472, 55.27083, 92, 1, 6, 'Dubai', 'Q612', 'dubai dubai'),
    ('toquio', 'pais-jp', 'TYO', '{"pt-BR": "Tóquio", "en-US": "Tokyo", "es-ES": "Tokio"}', 35.68972, 139.69222, 96, 1, 7, 'Tokyo', 'Q1490', 'toquio tokyo tokio'),
    ('roma', 'pais-it', 'ROM', '{"pt-BR": "Roma", "en-US": "Rome", "es-ES": "Roma"}', 41.89333, 12.48278, 95, 1, 8, 'Rome', 'Q220', 'roma rome'),
    ('nova-york', 'us-ny', 'NYC', '{"pt-BR": "Nova York", "en-US": "New York", "es-ES": "Nueva York"}', 40.71280, -74.00610, 97, 1, 9, 'New York City', 'Q60', 'nova york new york nueva york nova iorque new york city'),
    ('singapura', 'pais-sg', 'SIN', '{"pt-BR": "Singapura", "en-US": "Singapore", "es-ES": "Singapur"}', 1.28333, 103.83333, 90, 1, 10, 'Singapore', 'Q334', 'singapura singapore singapur'),
    ('barcelona', 'es-ct', 'BCN', '{"pt-BR": "Barcelona", "en-US": "Barcelona", "es-ES": "Barcelona"}', 41.38278, 2.17694, 93, 1, NULL::int, 'Barcelona', 'Q1492', 'barcelona'),
    ('madri', 'pais-es', 'MAD', '{"pt-BR": "Madri", "en-US": "Madrid", "es-ES": "Madrid"}', 40.41690, -3.70330, 88, 2, NULL::int, 'Madrid', 'Q2807', 'madri madrid'),
    ('lisboa', 'pais-pt', 'LIS', '{"pt-BR": "Lisboa", "en-US": "Lisbon", "es-ES": "Lisboa"}', 38.72528, -9.15000, 91, 1, NULL::int, 'Lisbon', 'Q597', 'lisboa lisbon'),
    ('porto', 'pais-pt', 'OPO', '{"pt-BR": "Porto", "en-US": "Porto", "es-ES": "Oporto"}', 41.15000, -8.61080, 84, 2, NULL::int, 'Porto', 'Q36433', 'porto oporto'),
    ('amsterda', 'pais-nl', 'AMS', '{"pt-BR": "Amsterdã", "en-US": "Amsterdam", "es-ES": "Ámsterdam"}', 52.37278, 4.89361, 88, 1, NULL::int, 'Amsterdam', 'Q727', 'amsterda amsterdam amsterdam'),
    ('berlim', 'pais-de', 'BER', '{"pt-BR": "Berlim", "en-US": "Berlin", "es-ES": "Berlín"}', 52.52000, 13.40500, 84, 1, NULL::int, 'Berlin', 'Q64', 'berlim berlin berlin'),
    ('praga', 'pais-cz', 'PRG', '{"pt-BR": "Praga", "en-US": "Prague", "es-ES": "Praga"}', 50.08750, 14.42139, 86, 1, NULL::int, 'Prague', 'Q1085', 'praga prague'),
    ('viena', 'pais-at', 'VIE', '{"pt-BR": "Viena", "en-US": "Vienna", "es-ES": "Viena"}', 48.20830, 16.37250, 84, 1, NULL::int, 'Vienna', 'Q1741', 'viena vienna'),
    ('budapeste', 'pais-hu', 'BUD', '{"pt-BR": "Budapeste", "en-US": "Budapest", "es-ES": "Budapest"}', 47.49250, 19.05139, 83, 1, NULL::int, 'Budapest', 'Q1781', 'budapeste budapest'),
    ('atenas', 'pais-gr', 'ATH', '{"pt-BR": "Atenas", "en-US": "Athens", "es-ES": "Atenas"}', 37.98417, 23.72806, 86, 1, NULL::int, 'Athens', 'Q1524', 'atenas athens'),
    ('florenca', 'it-to', 'FLR', '{"pt-BR": "Florença", "en-US": "Florence", "es-ES": "Florencia"}', 43.77139, 11.25417, 87, 2, NULL::int, 'Florence', 'Q2044', 'florenca florence florencia'),
    ('veneza', 'it-ve', 'VCE', '{"pt-BR": "Veneza", "en-US": "Venice", "es-ES": "Venecia"}', 45.43750, 12.33583, 88, 3, NULL::int, 'Venice', 'Q641', 'veneza venice venecia'),
    ('milao', 'it-lo', 'MIL', '{"pt-BR": "Milão", "en-US": "Milan", "es-ES": "Milán"}', 45.46694, 9.19000, 82, 4, NULL::int, 'Milan', 'Q490', 'milao milan milan'),
    ('buenos-aires', 'pais-ar', 'BUE', '{"pt-BR": "Buenos Aires", "en-US": "Buenos Aires", "es-ES": "Buenos Aires"}', -34.60389, -58.38139, 87, 1, NULL::int, 'Buenos Aires', 'Q1486', 'buenos aires'),
    ('bariloche', 'ar-rn', 'BRC', '{"pt-BR": "Bariloche", "en-US": "Bariloche", "es-ES": "San Carlos de Bariloche"}', -41.15000, -71.30000, 77, 2, NULL::int, 'Bariloche', 'Q47772', 'bariloche san carlos de bariloche'),
    ('santiago', 'pais-cl', 'SCL', '{"pt-BR": "Santiago", "en-US": "Santiago", "es-ES": "Santiago de Chile"}', -33.43750, -70.65000, 81, 1, NULL::int, 'Santiago', 'Q2887', 'santiago santiago de chile'),
    ('cusco', 'pais-pe', 'CUZ', '{"pt-BR": "Cusco", "en-US": "Cusco", "es-ES": "Cusco"}', -13.51690, -71.97860, 85, 1, NULL::int, 'Cusco', 'Q5582862', 'cusco'),
    ('lima', 'pais-pe', 'LIM', '{"pt-BR": "Lima", "en-US": "Lima", "es-ES": "Lima"}', -12.06000, -77.03750, 76, 2, NULL::int, 'Lima', 'Q2868', 'lima'),
    ('cartagena', 'pais-co', 'CTG', '{"pt-BR": "Cartagena", "en-US": "Cartagena", "es-ES": "Cartagena de Indias"}', 10.40000, -75.50000, 80, 1, NULL::int, 'Cartagena, Colombia', 'Q657461', 'cartagena cartagena de indias cartagena das indias'),
    ('cidade-do-mexico', 'pais-mx', 'MEX', '{"pt-BR": "Cidade do México", "en-US": "Mexico City", "es-ES": "Ciudad de México"}', 19.43333, -99.13333, 86, 1, NULL::int, 'Mexico City', 'Q1489', 'cidade do mexico mexico city ciudad de mexico'),
    ('cancun', 'mx-roo', 'CUN', '{"pt-BR": "Cancún", "en-US": "Cancún", "es-ES": "Cancún"}', 21.16056, -86.84750, 85, 2, NULL::int, 'Cancún', 'Q8969', 'cancun'),
    ('miami', 'us-fl', 'MIA', '{"pt-BR": "Miami", "en-US": "Miami", "es-ES": "Miami"}', 25.77417, -80.19361, 86, 2, NULL::int, 'Miami', 'Q8652', 'miami'),
    ('orlando', 'us-fl', 'ORL', '{"pt-BR": "Orlando", "en-US": "Orlando", "es-ES": "Orlando"}', 28.54222, -81.37917, 88, 3, NULL::int, 'Orlando, Florida', 'Q49233', 'orlando'),
    ('los-angeles', 'us-ca', 'LAX', '{"pt-BR": "Los Angeles", "en-US": "Los Angeles", "es-ES": "Los Ángeles"}', 34.05000, -118.25000, 85, 4, NULL::int, 'Los Angeles', 'Q65', 'los angeles los angeles'),
    ('sao-francisco', 'us-ca', 'SFO', '{"pt-BR": "São Francisco", "en-US": "San Francisco", "es-ES": "San Francisco"}', 37.77750, -122.41639, 84, 5, NULL::int, 'San Francisco', 'Q62', 'sao francisco san francisco'),
    ('las-vegas', 'us-nv', 'LAS', '{"pt-BR": "Las Vegas", "en-US": "Las Vegas", "es-ES": "Las Vegas"}', 36.16917, -115.14056, 86, 6, NULL::int, 'Las Vegas', 'Q23768', 'las vegas'),
    ('toronto', 'ca-on', 'YTO', '{"pt-BR": "Toronto", "en-US": "Toronto", "es-ES": "Toronto"}', 43.65250, -79.38167, 80, 1, NULL::int, 'Toronto', 'Q172', 'toronto'),
    ('quioto', 'pais-jp', 'UKY', '{"pt-BR": "Quioto", "en-US": "Kyoto", "es-ES": "Kioto"}', 35.01161, 135.76811, 90, 2, NULL::int, 'Kyoto', 'Q34600', 'quioto kyoto kioto'),
    ('osaka', 'pais-jp', 'OSA', '{"pt-BR": "Osaka", "en-US": "Osaka", "es-ES": "Osaka"}', 34.69389, 135.50222, 86, 3, NULL::int, 'Osaka', 'Q35765', 'osaka'),
    ('seul', 'pais-kr', 'SEL', '{"pt-BR": "Seul", "en-US": "Seoul", "es-ES": "Seúl"}', 37.56000, 126.99000, 88, 1, NULL::int, 'Seoul', 'Q8684', 'seul seoul seul'),
    ('marraquexe', 'pais-ma', 'RAK', '{"pt-BR": "Marraquexe", "en-US": "Marrakech", "es-ES": "Marrakech"}', 31.63000, -8.00889, 83, 1, NULL::int, 'Marrakesh', 'Q101625', 'marraquexe marrakech'),
    ('cidade-do-cabo', 'pais-za', 'CPT', '{"pt-BR": "Cidade do Cabo", "en-US": "Cape Town", "es-ES": "Ciudad del Cabo"}', -33.92528, 18.42389, 84, 1, NULL::int, 'Cape Town', 'Q5465', 'cidade do cabo cape town ciudad del cabo')
) AS v (slug, parent, code, name, lat, lng, popularity, country_rank, world_rank, title, qid, search)
JOIN catalog.destinations p ON p.slug = v.parent;

-- +goose Down
-- Apaga tudo do catálogo: passeios, cargas e fotos dependem das cidades.
DELETE FROM catalog.ingest_jobs;
DELETE FROM catalog.places;
DELETE FROM catalog.destinations WHERE kind = 'city';
DELETE FROM catalog.destinations WHERE kind = 'region';
DELETE FROM catalog.destinations;
