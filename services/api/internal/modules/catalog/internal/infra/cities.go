package infra

import (
	"context"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"

	"bora/services/api/internal/modules/catalog/internal/domain"
	"bora/services/api/internal/modules/catalog/internal/sources"
)

// ImportCities cadastra as cidades da lista que ainda não existem, para carregar sob demanda.
// Devolve quantas entraram. Repetir é seguro.
func (s *Store) ImportCities(ctx context.Context, list []sources.ListedCity) (int, error) {
	total := 0
	err := pgx.BeginFunc(ctx, s.DB, func(tx pgx.Tx) error {
		known, err := curatedCities(ctx, tx)
		if err != nil {
			return err
		}
		list = slices.DeleteFunc(slices.Clone(list), func(c sources.ListedCity) bool {
			return slices.ContainsFunc(known[c.CountryCode], func(k curatedCity) bool {
				return k.geo.DistanceM(c.Geo) <= sameCityM && slices.ContainsFunc(k.names, func(n string) bool { return slices.Contains(c.Names, n) })
			})
		})
		regions, err := regionIDs(ctx, tx)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `CREATE TEMP TABLE listed (slug text, country_code text, region_id text, name text,
			lat float8, lng float8, popularity int, search_text text) ON COMMIT DROP`)
		if err != nil {
			return err
		}
		_, err = tx.CopyFrom(ctx, pgx.Identifier{"listed"},
			[]string{"slug", "country_code", "region_id", "name", "lat", "lng", "popularity", "search_text"},
			pgx.CopyFromSlice(len(list), func(i int) ([]any, error) {
				c := list[i]
				return []any{c.Slug, c.CountryCode, regions[c.CountryCode+"."+c.Region], c.Name, c.Geo.Lat, c.Geo.Lng,
					c.Popularity, strings.Join(c.Names, " ")}, nil
			}))
		if err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, `INSERT INTO catalog.cities (slug, country_code, region_id, name, geo, popularity, search_text, on_demand)
			SELECT l.slug, l.country_code, nullif(l.region_id, '')::uuid,
				jsonb_build_object('pt-BR', l.name, 'en-US', l.name, 'es-ES', l.name),
				ST_SetSRID(ST_MakePoint(l.lng, l.lat), 4326)::geography, l.popularity, l.search_text, true
			FROM listed l JOIN catalog.countries co ON co.code = l.country_code
			ON CONFLICT (slug) DO NOTHING`)
		total = int(tag.RowsAffected())
		return err
	})
	return total, err
}

// sameCityM é até onde uma cidade da lista com o mesmo nome é a que já foi cadastrada à mão.
const sameCityM = 25_000

type curatedCity struct {
	names []string
	geo   domain.Point
}

// curatedCities lista por país as cidades cadastradas à mão.
func curatedCities(ctx context.Context, tx pgx.Tx) (map[string][]curatedCity, error) {
	rows, err := tx.Query(ctx, `SELECT country_code, name, ST_Y(geo::geometry), ST_X(geo::geometry) FROM catalog.cities WHERE NOT on_demand`)
	if err != nil {
		return nil, err
	}
	out := map[string][]curatedCity{}
	var country string
	var name domain.Text
	var at domain.Point
	_, err = pgx.ForEachRow(rows, []any{&country, &name, &at.Lat, &at.Lng}, func() error {
		c := curatedCity{geo: at}
		for _, l := range domain.Langs {
			// "Barra Grande (Piauí)" é "Barra Grande".
			n, _, _ := strings.Cut(name[l], "(")
			c.names = append(c.names, domain.Normalize(n))
		}
		out[country] = append(out[country], c)
		name = nil
		return nil
	})
	return out, err
}

// regionIDs liga "BR.sao paulo" ao id do estado, em qualquer dos idiomas.
func regionIDs(ctx context.Context, tx pgx.Tx) (map[string]string, error) {
	rows, err := tx.Query(ctx, `SELECT id::text, country_code, name FROM catalog.regions`)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	var id, country string
	var name domain.Text
	_, err = pgx.ForEachRow(rows, []any{&id, &country, &name}, func() error {
		for _, l := range domain.Langs {
			if n := domain.Normalize(name[l]); n != "" {
				out[country+"."+n] = id
			}
		}
		name = nil
		return nil
	})
	return out, err
}
