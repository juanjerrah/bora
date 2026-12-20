package infra

import (
	"context"

	"github.com/jackc/pgx/v5"

	"bora/services/api/internal/modules/catalog/internal/domain"
)

// statement é um comando com seus argumentos, para gravar várias tabelas em sequência.
type statement struct {
	sql  string
	args []any
}

func run(ctx context.Context, tx pgx.Tx, list []statement) error {
	for _, st := range list {
		if _, err := tx.Exec(ctx, st.sql, st.args...); err != nil {
			return err
		}
	}
	return nil
}

// object troca o que não é objeto JSON (null, por exemplo) por {} antes de abrir com jsonb_each.
const object = `CASE WHEN jsonb_typeof($2::jsonb) = 'object' THEN $2::jsonb ELSE '{}'::jsonb END`

// saveDetails troca as listas do passeio (as tabelas filhas de places) pelas de p. Alternativas
// que ainda não existem na cidade ficam pendentes; e as pendências de outros passeios que
// apontavam para este passeio viram ligação.
func saveDetails(ctx context.Context, tx pgx.Tx, placeID string, p domain.Place) error {
	return run(ctx, tx, []statement{
		{`DELETE FROM catalog.place_categories WHERE place_id = $1`, []any{placeID}},
		{`INSERT INTO catalog.place_categories (place_id, category_code, position)
			SELECT $1::uuid, c.code, min(c.n) FROM unnest($2::text[]) WITH ORDINALITY AS c (code, n) GROUP BY c.code`,
			[]any{placeID, list(p.Categories)}},

		{`DELETE FROM catalog.place_season_months WHERE place_id = $1`, []any{placeID}},
		{`INSERT INTO catalog.place_season_months (place_id, month)
			SELECT DISTINCT $1::uuid, m FROM unnest($2::int[]) m`, []any{placeID, p.SeasonMonths}},

		{`DELETE FROM catalog.place_period_fit WHERE place_id = $1`, []any{placeID}},
		{`INSERT INTO catalog.place_period_fit (place_id, period, fit, reason)
			SELECT $1::uuid, f.key, f.value ->> 'status',
				CASE WHEN jsonb_typeof(f.value -> 'reason') = 'object' THEN f.value -> 'reason' ELSE '{}' END
			FROM jsonb_each(` + object + `) f`, []any{placeID, p.PeriodFit}},

		// {"pt-BR": ["a", "b"], "en-US": [...]} vira uma linha por posição, com o texto de cada idioma.
		{`DELETE FROM catalog.place_tips WHERE place_id = $1`, []any{placeID}},
		{`INSERT INTO catalog.place_tips (place_id, position, text)
			SELECT $1::uuid, t.n, jsonb_object_agg(l.key, t.tip)
			FROM jsonb_each(` + object + `) l, jsonb_array_elements_text(
				CASE WHEN jsonb_typeof(l.value) = 'array' THEN l.value ELSE '[]' END) WITH ORDINALITY AS t (tip, n)
			GROUP BY t.n`, []any{placeID, p.Tips}},

		{`DELETE FROM catalog.place_field_sources WHERE place_id = $1`, []any{placeID}},
		{`INSERT INTO catalog.place_field_sources (place_id, field, source, confidence)
			SELECT $1::uuid, s.key, coalesce(s.value ->> 'source', ''), coalesce(s.value ->> 'confidence', '')
			FROM jsonb_each(` + object + `) s WHERE jsonb_typeof(s.value) = 'object'`, []any{placeID, p.Sources}},

		{`DELETE FROM catalog.place_alternatives WHERE place_id = $1`, []any{placeID}},
		{`DELETE FROM catalog.place_pending_alternatives WHERE place_id = $1`, []any{placeID}},
		{`INSERT INTO catalog.place_alternatives (city_id, place_id, alternative_id, position)
			SELECT p.city_id, p.id, alt.id, min(a.n)
			FROM catalog.places p, unnest($2::text[]) WITH ORDINALITY AS a (slug, n)
			JOIN catalog.places alt ON alt.slug = a.slug
			WHERE p.id = $1 AND alt.city_id = p.city_id AND alt.id <> p.id
			GROUP BY p.city_id, p.id, alt.id`, []any{placeID, list(p.Alternatives)}},
		{`INSERT INTO catalog.place_pending_alternatives (city_id, place_id, slug, position)
			SELECT p.city_id, p.id, a.slug, min(a.n)
			FROM catalog.places p, unnest($2::text[]) WITH ORDINALITY AS a (slug, n)
			WHERE p.id = $1 AND a.slug <> p.slug
				AND NOT EXISTS (SELECT 1 FROM catalog.places x WHERE x.city_id = p.city_id AND x.slug = a.slug)
			GROUP BY p.city_id, p.id, a.slug`, []any{placeID, list(p.Alternatives)}},
		{`WITH resolved AS (
				DELETE FROM catalog.place_pending_alternatives pp USING catalog.places p
				WHERE p.id = $1 AND pp.city_id = p.city_id AND pp.slug = p.slug AND pp.place_id <> p.id
				RETURNING pp.city_id, pp.place_id, pp.position)
			INSERT INTO catalog.place_alternatives (city_id, place_id, alternative_id, position)
			SELECT city_id, place_id, $1, position FROM resolved
			ON CONFLICT (place_id, alternative_id) DO NOTHING`, []any{placeID}},
	})
}

// placeType devolve o id do tipo do passeio, criando o tipo se o nome for novo. Os tipos se
// distinguem pelo slug do nome (português primeiro). rename=true troca o nome de um tipo que já
// existe, e isso vale para todos os passeios dele. Sem nome, devolve nil.
func placeType(ctx context.Context, tx pgx.Tx, kind domain.Text, rename bool) (*string, error) {
	label := ""
	for _, l := range []string{domain.PT, domain.EN, domain.ES} {
		if kind[l] != "" {
			label = kind[l]
			break
		}
	}
	slug := domain.Slug(label)
	if slug == "" {
		return nil, nil
	}
	var id string
	err := tx.QueryRow(ctx, `INSERT INTO catalog.place_types AS t (slug, name) VALUES ($1, $2)
		ON CONFLICT (slug) DO UPDATE SET name = CASE WHEN $3 THEN excluded.name ELSE t.name END
		RETURNING id::text`, slug, kind, rename).Scan(&id)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

// neighborhood devolve o id do bairro da cidade, criando se for novo. Sem nome, devolve nil.
func neighborhood(ctx context.Context, tx pgx.Tx, cityID, name string) (*string, error) {
	if name == "" {
		return nil, nil
	}
	var id string
	err := tx.QueryRow(ctx, `INSERT INTO catalog.neighborhoods (city_id, name) VALUES ($1, $2)
		ON CONFLICT (city_id, name) DO UPDATE SET name = excluded.name
		RETURNING id::text`, cityID, name).Scan(&id)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

// saveOutline preenche a cidade em rascunho com o que a carga escreveu. A cidade já revisada fica
// como está, e o resumo só entra se ainda não houver um.
func saveOutline(ctx context.Context, tx pgx.Tx, cityID string, tagline domain.Text, climate []domain.MonthClimate, model string) error {
	tag, err := tx.Exec(ctx, `UPDATE catalog.cities SET tagline = CASE WHEN tagline = '{}' THEN $2::jsonb ELSE tagline END,
			updated_at = now()
		WHERE id = $1 AND status = 'draft'`, cityID, tagline)
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	return run(ctx, tx, []statement{
		{`DELETE FROM catalog.city_climate WHERE city_id = $1`, []any{cityID}},
		{`INSERT INTO catalog.city_climate (city_id, month, temp_min_c, temp_max_c, rain, summary)
			SELECT DISTINCT ON (m.month) $1::uuid, m.month, m.temp_min_c, m.temp_max_c, m.rain, coalesce(m.text, '{}')
			FROM jsonb_to_recordset(CASE WHEN jsonb_typeof($2::jsonb) = 'array' THEN $2::jsonb ELSE '[]'::jsonb END)
				AS m (month smallint, temp_min_c smallint, temp_max_c smallint, rain text, text jsonb)
			ORDER BY m.month`, []any{cityID, climate}},
		{`INSERT INTO catalog.city_field_sources (city_id, field, source, confidence) VALUES ($1, 'climate', $2, 'medium')
			ON CONFLICT (city_id, field) DO UPDATE SET source = excluded.source, confidence = excluded.confidence`,
			[]any{cityID, model}},
	})
}
