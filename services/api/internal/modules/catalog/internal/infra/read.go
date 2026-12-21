// Package infra guarda o catálogo no PostgreSQL.
package infra

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"bora/services/api/internal/modules/catalog/internal/app"
	"bora/services/api/internal/modules/catalog/internal/domain"
)

// Store implementa app.Catalog, app.Admin e app.Jobs no schema catalog.
type Store struct {
	DB     *pgxpool.Pool
	Module string // schema do outbox
	// OnDemand mostra também as cidades sem passeio que podem ser carregadas na hora.
	OnDemand bool
}

// photoJSON monta a foto de f (place_photos) com os nomes dos campos de domain.Photo.
const photoJSON = `jsonb_build_object('ID', f.id, 'URL', f.url, 'ThumbURL', f.thumb_url, 'PageURL', f.page_url,
	'Width', f.width, 'Height', f.height, 'Source', f.source, 'Author', f.author, 'License', f.license,
	'LicenseURL', coalesce((SELECT l.url FROM catalog.licenses l WHERE l.code = f.license), ''),
	'CreditRequired', coalesce((SELECT l.credit_required FROM catalog.licenses l WHERE l.code = f.license), false))`

// coverPhoto escolhe a capa de d: a foto marcada em cover_photo_url ou, se ela não existe,
// a primeira foto do passeio publicado mais popular.
const coverPhoto = `(SELECT ` + photoJSON + `
	FROM catalog.places p JOIN catalog.place_photos f ON f.place_id = p.id
	WHERE p.city_id = d.id AND p.status = 'approved'
	ORDER BY (f.url = d.cover_photo_url) DESC, p.popularity DESC, p.slug, f.position, f.created_at LIMIT 1)`

// destinationColumns espera d (destino, de catalog.destination_rows), r (estado, se houver) e c (país).
const destinationColumns = `d.id::text, d.slug, d.kind, coalesce(d.parent_id::text, ''), d.country_code, d.code,
	d.name, d.locative, d.tagline, coalesce(c.name, '{}'), coalesce(r.name, '{}'), coalesce(r.code, ''),
	ST_Y(d.geo::geometry), ST_X(d.geo::geometry), d.climate, d.popularity, d.country_rank, d.world_rank,
	d.status, d.wikipedia_title, d.updated_at, ` + coverPhoto

const destinationJoins = `
	LEFT JOIN catalog.regions r ON r.id = d.parent_id
	LEFT JOIN catalog.countries c ON c.code = d.country_code AND d.kind <> 'country'`

func destinationDest(d *domain.Destination, lat, lng **float64) []any {
	return []any{
		&d.ID, &d.Slug, &d.Kind, &d.ParentID, &d.CountryCode, &d.Code,
		&d.Name, &d.Locative, &d.Tagline, &d.CountryName, &d.RegionName, &d.RegionCode,
		lat, lng, &d.Climate, &d.Popularity, &d.CountryRank, &d.WorldRank,
		&d.Status, &d.WikipediaTitle, &d.UpdatedAt, &d.Cover,
	}
}

func scanDestination(row pgx.CollectableRow, extra ...any) (domain.Destination, error) {
	var d domain.Destination
	var lat, lng *float64
	err := row.Scan(append(destinationDest(&d, &lat, &lng), extra...)...)
	d.Geo = point(lat, lng)
	return d, err
}

func point(lat, lng *float64) *domain.Point {
	if lat == nil || lng == nil {
		return nil
	}
	return &domain.Point{Lat: *lat, Lng: *lng}
}

func (s *Store) destinations(ctx context.Context, sql string, args ...any) ([]domain.Destination, error) {
	rows, err := s.DB.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Destination, error) {
		var n int
		d, err := scanDestination(row, &n)
		d.PlacesCount = n
		return d, err
	})
}

func one[T any](list []T, err error) (T, error) {
	var zero T
	if err != nil {
		return zero, err
	}
	if len(list) == 0 {
		return zero, app.ErrNotFound
	}
	return list[0], nil
}

// Country devolve o país, com ou sem cidades publicadas.
func (s *Store) Country(ctx context.Context, code string) (domain.Destination, error) {
	return one(s.destinations(ctx, `SELECT `+destinationColumns+`, 0 FROM catalog.destination_rows d`+destinationJoins+`
		WHERE d.kind = 'country' AND d.country_code = $1`, code))
}

// Destinations lista cidades publicadas, na ordem editorial.
func (s *Store) Destinations(ctx context.Context, f app.DestinationFilter) ([]domain.Destination, error) {
	where, args := "", []any{f.Limit}
	order := "d.country_rank NULLS LAST, d.popularity DESC, d.slug"
	switch {
	case f.World:
		where, order = "d.world_rank IS NOT NULL", "d.world_rank, d.popularity DESC, d.slug"
	case f.ParentID != "":
		args = append(args, f.ParentID)
		where = `(d.parent_id = $2 OR d.country_code = (SELECT code FROM catalog.countries WHERE id = $2))`
	default:
		args = append(args, f.CountryCode)
		where = "d.country_code = $2"
	}
	return s.destinations(ctx, `SELECT `+destinationColumns+`, l.places_count
		FROM catalog.destination_rows d JOIN catalog.live_cities l ON l.id = d.id`+destinationJoins+`
		WHERE `+where+` ORDER BY `+order+` LIMIT $1`, args...)
}

// Destination devolve uma cidade publicada, ou um país ou estado que tenha alguma.
func (s *Store) Destination(ctx context.Context, id string) (domain.Destination, error) {
	return one(s.destinations(ctx, `SELECT `+destinationColumns+`, coalesce(l.places_count, 0)
		FROM catalog.destination_rows d LEFT JOIN catalog.live_cities l ON l.id = d.id`+destinationJoins+`
		WHERE d.id = $1 AND `+s.visible(), id))
}

// DestinationsByID busca destinos em lote, publicados ou não.
func (s *Store) DestinationsByID(ctx context.Context, ids []string) ([]domain.Destination, error) {
	return s.destinations(ctx, `SELECT `+destinationColumns+`, coalesce(l.places_count, 0)
		FROM catalog.destination_rows d LEFT JOIN catalog.live_cities l ON l.id = d.id`+destinationJoins+`
		WHERE d.id = ANY($1::uuid[])`, ids)
}

// visible escolhe o que aparece no app. Espera o LEFT JOIN de live_cities como l.
func (s *Store) visible() string {
	if !s.OnDemand {
		return published
	}
	return `(` + published + ` OR d.kind = 'city' AND EXISTS (SELECT 1 FROM catalog.cities o WHERE o.id = d.id AND o.on_demand))`
}

const published = `(l.id IS NOT NULL
	OR d.kind = 'region' AND EXISTS (SELECT 1 FROM catalog.live_cities x WHERE x.region_id = d.id)
	OR d.kind = 'country' AND EXISTS (SELECT 1 FROM catalog.live_cities x WHERE x.country_code = d.country_code))`

// Countries lista os países com cidade publicada e até 3 cidades de cada.
func (s *Store) Countries(ctx context.Context) ([]app.Country, error) {
	rows, err := s.DB.Query(ctx, `SELECT `+destinationColumns+`, l.n, l.cities
		FROM catalog.destination_rows d
		JOIN (SELECT x.country_code, count(*) AS n, max(x.popularity) AS top,
				(array_agg(x.name ORDER BY x.country_rank NULLS LAST, x.popularity DESC))[1:3] AS cities
			FROM catalog.destination_rows x JOIN catalog.live_cities lc ON lc.id = x.id
			GROUP BY x.country_code) l ON l.country_code = d.country_code`+destinationJoins+`
		WHERE d.kind = 'country' ORDER BY l.n DESC, l.top DESC, d.slug`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (app.Country, error) {
		var c app.Country
		var n int
		d, err := scanDestination(row, &n, &c.Cities)
		d.PlacesCount = n
		c.Destination = d
		return c, err
	})
}

// LiveCities lista as cidades publicadas, da mais para a menos popular.
func (s *Store) LiveCities(ctx context.Context) ([]domain.Destination, error) {
	return s.destinations(ctx, `SELECT `+destinationColumns+`, l.places_count
		FROM catalog.destination_rows d JOIN catalog.live_cities l ON l.id = d.id`+destinationJoins+`
		ORDER BY d.popularity DESC, d.slug`)
}

// Trending lista as cidades publicadas mais abertas pela busca desde since.
func (s *Store) Trending(ctx context.Context, since time.Time, limit int) ([]domain.Destination, error) {
	return s.destinations(ctx, `SELECT `+destinationColumns+`, l.places_count
		FROM catalog.destination_rows d JOIN catalog.live_cities l ON l.id = d.id`+destinationJoins+`
		LEFT JOIN (SELECT city_id, sum(hits) AS hits FROM catalog.city_search_hits WHERE day >= $1::date
			GROUP BY city_id) h ON h.city_id = d.id
		ORDER BY coalesce(h.hits, 0) DESC, d.popularity DESC, d.slug LIMIT $2`, since, limit)
}

// AddSearchHit soma uma abertura pela busca no dia de hoje.
func (s *Store) AddSearchHit(ctx context.Context, destinationID string) error {
	_, err := s.DB.Exec(ctx, `INSERT INTO catalog.city_search_hits (city_id)
		SELECT l.id FROM catalog.live_cities l WHERE l.id = $1
		ON CONFLICT (city_id, day) DO UPDATE SET hits = catalog.city_search_hits.hits + 1`, destinationID)
	return err
}

var escapeLike = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// Search procura no começo das palavras e, por semelhança, perdoa erro de digitação.
func (s *Store) Search(ctx context.Context, q string, limit int) ([]domain.Destination, error) {
	return s.destinations(ctx, `SELECT `+destinationColumns+`, coalesce(l.places_count, 0)
		FROM catalog.destination_rows d LEFT JOIN catalog.live_cities l ON l.id = d.id`+destinationJoins+`
		WHERE `+s.visible()+` AND (d.search_text LIKE $2 || '%' OR d.search_text LIKE '% ' || $2 || '%'
			OR length($1) >= 4 AND word_similarity($1, d.search_text) >= 0.5)
		-- Palavra inteira antes de prefixo, para "brasil" trazer o país antes de Brasília.
		ORDER BY CASE WHEN ' ' || d.search_text || ' ' LIKE '% ' || $2 || ' %' THEN 0
				WHEN d.search_text LIKE $2 || '%' THEN 1
				WHEN d.search_text LIKE '% ' || $2 || '%' THEN 2 ELSE 3 END,
			round(word_similarity($1, d.search_text)::numeric, 1) DESC,
			(d.kind = 'city') DESC, d.popularity DESC, d.slug
		LIMIT $3`, q, escapeLike.Replace(q), limit)
}

// placeColumns espera p (passeio, de catalog.place_rows) e d (cidade). As fotos vêm em JSON para não virar N+1.
const placeColumns = `p.id::text, p.city_id::text, p.slug, p.status, d.name, p.name, p.kind, p.neighborhood,
	p.categories, p.description, p.about, p.tips, ST_Y(p.geo::geometry), ST_X(p.geo::geometry),
	p.duration_min, p.duration_max, p.best_time, p.full_day, p.season_months, p.period_fit, p.alternatives,
	p.popularity, p.wikipedia_title, p.wikidata_id, p.sources, p.translation_sample, p.rating_avg, p.rating_count,
	p.updated_at, coalesce(ST_Distance(p.geo, d.geo) / 1000, 0),
	(SELECT coalesce(jsonb_agg(` + photoJSON + ` ORDER BY f.position, f.created_at), '[]')
		FROM catalog.place_photos f WHERE f.place_id = p.id),
	(SELECT jsonb_build_object('id', g.google_id, 'rating', round(g.rating::numeric, 1), 'rating_count', g.rating_count,
		'maps_url', g.maps_url, 'photos', g.photos) FROM catalog.place_google g WHERE g.place_id = p.id)`

func scanPlace(row pgx.CollectableRow, extra ...any) (domain.Place, error) {
	var p domain.Place
	var lat, lng *float64
	err := row.Scan(append([]any{
		&p.ID, &p.DestinationID, &p.Slug, &p.Status, &p.DestinationName, &p.Name, &p.Kind, &p.Neighborhood,
		&p.Categories, &p.Description, &p.About, &p.Tips, &lat, &lng,
		&p.DurationMin, &p.DurationMax, &p.BestTime, &p.FullDay, &p.SeasonMonths, &p.PeriodFit, &p.Alternatives,
		&p.Popularity, &p.WikipediaTitle, &p.WikidataID, &p.Sources, &p.TranslationSample, &p.RatingAvg, &p.RatingCount,
		&p.UpdatedAt, &p.DestinationDistanceKm, &p.Photos, &p.Google,
	}, extra...)...)
	p.Geo = point(lat, lng)
	return p, err
}

// page lê uma página e o total, que vem repetido em cada linha.
func (s *Store) page(ctx context.Context, sql string, args ...any) ([]domain.Place, int, error) {
	rows, err := s.DB.Query(ctx, sql, args...)
	if err != nil {
		return nil, 0, err
	}
	total := 0
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Place, error) { return scanPlace(row, &total) })
	return list, total, err
}

const livePlace = `p.status = 'approved' AND d.status = 'approved'`

// Places lista os passeios publicados de uma cidade, do mais para o menos popular.
func (s *Store) Places(ctx context.Context, destinationID string, limit, offset int) ([]domain.Place, int, error) {
	return s.page(ctx, `SELECT `+placeColumns+`, count(*) OVER ()
		FROM catalog.place_rows p JOIN catalog.cities d ON d.id = p.city_id
		WHERE p.city_id = $1 AND `+livePlace+`
		ORDER BY p.popularity DESC, p.slug LIMIT $2 OFFSET $3`, destinationID, limit, offset)
}

// PlacesByID busca passeios em lote, publicados ou não.
func (s *Store) PlacesByID(ctx context.Context, ids []string) ([]domain.Place, error) {
	list, _, err := s.page(ctx, `SELECT `+placeColumns+`, 0
		FROM catalog.place_rows p JOIN catalog.cities d ON d.id = p.city_id
		WHERE p.id = ANY($1::uuid[])`, ids)
	return list, err
}

// Place devolve um passeio publicado.
func (s *Store) Place(ctx context.Context, id string) (domain.Place, error) {
	return s.place(ctx, s.DB, livePlace, id)
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func (s *Store) place(ctx context.Context, db querier, where, id string) (domain.Place, error) {
	rows, err := db.Query(ctx, `SELECT `+placeColumns+`
		FROM catalog.place_rows p JOIN catalog.cities d ON d.id = p.city_id WHERE p.id = $1 AND `+where, id)
	if err != nil {
		return domain.Place{}, err
	}
	p, err := pgx.CollectExactlyOneRow(rows, func(row pgx.CollectableRow) (domain.Place, error) { return scanPlace(row) })
	if errors.Is(err, pgx.ErrNoRows) {
		return p, app.ErrNotFound
	}
	return p, err
}

// Nearby devolve os passeios publicados no raio, do mais perto para o mais longe.
func (s *Store) Nearby(ctx context.Context, at domain.Point, radiusM float64, limit int) ([]domain.Place, error) {
	rows, err := s.DB.Query(ctx, `SELECT `+placeColumns+`, ST_Distance(p.geo, me.at)
		FROM catalog.place_rows p JOIN catalog.cities d ON d.id = p.city_id,
			(SELECT ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography AS at) me
		WHERE `+livePlace+` AND ST_DWithin(p.geo, me.at, $3)
		ORDER BY p.geo <-> me.at LIMIT $4`, at.Lng, at.Lat, radiusM, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Place, error) {
		var m float64
		p, err := scanPlace(row, &m)
		p.DistanceM = m
		return p, err
	})
}

// SaveRating copia a nota de um passeio, se ela não é mais velha que a já guardada.
func (s *Store) SaveRating(ctx context.Context, placeID string, average *float64, count int, at time.Time) error {
	_, err := s.DB.Exec(ctx, `INSERT INTO catalog.place_ratings AS r (place_id, rating_avg, rating_count, computed_at)
		SELECT id, $2, $3, $4 FROM catalog.places WHERE id = $1
		ON CONFLICT (place_id) DO UPDATE SET rating_avg = excluded.rating_avg, rating_count = excluded.rating_count,
			computed_at = excluded.computed_at
		WHERE r.computed_at IS NULL OR r.computed_at < excluded.computed_at`, placeID, average, count, at)
	return err
}
