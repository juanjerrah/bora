package wiring

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"bora/services/api/internal/platform/authn"
	"bora/services/api/internal/platform/config"
	"bora/services/api/internal/platform/events"
	"bora/services/api/internal/platform/module"
)

// Baralho e roteiro juntos, com os módulos ligados como na API. Roda com `make test-integration`,
// num banco temporário apagado no fim.

type env struct {
	t    *testing.T
	db   *pgxpool.Pool
	h    http.Handler
	mods []module.Module
}

// tokens aceita o id da conta como token; "anon:" marca a conta anônima e "admin:", quem cuida do painel.
type tokens struct{}

func (tokens) VerifyAccess(token string) (authn.Principal, error) {
	id, anon := strings.CutPrefix(token, "anon:")
	id, admin := strings.CutPrefix(id, "admin:")
	return authn.Principal{UserID: id, Anonymous: anon, Admin: admin}, nil
}

func setup(t *testing.T) *env {
	t.Helper()
	dbURL := os.Getenv("BORA_TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("defina BORA_TEST_DATABASE_URL (make test-integration)")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	name := "bora_test_" + hex.EncodeToString(b)
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.Database = name
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Close()
		if _, err := admin.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)"); err != nil {
			t.Errorf("apagar %s: %v", name, err)
		}
		admin.Close()
	})
	const root = "../../../internal/"
	files := []string{root + "platform/migrations/00001_extensions.sql"}
	for _, m := range []string{"identity", "catalog", "discover", "itinerary", "media", "reviews", "rewards"} {
		found, _ := filepath.Glob(root + "modules/" + m + "/migrations/*.sql")
		slices.Sort(found)
		files = append(files, found...)
	}
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		up, _, _ := strings.Cut(string(raw), "-- +goose Down")
		if _, err := db.Exec(ctx, up); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
	}
	mods, _ := Modules(module.Deps{Log: slog.New(slog.DiscardHandler), DB: db}, config.Config{})
	mux := http.NewServeMux()
	Routes(mux, mods)
	return &env{t: t, db: db, mods: mods, h: authn.Middleware(tokens{})(mux)}
}

func (e *env) scan(sql string, args ...any) string {
	e.t.Helper()
	var s string
	if err := e.db.QueryRow(context.Background(), sql, args...).Scan(&s); err != nil {
		e.t.Fatalf("%s: %v", sql, err)
	}
	return s
}

func (e *env) user(interests ...string) string {
	return e.scan(`WITH u AS (INSERT INTO identity.users (anonymous) VALUES (true) RETURNING id),
			i AS (INSERT INTO identity.user_interests (user_id, category_code, position)
				SELECT u.id, c.code, c.n FROM u, unnest($1::text[]) WITH ORDINALITY AS c (code, n))
		SELECT id::text FROM u`, append([]string{}, interests...))
}

func (e *env) place(city, slug string, popularity int, bestTime string, categories ...string) string {
	return e.scan(`WITH p AS (INSERT INTO catalog.places (city_id, slug, status, name, geo, duration_min, duration_max,
				best_time, popularity)
			VALUES ($1, $2, 'approved', jsonb_build_object('pt-BR', $2::text, 'en-US', $2::text || ' en'),
				ST_MakePoint(-43.2, -22.9)::geography, 60, 120, $4, $5) RETURNING id),
			c AS (INSERT INTO catalog.place_categories (place_id, category_code, position)
				SELECT p.id, c.code, c.n FROM p, unnest($3::text[]) WITH ORDINALITY AS c (code, n)),
			m AS (INSERT INTO catalog.place_season_months (place_id, month) SELECT id, 1 FROM p)
		SELECT id::text FROM p`,
		city, slug, categories, bestTime, popularity)
}

func (e *env) do(method, path, token string, body any, status int, out any) {
	e.t.Helper()
	raw, ok := body.([]byte)
	if !ok {
		raw, _ = json.Marshal(body)
	}
	req := httptest.NewRequest(method, "/v1"+path, bytes.NewReader(raw))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	if rec.Code != status {
		e.t.Fatalf("%s %s: %d, quero %d: %s", method, path, rec.Code, status, rec.Body)
	}
	if out != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), out); err != nil {
			e.t.Fatalf("%s %s: %v", method, path, err)
		}
	}
}

// deck resume o baralho: "total/vistos/roteiro/pulados: nomes".
func (e *env) deck(city, token string) string {
	e.t.Helper()
	var d struct {
		Total, Seen, Added, Skipped int
		Places                      []struct{ Name string }
	}
	e.do("GET", "/discover/decks/"+city+"?lang=pt-BR", token, nil, 200, &d)
	names := []string{}
	for _, p := range d.Places {
		names = append(names, p.Name)
	}
	return fmt.Sprintf("%d/%d/%d/%d: %s", d.Total, d.Seen, d.Added, d.Skipped, strings.Join(names, " "))
}

type itineraryBody struct {
	Days        int
	Destination struct{ Name string }
	Items       []struct {
		Day    *int
		Period *string
		Place  struct{ Name string }
	}
}

func (it itineraryBody) String() string {
	out := fmt.Sprintf("%s %dd:", it.Destination.Name, it.Days)
	for _, i := range it.Items {
		out += " " + i.Place.Name
		if i.Day != nil {
			out += fmt.Sprintf("@%d/%s", *i.Day, *i.Period)
		}
	}
	return out
}

func (e *env) itinerary(city, token string) string {
	e.t.Helper()
	var it itineraryBody
	e.do("GET", "/itinerary/itineraries/"+city+"?lang=pt-BR", token, nil, 200, &it)
	return it.String()
}

func (e *env) want(got, want string) {
	e.t.Helper()
	if got != want {
		e.t.Errorf("\ntenho %s\nquero %s", got, want)
	}
}

func TestBaralhoERoteiro(t *testing.T) {
	e := setup(t)
	city := e.scan(`UPDATE catalog.cities SET status = 'approved' WHERE slug = 'rio-de-janeiro' RETURNING id::text`)
	cristo := e.place(city, "cristo", 98, "early_morning", "viewpoints", "history")
	ipanema := e.place(city, "ipanema", 92, "sunset", "beaches")
	museu := e.place(city, "museu", 70, "any", "museums", "history")
	const nobody = "00000000-0000-0000-0000-0000000000ff"
	swipe := func(place, token, decision string) {
		e.t.Helper()
		e.do("PUT", "/discover/swipes/"+place, token, map[string]string{"decision": decision}, 204, nil)
	}

	t.Run("ordem, decisões e desfazer", func(t *testing.T) {
		e.t = t
		ana := e.user("museums", "history", "food")
		e.want(e.deck(city, ana), "3/0/0/0: museu cristo ipanema")
		e.want(e.deck(city, e.user()), "3/0/0/0: cristo ipanema museu")

		swipe(museu, ana, "add")
		swipe(museu, ana, "add") // repetir não duplica
		swipe(cristo, ana, "skip")
		e.want(e.deck(city, ana), "3/2/1/1: ipanema")
		e.want(e.itinerary(city, ana), "Rio de Janeiro 1d: museu")
		var d struct{ Decision *string }
		for place, want := range map[string]string{museu: "add", cristo: "skip", ipanema: ""} {
			e.do("GET", "/discover/swipes/"+place, ana, nil, 200, &d)
			if (d.Decision == nil) != (want == "") || d.Decision != nil && *d.Decision != want {
				t.Errorf("%s: %v, quero %q", place, d.Decision, want)
			}
		}

		e.do("DELETE", "/discover/swipes/"+museu, ana, nil, 204, nil)
		e.do("DELETE", "/discover/swipes/"+museu, ana, nil, 204, nil)
		e.want(e.deck(city, ana), "3/1/0/1: museu ipanema")
		e.want(e.itinerary(city, ana), "Rio de Janeiro 1d:")

		swipe(museu, ana, "add")
		e.do("POST", "/discover/decks/"+city+"/restart", ana, nil, 204, nil)
		e.want(e.deck(city, ana), "3/1/1/0: cristo ipanema")
		// Sem nada no roteiro, recomeçar também traz todos.
		e.do("DELETE", "/discover/swipes/"+museu, ana, nil, 204, nil)
		swipe(cristo, ana, "skip")
		e.do("POST", "/discover/decks/"+city+"/restart", ana, nil, 204, nil)
		e.want(e.deck(city, ana), "3/0/0/0: museu cristo ipanema")
	})

	t.Run("dias, períodos e lista", func(t *testing.T) {
		e.t = t
		ana := e.user()
		base := "/itinerary/itineraries/" + city
		e.do("GET", base, ana, nil, 404, nil)
		for _, p := range []string{cristo, ipanema, museu} {
			swipe(p, ana, "add")
		}
		var it itineraryBody
		e.do("PUT", base+"/items/"+ipanema+"?lang=pt-BR", ana, map[string]any{"day": 1}, 200, &it)
		e.want(it.String(), "Rio de Janeiro 1d: cristo museu ipanema@1/sunset")
		e.do("PUT", base+"/items/"+cristo+"?lang=pt-BR", ana, map[string]any{"day": 1, "index": 1}, 200, &it)
		e.want(it.String(), "Rio de Janeiro 1d: museu ipanema@1/sunset cristo@1/sunset")
		e.do("PUT", base+"/items/"+museu+"?lang=pt-BR", ana, map[string]any{"day": 2, "period": "night"}, 200, &it)
		e.want(e.itinerary(city, ana), "Rio de Janeiro 2d: ipanema@1/sunset cristo@1/sunset museu@2/night")
		e.do("DELETE", base+"/days/1?lang=pt-BR", ana, nil, 200, &it)
		e.want(it.String(), "Rio de Janeiro 1d: ipanema cristo museu@1/night")
		e.do("POST", base+"/days?lang=pt-BR", ana, nil, 200, &it)
		if it.Days != 2 {
			t.Errorf("%d dias", it.Days)
		}

		var list struct {
			Itineraries []struct {
				Days             int
				PlacesCount      int `json:"places_count"`
				UnscheduledCount int `json:"unscheduled_count"`
			}
		}
		e.do("GET", "/itinerary/itineraries", ana, nil, 200, &list)
		if len(list.Itineraries) != 1 || list.Itineraries[0].PlacesCount != 3 || list.Itineraries[0].UnscheduledCount != 2 {
			t.Errorf("%+v", list)
		}
		// Tirado do roteiro, o passeio conta como pulado; a lista vazia some.
		for _, p := range []string{cristo, ipanema, museu} {
			e.do("DELETE", base+"/items/"+p, ana, nil, 200, nil)
		}
		e.want(e.deck(city, ana), "3/3/0/3: ")
		e.do("GET", "/itinerary/itineraries", ana, nil, 200, &list)
		if len(list.Itineraries) != 0 {
			t.Errorf("%+v", list)
		}

		for _, bad := range []map[string]any{{"day": 0}, {"day": 9}, {"day": 1, "period": "lunch"}} {
			swipe(cristo, ana, "add")
			e.do("PUT", base+"/items/"+cristo, ana, bad, 400, nil)
		}
		e.do("PUT", base+"/items/"+nobody, ana, map[string]any{"day": 1}, 404, nil)
		e.do("DELETE", base+"/days/7", ana, nil, 404, nil)
	})

	t.Run("quem pode o quê", func(t *testing.T) {
		e.t = t
		anon := "anon:" + e.user()
		swipe(cristo, anon, "add")
		e.want(e.deck(city, anon), "3/1/1/0: ipanema museu")
		e.do("GET", "/itinerary/itineraries", anon, nil, 403, nil)
		e.do("GET", "/itinerary/itineraries/"+city, anon, nil, 403, nil)
		e.do("GET", "/discover/decks/"+city, "", nil, 401, nil)
		e.do("GET", "/discover/decks/"+nobody, anon, nil, 404, nil)
		e.do("GET", "/discover/decks/rio", anon, nil, 404, nil)
		e.do("PUT", "/discover/swipes/"+nobody, anon, map[string]string{"decision": "add"}, 404, nil)
		e.do("PUT", "/discover/swipes/"+cristo, anon, map[string]string{"decision": "maybe"}, 400, nil)
	})

	t.Run("a conta anônima se une à conta", func(t *testing.T) {
		e.t = t
		ana, anon := e.user(), e.user()
		other := e.scan(`UPDATE catalog.cities SET status = 'approved' WHERE slug = 'paris' RETURNING id::text`)
		louvre := e.place(other, "louvre", 99, "morning", "museums")
		swipe(cristo, ana, "add")
		e.do("PUT", "/itinerary/itineraries/"+city+"/items/"+cristo, ana, map[string]any{"day": 2 - 1}, 200, nil)
		swipe(cristo, "anon:"+anon, "add")
		swipe(museu, "anon:"+anon, "add")
		swipe(ipanema, "anon:"+anon, "skip")
		swipe(louvre, "anon:"+anon, "add")

		payload, _ := json.Marshal(map[string]string{"from_user_id": anon, "to_user_id": ana})
		for range 2 { // a entrega é "pelo menos uma vez"
			handled := 0
			for _, m := range e.mods {
				sub, ok := m.(module.Subscriber)
				if !ok {
					continue
				}
				for _, s := range sub.Subscriptions() {
					if slices.Contains(s.Events, "identity.anonymous_merged.v1") {
						handled++
						if err := s.Handle(context.Background(), events.Envelope{Payload: payload}); err != nil {
							t.Fatal(err)
						}
					}
				}
			}
			if handled != 2 {
				t.Fatalf("%d filas consomem a união, quero 2", handled)
			}
		}
		e.want(e.itinerary(city, ana), "Rio de Janeiro 1d: cristo@1/morning museu")
		e.want(e.itinerary(other, ana), "Paris 1d: louvre")
		e.want(e.deck(city, ana), "3/3/2/1: ")
		e.want(e.deck(city, "anon:"+anon), "3/0/0/0: cristo ipanema museu")
	})

	t.Run("swipes ao mesmo tempo não se perdem", func(t *testing.T) {
		e.t = t
		ana := e.user()
		var wg sync.WaitGroup
		for _, p := range []string{cristo, ipanema, museu} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				req := httptest.NewRequest("PUT", "/v1/discover/swipes/"+p, strings.NewReader(`{"decision":"add"}`))
				req.Header.Set("Authorization", "Bearer "+ana)
				rec := httptest.NewRecorder()
				e.h.ServeHTTP(rec, req)
				if rec.Code != 204 {
					t.Errorf("%d: %s", rec.Code, rec.Body)
				}
			}()
		}
		wg.Wait()
		e.want(e.deck(city, ana), "3/3/3/0: ")
	})

	t.Run("passeio fora do ar some do baralho e fica no roteiro", func(t *testing.T) {
		e.t = t
		ana := e.user()
		swipe(ipanema, ana, "add")
		if _, err := e.db.Exec(context.Background(), `UPDATE catalog.places SET status = 'rejected' WHERE id = $1`, ipanema); err != nil {
			t.Fatal(err)
		}
		e.want(e.deck(city, ana), "2/0/1/0: cristo museu")
		e.want(e.itinerary(city, ana), "Rio de Janeiro 1d: ipanema")
	})
}

type analysisBody struct {
	Items []struct {
		Place          struct{ Name string }
		Status, Reason string
		ReasonText     string `json:"reason_text"`
		SuggestedMonth *int   `json:"suggested_month"`
		Alternative    *struct{ Name string }
	}
	Capacity struct {
		DaysNeeded int `json:"days_needed"`
		FreeDays   int `json:"free_days"`
	}
	Suggestions []struct{ Name string }
}

// analysis resume a análise: "precisa/sobra nome=status:motivo(texto)→mês|troca ... + sugestões".
func (e *env) analysis(city, token, query string) string {
	e.t.Helper()
	var a analysisBody
	e.do("GET", "/refine/itineraries/"+city+"?lang=pt-BR&"+query, token, nil, 200, &a)
	out := fmt.Sprintf("%d/%d", a.Capacity.DaysNeeded, a.Capacity.FreeDays)
	for _, i := range a.Items {
		out += fmt.Sprintf(" %s=%s:%s", i.Place.Name, i.Status, i.Reason)
		if i.ReasonText != "" {
			out += "(" + i.ReasonText + ")"
		}
		if i.SuggestedMonth != nil {
			out += fmt.Sprintf("→%d", *i.SuggestedMonth)
		}
		if i.Alternative != nil {
			out += "|" + i.Alternative.Name
		}
	}
	out += " +"
	for _, p := range a.Suggestions {
		out += " " + p.Name
	}
	return out
}

func TestRefinar(t *testing.T) {
	e := setup(t)
	city := e.scan(`UPDATE catalog.cities SET status = 'approved' WHERE slug = 'santiago' RETURNING id::text`)
	exec := func(sql string, args ...any) {
		e.t.Helper()
		if _, err := e.db.Exec(context.Background(), sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	fullDay := func(id string) { exec(`UPDATE catalog.places SET full_day = true WHERE id = $1`, id) }
	months := func(id string, list ...int) {
		exec(`DELETE FROM catalog.place_season_months WHERE place_id = $1`, id)
		exec(`INSERT INTO catalog.place_season_months (place_id, month) SELECT $1, unnest($2::int[])`, id, list)
	}
	allYear := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	neve := e.place(city, "neve", 90, "morning", "adventure")
	fullDay(neve)
	months(neve, 6, 7, 8, 9)
	// A trilha ainda não existe: a alternativa fica pendente, como na carga.
	exec(`INSERT INTO catalog.place_pending_alternatives (city_id, place_id, slug, position)
		SELECT city_id, id, 'trilha', 1 FROM catalog.places WHERE id = $1`, neve)
	trilha := e.place(city, "trilha", 60, "morning", "nature")
	fullDay(trilha)
	months(trilha, 11, 12, 1, 2, 3)
	vinicola := e.place(city, "vinicola", 80, "afternoon", "food")
	months(vinicola, allYear...)
	exec(`INSERT INTO catalog.place_period_fit (place_id, period, fit, reason) VALUES
		($1, 'full_day', 'adjust', '{"pt-BR": "meio dia"}'),
		($1, 'night', 'no', '{"pt-BR": "fecha cedo", "en-US": "closes early"}')`, vinicola)
	mercado := e.place(city, "mercado", 70, "midday", "food")
	months(mercado, allYear...)
	paris := e.scan(`SELECT id::text FROM catalog.cities WHERE slug = 'paris'`)
	louvre := e.place(paris, "louvre", 99, "morning", "museums")

	ana := e.user()
	const january, july = "month=1&days=3&free_time=full_day", "month=7&days=3&free_time=full_day"
	base, trip := "/refine/itineraries/"+city, "/itinerary/itineraries/"+city+"/trip"
	e.do("GET", base+"?"+january, ana, nil, 404, nil) // nada a refinar ainda
	e.do("PUT", trip, ana, map[string]any{"month": 1, "days": 3, "free_time": "full_day"}, 404, nil)
	for _, p := range []string{neve, vinicola} {
		e.do("PUT", "/discover/swipes/"+p, ana, map[string]string{"decision": "add"}, 204, nil)
	}
	e.do("PUT", "/itinerary/itineraries/"+city+"/items/"+neve, ana, map[string]any{"day": 1}, 200, nil)

	e.want(e.analysis(city, ana, january), "1/2 vinicola=fits:good_fit(meio dia) neve=no:out_of_season→7|trilha + trilha mercado")
	e.want(e.analysis(city, ana, july), "2/1 vinicola=fits:good_fit(meio dia) neve=fits:takes_full_day + mercado")
	e.want(e.analysis(city, ana, "month=7&days=1&free_time=night"),
		"0/1 vinicola=no:poor_period(fecha cedo) neve=no:needs_full_day + mercado")
	// As mudanças ainda não aplicadas entram na conta, sem repetir nem trazer passeio de outra cidade.
	e.want(e.analysis(city, ana, january+"&remove="+neve+"&add="+trilha+"&add="+vinicola+"&add="+louvre),
		"2/1 vinicola=fits:good_fit(meio dia) trilha=fits:takes_full_day + mercado")
	// O que a pessoa pulou no baralho fica por último.
	e.do("PUT", "/discover/swipes/"+trilha, ana, map[string]string{"decision": "skip"}, 204, nil)
	e.want(e.analysis(city, ana, january), "1/2 vinicola=fits:good_fit(meio dia) neve=no:out_of_season→7|trilha + mercado trilha")

	var it struct {
		itineraryBody
		Month    *int
		FreeTime *string `json:"free_time"`
	}
	get := func() string {
		e.t.Helper()
		e.do("GET", "/itinerary/itineraries/"+city+"?lang=pt-BR", ana, nil, 200, &it)
		if it.Month == nil || it.FreeTime == nil {
			return it.String() + " sem viagem"
		}
		return fmt.Sprintf("%s mês %d %s", it, *it.Month, *it.FreeTime)
	}
	e.want(get(), "Santiago 1d: vinicola neve@1/morning sem viagem")
	body := map[string]any{"month": 1, "days": 3, "free_time": "full_day", "changes": []map[string]string{
		{"remove": neve, "add": trilha}, {"add": mercado},
	}}
	for range 2 { // repetir o envio não muda nada
		e.do("PUT", trip, ana, body, 200, nil)
		e.want(get(), "Santiago 3d: vinicola trilha@1/morning mercado mês 1 full_day")
	}
	// Mexer no roteiro depois não apaga a viagem.
	e.do("PUT", "/itinerary/itineraries/"+city+"/items/"+trilha, ana, map[string]any{"day": 3}, 200, nil)
	e.want(get(), "Santiago 3d: vinicola mercado trilha@3/morning mês 1 full_day")
	e.do("PUT", trip, ana, map[string]any{"month": 2, "days": 1, "free_time": "morning", "changes": []any{}}, 200, nil)
	e.want(get(), "Santiago 1d: vinicola mercado trilha mês 2 morning")

	for _, q := range []string{"", "month=13&days=3&free_time=full_day", "month=1&days=15&free_time=full_day", "month=1&days=3&free_time=sunset", "month=x&days=3&free_time=night"} {
		e.do("GET", base+"?"+q, ana, nil, 400, nil)
	}
	for _, bad := range []map[string]any{
		{"month": 0, "days": 3, "free_time": "full_day"},
		{"month": 1, "days": 3, "free_time": "full_day", "changes": []map[string]string{{"add": louvre}}},
		{"month": 1, "days": 3, "free_time": "full_day", "changes": []map[string]string{{"remove": "neve"}}},
	} {
		e.do("PUT", trip, ana, bad, 400, nil)
	}
	e.want(get(), "Santiago 1d: vinicola mercado trilha mês 2 morning")
	e.do("GET", base+"?"+january, "anon:"+ana, nil, 403, nil)
	e.do("PUT", trip, "anon:"+ana, body, 403, nil)
	e.do("GET", base+"?"+january, "", nil, 401, nil)
	e.do("GET", "/refine/itineraries/santiago?"+january, ana, nil, 404, nil)

	// Montar os dias: a análise traz os dias montados, e gravar a viagem com eles os aplica.
	var a struct {
		Plan []struct {
			PlaceID string `json:"place_id"`
			Day     int
			Period  string
		}
	}
	e.do("GET", base+"?"+january, ana, nil, 200, &a)
	names := map[string]string{neve: "neve", trilha: "trilha", vinicola: "vinicola", mercado: "mercado"}
	var plan []string
	for _, s := range a.Plan {
		plan = append(plan, fmt.Sprintf("%s@%d/%s", names[s.PlaceID], s.Day, s.Period))
	}
	e.want(strings.Join(plan, " "), "trilha@1/morning vinicola@2/afternoon mercado@2/afternoon")
	stop := func(id string, day int, period string) map[string]any {
		return map[string]any{"place_id": id, "day": day, "period": period}
	}
	e.do("PUT", trip, ana, map[string]any{"month": 1, "days": 2, "free_time": "full_day", "changes": []any{},
		"plan": []any{stop(trilha, 1, "morning"), stop(mercado, 2, "afternoon"), stop(vinicola, 2, "morning")}}, 200, nil)
	// Período que andaria para trás fica com o do anterior.
	e.want(get(), "Santiago 2d: trilha@1/morning mercado@2/afternoon vinicola@2/afternoon mês 1 full_day")
	// Ver no mapa grava só os dias; quem fica fora do plano vai para "Ainda sem dia".
	arrange := "/itinerary/itineraries/" + city + "/plan"
	e.do("PUT", arrange, ana, map[string]any{"plan": []any{stop(vinicola, 1, "night")}}, 200, nil)
	e.want(get(), "Santiago 2d: vinicola@1/night trilha mercado mês 1 full_day")
	for _, bad := range []map[string]any{
		{},
		{"plan": []any{stop(louvre, 1, "morning")}},
		{"plan": []any{stop(vinicola, 3, "morning")}},
		{"plan": []any{stop(vinicola, 1, "noon")}},
		{"plan": []any{stop("vinicola", 1, "morning")}},
	} {
		e.do("PUT", arrange, ana, bad, 400, nil)
	}
	e.want(get(), "Santiago 2d: vinicola@1/night trilha mercado mês 1 full_day")
	e.do("PUT", arrange, "anon:"+ana, map[string]any{"plan": []any{}}, 403, nil)
}

func TestBaralhoSobDemanda(t *testing.T) {
	e := setup(t)
	mods, _ := Modules(module.Deps{Log: slog.New(slog.DiscardHandler), DB: e.db},
		config.Config{Catalog: config.Catalog{AnthropicAPIKey: "x", CitiesPerDay: 1}})
	mux := http.NewServeMux()
	Routes(mux, mods)
	e.h = authn.Middleware(tokens{})(mux)
	if _, err := e.db.Exec(context.Background(), `UPDATE catalog.cities SET on_demand = true WHERE slug IN ('paris', 'londres')`); err != nil {
		t.Fatal(err)
	}
	city := func(slug string) string { return e.scan(`SELECT id::text FROM catalog.cities WHERE slug = $1`, slug) }
	paris, londres, rio := city("paris"), city("londres"), city("rio-de-janeiro")
	token := "anon:" + e.user()
	type deck struct {
		Total   int
		Places  []any
		Loading *struct{ Status, Stage string }
	}
	var d deck
	e.do("GET", "/discover/decks/"+paris, token, nil, 200, &d)
	if d.Loading == nil || d.Loading.Status != "idle" || d.Places == nil {
		t.Fatalf("cidade que pode ser carregada: %+v", d)
	}
	e.do("POST", "/discover/decks/"+paris+"/load", "", nil, 401, nil)
	e.do("POST", "/discover/decks/"+paris+"/load", token, nil, 204, nil)
	e.do("POST", "/discover/decks/"+paris+"/load", token, nil, 204, nil)
	e.do("POST", "/discover/decks/"+londres+"/load", token, nil, 429, nil)
	e.do("POST", "/discover/decks/"+rio+"/load", token, nil, 404, nil)
	e.do("GET", "/discover/decks/"+rio, token, nil, 404, nil)

	// O primeiro passeio publicado já aparece, com o resto a caminho.
	e.place(paris, "louvre", 90, "morning", "museums")
	if _, err := e.db.Exec(context.Background(), `UPDATE catalog.cities SET status = 'approved' WHERE id = $1`, paris); err != nil {
		t.Fatal(err)
	}
	d = deck{}
	e.do("GET", "/discover/decks/"+paris, token, nil, 200, &d)
	if d.Total != 1 || len(d.Places) != 1 || d.Loading == nil || d.Loading.Status != "running" || d.Loading.Stage != "searching" {
		t.Fatalf("primeiros passeios: %+v", d)
	}
	if _, err := e.db.Exec(context.Background(), `UPDATE catalog.ingest_jobs SET status = 'done'`); err != nil {
		t.Fatal(err)
	}
	d = deck{}
	e.do("GET", "/discover/decks/"+paris, token, nil, 200, &d)
	if d.Total != 1 || d.Loading != nil {
		t.Fatalf("carga pronta: %+v", d)
	}
}
