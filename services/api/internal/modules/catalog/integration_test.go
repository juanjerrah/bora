package catalog

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"bora/services/api/internal/modules/catalog/internal/app"
	"bora/services/api/internal/modules/catalog/internal/domain"
	"bora/services/api/internal/modules/catalog/internal/generate"
	"bora/services/api/internal/modules/catalog/internal/sources"
	"bora/services/api/internal/platform/authn"
	"bora/services/api/internal/platform/config"
	"bora/services/api/internal/platform/events"
	"bora/services/api/internal/platform/module"
)

// Estes testes rodam com `make test-integration`, num banco temporário apagado no fim.

const reviewer = "00000000-0000-0000-0000-00000000000a"

type env struct {
	t     *testing.T
	db    *pgxpool.Pool
	m     *Module
	h     http.Handler
	facts *fakeFacts
	maps  app.Maps // nil: sem a chave do Google
}

// fakeFacts substitui Wikipedia e bancos de fotos.
type fakeFacts struct {
	photoErr error
	without  []string // passeios sem foto livre
}

func (f *fakeFacts) Articles(_ context.Context, titles []string) (map[string]sources.Article, error) {
	out := map[string]sources.Article{}
	for i, t := range titles {
		out[t] = sources.Article{Title: t, WikidataID: "Q1", Extract: "Fatos.", GeoSource: "wikipedia",
			Geo: &domain.Point{Lat: -22.95 + float64(i)/100, Lng: -43.2}}
	}
	return out, nil
}

func (f *fakeFacts) Photos(_ context.Context, q sources.PhotoQuery) ([]domain.Photo, error) {
	if slices.Contains(f.without, q.Name) {
		return nil, nil
	}
	var out []domain.Photo
	for _, n := range []string{"1", "2", "3"} {
		out = append(out, domain.Photo{URL: "https://f/" + q.Name + n, ThumbURL: "https://f/t" + n, PageURL: "https://f",
			Width: 10, Height: 10, Source: "wikimedia", Author: "Ana", License: "CC BY 4.0", CreditRequired: true})
	}
	return out, f.photoErr
}

type fakeVerifier struct{}

func (fakeVerifier) VerifyAccess(token string) (authn.Principal, error) {
	return authn.Principal{UserID: reviewer, Admin: token == "admin"}, nil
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
	files, _ := filepath.Glob("migrations/*.sql")
	slices.Sort(files)
	for _, f := range append([]string{"../../platform/migrations/00001_extensions.sql"}, files...) {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		up, _, _ := strings.Cut(string(raw), "-- +goose Down")
		if _, err := db.Exec(ctx, up); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
	}
	e := &env{t: t, db: db, facts: &fakeFacts{}}
	e.configure(config.Catalog{})
	return e
}

// configure liga o módulo com outra configuração, no mesmo banco.
func (e *env) configure(cfg config.Catalog) {
	e.m = New(module.Deps{Log: slog.New(slog.DiscardHandler), DB: e.db}, cfg)
	mux := http.NewServeMux()
	e.m.RegisterRoutes(mux)
	e.h = authn.Middleware(fakeVerifier{})(mux)
}

func (e *env) do(method, path, token string, body any, status int, out any) {
	e.t.Helper()
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(method, "/v1/catalog"+path, bytes.NewReader(raw))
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

func (e *env) id(slug string) string {
	e.t.Helper()
	var id string
	if err := e.db.QueryRow(context.Background(), `SELECT id::text FROM catalog.destination_rows WHERE slug = $1`, slug).Scan(&id); err != nil {
		e.t.Fatal(slug, err)
	}
	return id
}

func (e *env) ingest(gen generate.Generator) *app.Ingest {
	in := &app.Ingest{Generator: gen, Facts: e.facts, Maps: e.maps}
	in.Curator, _ = gen.(generate.Curator)
	return in
}

// work faz o papel do worker: entrega os eventos do outbox às filas até não sobrar nenhum.
// Cada evento é entregue duas vezes, porque a fila promete "pelo menos uma vez".
func (e *env) work(gen generate.Generator) {
	e.t.Helper()
	ctx := context.Background()
	for range 50 {
		rows, err := e.db.Query(ctx, `UPDATE catalog.outbox SET published_at = now()
			WHERE published_at IS NULL AND name LIKE '%task_queued%' RETURNING name, payload`)
		if err != nil {
			e.t.Fatal(err)
		}
		var batch []events.Envelope
		for rows.Next() {
			var ev events.Envelope
			if err := rows.Scan(&ev.Name, &ev.Payload); err != nil {
				e.t.Fatal(err)
			}
			batch = append(batch, ev)
		}
		if rows.Err() != nil {
			e.t.Fatal(rows.Err())
		}
		if len(batch) == 0 {
			return
		}
		for _, ev := range batch {
			for _, s := range e.m.subscriptions(e.ingest(gen)) {
				if !slices.Contains(s.Events, ev.Name) {
					continue
				}
				for tries := 0; s.Handle(ctx, ev) != nil; tries++ {
					if tries > 5 {
						e.t.Fatal("a tarefa nunca desiste")
					}
				}
				if err := s.Handle(ctx, ev); err != nil {
					e.t.Fatal("repetir uma tarefa pronta não pode falhar:", err)
				}
			}
		}
	}
	e.t.Fatal("a carga não termina")
}

type adminCity struct {
	Name       map[string]string `json:"name"`
	Tagline    map[string]string `json:"tagline"`
	Popularity int               `json:"popularity"`
	Country    *int              `json:"country_rank"`
	World      *int              `json:"world_rank"`
	Status     string            `json:"status"`
	UpdatedAt  string            `json:"updated_at"`
	Drafts     int               `json:"drafts"`
	LastJob    *struct {
		Status string   `json:"status"`
		Total  int      `json:"tasks_total"`
		Failed int      `json:"tasks_failed"`
		Errors []string `json:"errors"`
	} `json:"last_job"`
}

type list struct {
	Total        int              `json:"total"`
	Places       []map[string]any `json:"places"`
	Destinations []struct {
		Name, Kind string
	} `json:"destinations"`
}

func names(l list) string {
	var out []string
	for _, d := range l.Destinations {
		out = append(out, d.Kind+":"+d.Name)
	}
	return strings.Join(out, " ")
}

func (e *env) events(name string) int {
	var n int
	_ = e.db.QueryRow(context.Background(), `SELECT count(*) FROM catalog.outbox WHERE name = $1`, name).Scan(&n)
	return n
}

func TestCargaRevisaoELeitura(t *testing.T) {
	e := setup(t)
	rio := e.id("rio-de-janeiro")
	city := "/admin/destinations/" + rio

	// Só administrador entra no painel.
	e.do("GET", "/admin/destinations", "", nil, 401, nil)
	e.do("POST", city+"/ingest", "pessoa", map[string]int{"places": 10}, 403, nil)

	e.do("POST", city+"/ingest", "admin", map[string]int{"places": 4}, 400, nil)
	e.do("POST", city+"/ingest", "admin", map[string]int{"places": 10}, 202, nil)
	e.do("POST", city+"/ingest", "admin", map[string]int{"places": 10}, 409, nil)
	e.work(generate.Sample{})
	var c adminCity
	e.do("GET", city, "admin", nil, 200, &c)
	if c.LastJob == nil || c.LastJob.Status != "done" || c.Drafts != 6 || c.LastJob.Total != 8 || c.Tagline["en-US"] != "Beach and city" {
		t.Fatalf("carga: %+v %+v", c, c.LastJob)
	}

	// Rascunho não aparece no app.
	var l list
	e.do("GET", "/search?q=rio&lang=pt-BR", "", nil, 200, &l)
	if len(l.Destinations) != 0 {
		t.Fatal("cidade em rascunho na busca:", names(l))
	}
	e.do("GET", "/admin/places?destination="+rio+"&status=draft", "admin", nil, 200, &l)
	if l.Total != 6 || len(l.Places[0]["photos"].([]any)) != 3 {
		t.Fatalf("fila de revisão: %d %v", l.Total, l.Places[0])
	}
	first, second := l.Places[0], l.Places[1]
	firstID, secondID := first["id"].(string), second["id"].(string)
	e.do("GET", "/places/"+firstID, "", nil, 404, nil)

	// Editar marca curadoria, e quem salva por cima de outra edição recebe conflito.
	first["neighborhood"] = "Alto do Corcovado"
	first["duration_max"] = 200
	var saved map[string]any
	e.do("PUT", "/admin/places/"+firstID, "admin", first, 200, &saved)
	src := saved["sources"].(map[string]any)
	if src["duration"].(map[string]any)["source"] != "curadoria" || src["best_time"].(map[string]any)["source"] != "amostra" {
		t.Fatalf("fontes: %v", src)
	}
	e.do("PUT", "/admin/places/"+firstID, "admin", first, 409, nil)

	// Fotos: mantém a terceira e a primeira, nesta ordem.
	photos := saved["photos"].([]any)
	pid := func(i int) string { return photos[i].(map[string]any)["id"].(string) }
	e.do("PUT", "/admin/places/"+firstID+"/photos", "admin", map[string]any{"photo_ids": []string{pid(2), pid(0)}}, 200, &saved)
	if got := saved["photos"].([]any); len(got) != 2 || got[0].(map[string]any)["id"] != pid(2) {
		t.Fatalf("fotos: %v", got)
	}

	// Aprovar exige os dados completos; publicado não pode voltar a ficar incompleto.
	second["geo"] = nil
	e.do("PUT", "/admin/places/"+secondID, "admin", second, 200, nil)
	e.do("PUT", "/admin/places/"+secondID+"/status", "admin", map[string]string{"status": "approved"}, 400, nil)
	for range 2 {
		e.do("PUT", "/admin/places/"+firstID+"/status", "admin", map[string]string{"status": "approved"}, 200, &saved)
	}
	saved["geo"] = nil
	e.do("PUT", "/admin/places/"+firstID, "admin", saved, 400, nil)
	if e.events("catalog.place_approved.v1") != 1 {
		t.Error("aprovar duas vezes publica um evento só")
	}

	// A cidade também precisa ser aprovada.
	e.do("GET", "/destinations?country=BR", "", nil, 200, &l)
	if len(l.Destinations) != 0 {
		t.Fatal("cidade sem aprovação na lista")
	}
	one := 1
	c.Status, c.World = "approved", &one
	e.do("PUT", city, "admin", c, 200, nil)

	type photoRef struct{ ID, URL string }
	var home struct {
		Country *struct{ Name, Locative string }
		Popular []struct {
			Cover      *photoRef `json:"cover_photo"`
			Name       string
			RegionCode string `json:"region_code"`
			Tagline    string
		}
		World []struct{ Name string }
	}
	e.do("GET", "/home?country=br&lang=pt-BR", "", nil, 200, &home)
	if home.Country == nil || home.Country.Locative != "no Brasil" || len(home.Popular) != 1 || len(home.World) != 1 ||
		home.Popular[0].RegionCode != "RJ" || home.Popular[0].Tagline != "Praia e cidade" {
		t.Fatalf("início: %+v", home)
	}
	// Capa: a primeira foto do passeio publicado, a não ser que outra tenha sido marcada.
	if got := home.Popular[0].Cover; got == nil || got.ID != pid(2) {
		t.Fatalf("capa automática: %+v", got)
	}
	marked := photos[0].(map[string]any)["url"].(string)
	if _, err := e.db.Exec(context.Background(), `UPDATE catalog.cities SET cover_photo_url = $2 WHERE id = $1`, rio, marked); err != nil {
		t.Fatal(err)
	}
	e.do("GET", "/home?country=BR", "", nil, 200, &home)
	if got := home.Popular[0].Cover; got == nil || got.ID != pid(0) {
		t.Fatalf("capa marcada: %+v", got)
	}
	e.do("GET", "/home?country=ZZ", "", nil, 200, &home)
	e.do("GET", "/home?country=Brasil", "", nil, 400, nil)

	for q, want := range map[string]string{
		"RIO":       "city:Rio de Janeiro region:Rio de Janeiro",
		"janeiro":   "city:Rio de Janeiro region:Rio de Janeiro",
		"brasil":    "country:Brasil",
		"brazil":    "country:Brasil",
		"riode jan": "city:Rio de Janeiro region:Rio de Janeiro",
		"paris":     "",
		"r":         "",
		"%25%25":    "",
	} {
		l = list{}
		e.do("GET", "/search?lang=pt-BR&q="+strings.ReplaceAll(q, " ", "+"), "", nil, 200, &l)
		if names(l) != want {
			t.Errorf("busca %q: %q, quero %q", q, names(l), want)
		}
	}
	for _, parent := range []string{"pais-br", "br-rj"} {
		l = list{}
		e.do("GET", "/destinations?parent="+e.id(parent), "", nil, 200, &l)
		if names(l) != "city:Rio de Janeiro" {
			t.Errorf("cidades de %s: %q", parent, names(l))
		}
	}
	e.do("GET", "/countries?lang=en-US", "", nil, 200, nil)
	e.do("GET", "/destinations", "", nil, 400, nil)
	e.do("GET", "/destinations/"+rio+"?lang=es-ES", "", nil, 200, nil)
	e.do("GET", "/destinations/"+rio+"/places", "", nil, 200, &l)
	if l.Total != 1 {
		t.Errorf("só o passeio aprovado aparece: %d", l.Total)
	}
	var place map[string]any
	e.do("GET", "/places/"+firstID+"?lang=en-US", "", nil, 200, &place)
	if place["name"] != "Christ the Redeemer" || len(place["tips"].([]any)) != 3 || place["rating_avg"] != nil {
		t.Errorf("detalhes: %v", place)
	}
	e.do("GET", "/nearby?lat=-22.951&lng=-43.2&lang=pt-BR", "", nil, 200, &l)
	if len(l.Places) != 1 || l.Places[0]["travel_mode"] != "walk" || l.Places[0]["travel_minutes"].(float64) != 1 {
		t.Errorf("perto: %v", l.Places)
	}
	// O raio é de 100 km: a uns 80 km ao norte ainda aparece, a uns 110 km não.
	for lat, want := range map[string]int{"-22.232": 1, "-21.96": 0} {
		l = list{}
		e.do("GET", "/nearby?lat="+lat+"&lng=-43.21", "", nil, 200, &l)
		if len(l.Places) != want {
			t.Errorf("perto de %s: %d passeios, quero %d", lat, len(l.Places), want)
		}
	}
	l = list{}
	e.do("GET", "/nearby?lat=48.85&lng=2.35", "", nil, 200, &l)
	if len(l.Places) != 0 {
		t.Error("Paris não é perto do Rio")
	}
	e.do("GET", "/nearby?lat=abc&lng=1", "", nil, 400, nil)
	e.do("GET", "/places/nao-e-id", "", nil, 404, nil)

	// Busca antes de digitar: em alta e pelo mundo. Só a cidade conta como aberta pela busca.
	for _, id := range []string{rio, rio, e.id("pais-br")} {
		e.do("POST", "/destinations/"+id+"/search-hits", "", nil, 204, nil)
	}
	e.do("POST", "/destinations/nao-e-id/search-hits", "", nil, 404, nil)
	var hits int
	if err := e.db.QueryRow(context.Background(), `SELECT coalesce(sum(hits), 0) FROM catalog.city_search_hits`).Scan(&hits); err != nil || hits != 2 {
		t.Errorf("aberturas pela busca: %d %v", hits, err)
	}
	var explore struct {
		Trending []struct{ Name string }
		Regions  []struct {
			Code   string
			Cities []struct {
				Name        string
				CountryName string `json:"country_name"`
			}
		}
	}
	e.do("GET", "/explore?lang=pt-BR", "", nil, 200, &explore)
	if len(explore.Trending) != 1 || explore.Trending[0].Name != "Rio de Janeiro" || len(explore.Regions) != 1 ||
		explore.Regions[0].Code != "south_america" || explore.Regions[0].Cities[0].CountryName != "Brasil" {
		t.Errorf("explorar: %+v", explore)
	}

	// Carregar de novo não mexe no que foi aprovado ou editado.
	e.do("POST", city+"/ingest", "admin", map[string]int{"places": 10}, 202, nil)
	e.work(generate.Sample{})
	e.do("GET", "/admin/places/"+firstID, "admin", nil, 200, &saved)
	if saved["neighborhood"] != "Alto do Corcovado" || saved["status"] != "approved" || len(saved["photos"].([]any)) != 2 {
		t.Errorf("a carga sobrescreveu a revisão: %v", saved)
	}

	// Tirar do ar some do app e avisa os outros módulos.
	e.do("PUT", "/admin/places/"+firstID+"/status", "admin", map[string]string{"status": "rejected"}, 200, nil)
	e.do("GET", "/places/"+firstID, "", nil, 404, nil)
	if e.events("catalog.place_unpublished.v1") != 1 {
		t.Error("faltou o evento de despublicação")
	}
}

type brokenGenerator struct {
	generate.Sample
	calls int
}

func (g *brokenGenerator) Places(ctx context.Context, c generate.City, b []generate.Facts, all []string) ([]generate.Place, generate.Usage, error) {
	g.calls++
	p, u, err := g.Sample.Places(ctx, c, b, all)
	return p[1:], u, err // sempre falta um passeio
}

// noSample é a amostra sem arquivo para a cidade, como uma cadastrada depois pelo painel.
type noSample struct{ generate.Sample }

func (g noSample) Outline(ctx context.Context, c generate.City, target int) (generate.Outline, generate.Usage, error) {
	c.Slug = "sem-amostra"
	return g.Sample.Outline(ctx, c, target)
}

func TestFalhasDaCarga(t *testing.T) {
	e := setup(t)
	ingest := func(slug string, gen generate.Generator) adminCity {
		path := "/admin/destinations/" + e.id(slug)
		e.do("POST", path+"/ingest", "admin", map[string]int{"places": 5}, 202, nil)
		e.work(gen)
		var c adminCity
		e.do("GET", path, "admin", nil, 200, &c)
		return c
	}
	// Sem amostra e sem chave: falha na hora, com a explicação.
	if c := ingest("londres", noSample{}); c.LastJob.Status != "failed" || !strings.Contains(c.LastJob.Errors[0], "ANTHROPIC_API_KEY") {
		t.Errorf("sem amostra: %+v", c.LastJob)
	}
	// Resposta incompleta: tenta 4 vezes, desiste e não grava metade do lote.
	g := &brokenGenerator{}
	if c := ingest("paris", g); c.LastJob.Status != "failed" || c.Drafts != 0 || g.calls != 4 {
		t.Errorf("lote incompleto: %+v, %d rascunhos, %d tentativas", c.LastJob, c.Drafts, g.calls)
	}
	// Fotos fora do ar: os passeios ficam, e repetir a carga completa as fotos.
	e.facts.photoErr = errors.New("commons fora do ar")
	if c := ingest("sao-paulo", generate.Sample{}); c.LastJob.Status != "failed" || c.Drafts != 5 || c.LastJob.Failed != 5 {
		t.Errorf("fotos fora: %+v", c.LastJob)
	}
	e.facts.photoErr = nil
	if c := ingest("sao-paulo", generate.Sample{}); c.LastJob.Status != "done" || c.Drafts != 5 {
		t.Errorf("segunda tentativa: %+v", c.LastJob)
	}
}
