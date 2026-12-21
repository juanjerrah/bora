package catalog

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"bora/services/api/internal/modules/catalog/internal/domain"
	"bora/services/api/internal/modules/catalog/internal/generate"
	"bora/services/api/internal/platform/config"
)

// fakeCurator confere a amostra e mais um lugar que não existe, como faria o modelo.
type fakeCurator struct {
	generate.Sample
	err   error
	calls int
}

func (c *fakeCurator) Curate(ctx context.Context, city generate.City, target int, r generate.Research) (generate.Outline, generate.Usage, error) {
	c.calls++
	o, u, err := c.Outline(ctx, city, target)
	if c.err != nil || err != nil {
		return o, u, errors.Join(c.err, err)
	}
	o.Places = append([]generate.Candidate{{Name: "Torre Inventada"}}, o.Places...)
	if _, err := r.Check(ctx, o.Places); err != nil {
		return o, u, err
	}
	if r.Review(o) == nil {
		return o, u, errors.New("a revisão deveria apontar a torre")
	}
	return o, u, r.Review(o)
}

type fakeMaps struct{ withoutPhoto string }

func (m fakeMaps) Find(_ context.Context, name, _ string, near domain.Point) ([]domain.GooglePlace, error) {
	if name == "Torre Inventada" {
		return nil, nil
	}
	rating := 4.6
	p := domain.GooglePlace{ID: "g-" + domain.Slug(name), Name: name, Geo: near, Rating: &rating, RatingCount: 321,
		MapsURL: "https://maps/" + domain.Slug(name), Hours: []byte(`[{"open":{"day":0}}]`), Photos: []domain.GooglePhoto{}}
	if name != m.withoutPhoto {
		p.Photos = append(p.Photos, domain.GooglePhoto{Author: "Ana", AuthorURL: "https://ana", Width: 4000, Height: 3000})
	}
	return []domain.GooglePlace{p}, nil
}

func (e *env) loading(id, want string) {
	e.t.Helper()
	l, err := e.m.Loading(context.Background(), id)
	if err != nil || strings.TrimSpace(l.Status+" "+l.Stage) != want {
		e.t.Fatalf("andamento: %+v %v, quero %q", l, err, want)
	}
}

func TestCargaSobDemanda(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	rio, paris, londres := e.id("rio-de-janeiro"), e.id("paris"), e.id("londres")
	if _, err := e.db.Exec(ctx, `UPDATE catalog.cities SET on_demand = true WHERE slug IN ('rio-de-janeiro', 'paris', 'londres')`); err != nil {
		t.Fatal(err)
	}
	var l list

	// Sem a chave do Claude, a cidade vazia continua invisível.
	e.do("GET", "/search?q=rio&lang=pt-BR", "", nil, 200, &l)
	e.loading(rio, "")
	if len(l.Destinations) != 0 || !errors.Is(e.m.Load(ctx, rio, reviewer), ErrNotFound) {
		t.Fatal("desligada, a carga sob demanda não oferece nada")
	}

	e.configure(config.Catalog{AnthropicAPIKey: "x", CitiesPerDay: 2})
	e.do("GET", "/search?q=rio&lang=pt-BR", "", nil, 200, &l)
	if names(l) != "city:Rio de Janeiro" {
		t.Fatal("a cidade sem passeios deveria aparecer na busca:", names(l))
	}
	e.do("GET", "/destinations/"+rio, "", nil, 200, nil)
	e.do("GET", "/destinations?country=BR", "", nil, 200, &l)
	if len(l.Destinations) != 0 {
		t.Error("as listas do Início só mostram cidade publicada:", names(l))
	}
	e.loading(rio, "idle")
	e.loading(e.id("sao-paulo"), "") // cadastrada à mão: só entra pelo painel
	if err := e.m.Load(ctx, e.id("sao-paulo"), reviewer); !errors.Is(err, ErrNotFound) {
		t.Error("cidade fora da lista:", err)
	}

	for range 2 { // duas pessoas abrem a cidade juntas: uma carga só
		if err := e.m.Load(ctx, rio, reviewer); err != nil {
			t.Fatal(err)
		}
	}
	e.loading(rio, "running searching")

	gen := &fakeCurator{}
	o, _, _ := gen.Outline(ctx, generate.City{Slug: "rio-de-janeiro"}, 60)
	first, second := o.Places[0].Name, o.Places[1].Name
	english := func(name string) string {
		w, _, err := gen.Places(ctx, generate.City{Slug: "rio-de-janeiro"}, []generate.Facts{{Slug: domain.Slug(name)}}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return w[0].Name.In(domain.EN)
	}
	e.facts.without = []string{english(first), english(second)}
	e.maps = fakeMaps{withoutPhoto: second}
	e.work(gen)
	e.loading(rio, "")
	if gen.calls != 1 {
		t.Errorf("%d curadorias, quero 1", gen.calls)
	}

	// Publicados sem revisão: todos os confirmados com foto. Sem foto nenhuma, espera uma pessoa.
	e.do("GET", "/destinations/"+rio+"/places?lang=pt-BR", "", nil, 200, &l)
	if l.Total != len(o.Places)-1 || e.events("catalog.place_approved.v1") != l.Total {
		t.Fatalf("publicados: %d de %d", l.Total, len(o.Places))
	}
	var google map[string]any
	for _, p := range l.Places {
		if p["name"] == second {
			t.Error("passeio sem foto no ar")
		}
		if p["name"] == first {
			google = p
		}
	}
	if google == nil || google["google"].(map[string]any)["rating"].(float64) != 4.6 || google["rating_avg"] != nil {
		t.Fatalf("a nota do Google vem à parte da nota do Bora: %v", google)
	}
	photo := google["photos"].([]any)[0].(map[string]any)
	if photo["source"] != "google" || photo["author"] != "Ana" || photo["credit_required"] != true {
		t.Errorf("foto do Google: %v", photo)
	}
	var reviewed, drafts int
	err := e.db.QueryRow(ctx, `SELECT count(*) FILTER (WHERE reviewed_at IS NOT NULL), count(*) FILTER (WHERE status = 'draft')
		FROM catalog.places WHERE city_id = $1`, rio).Scan(&reviewed, &drafts)
	if err != nil || reviewed != 0 || drafts != 1 {
		t.Errorf("%d revisados e %d rascunhos, erro %v", reviewed, drafts, err)
	}
	e.do("GET", "/destinations?country=BR", "", nil, 200, &l)
	if names(l) != "city:Rio de Janeiro" {
		t.Error("a cidade entrou no ar:", names(l))
	}

	// A foto do Google é pedida na hora; sem a chave, não existe.
	path := strings.TrimPrefix(photo["thumb_url"].(string), "/v1/catalog")
	e.do("GET", path, "", nil, 404, nil)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/media") {
			_, _ = w.Write([]byte(`{"photoUri":"https://lh3/` + r.URL.Query().Get("maxWidthPx") + `"}`))
			return
		}
		_, _ = w.Write([]byte(`{"photos":[{"name":"places/g/photos/1","widthPx":4000,"heightPx":3000,"authorAttributions":[{"displayName":"Ana"}]}]}`))
	}))
	t.Cleanup(srv.Close)
	e.configure(config.Catalog{AnthropicAPIKey: "x", CitiesPerDay: 2, GooglePlacesKey: "y"})
	e.m.maps.URL = srv.URL
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, httptest.NewRequest("GET", photo["thumb_url"].(string), nil))
	if rec.Code != 302 || rec.Header().Get("Location") != "https://lh3/500" {
		t.Errorf("foto: %d %v", rec.Code, rec.Header())
	}
	e.do("GET", strings.Replace(path, "/0?", "/7?", 1), "", nil, 404, nil)

	// Falhou: tenta 2 vezes, avisa e deixa pedir de novo, até o limite do dia.
	if err := e.m.Load(ctx, paris, reviewer); err != nil {
		t.Fatal(err)
	}
	broken := &fakeCurator{err: errors.New("sem resposta")}
	e.work(broken)
	e.loading(paris, "failed")
	if broken.calls != 2 {
		t.Errorf("%d tentativas, quero 2", broken.calls)
	}
	if err := e.m.Load(ctx, londres, reviewer); !errors.Is(err, ErrDailyLimit) {
		t.Error("terceira cidade no dia:", err)
	}
	if err := e.m.Load(ctx, rio, reviewer); err != nil {
		t.Error("cidade pronta não conta no limite:", err)
	}

	// O painel mostra as que já foram carregadas, e não a lista inteira do mundo.
	var admin struct{ Destinations []struct{ Slug string } }
	e.do("GET", "/admin/destinations", "admin", nil, 200, &admin)
	has := func(slug string) bool {
		return slices.ContainsFunc(admin.Destinations, func(d struct{ Slug string }) bool { return d.Slug == slug })
	}
	if !has("rio-de-janeiro") || !has("paris") || has("londres") || !has("sao-paulo") {
		t.Errorf("cidades no painel: %d", len(admin.Destinations))
	}
}

func TestListaDeCidades(t *testing.T) {
	e := setup(t)
	row := func(id, name, lat, lng, region, others string) string {
		return strings.Join([]string{id, name, name, others, lat, lng, "P", "PPL", "BR", "", region, "", "", "", "20000"}, "\t")
	}
	cities := strings.Join([]string{
		row("1", "Rio de Janeiro", "-22.91", "-43.18", "21", ""), // já existe, cadastrada à mão
		row("2", "Holambra", "-22.63", "-47.06", "27", "Cidade das Flores"),
		row("3", "Rio de Janeiro", "-5.0", "-40.0", "99", ""), // mesmo nome, longe
	}, "\n")
	admin1 := "BR.27\tx\tSao Paulo\t1\nBR.21\tx\tRio de Janeiro\t2\n"
	for _, want := range []int{2, 0} { // repetir não duplica
		n, err := e.m.ImportCities(context.Background(), strings.NewReader(cities), strings.NewReader(admin1))
		if err != nil || n != want {
			t.Fatalf("%d cidades, quero %d: %v", n, want, err)
		}
	}
	e.configure(config.Catalog{AnthropicAPIKey: "x", CitiesPerDay: 1})
	var l struct {
		Destinations []struct {
			Name   string
			Region string `json:"region_name"`
			Count  int    `json:"places_count"`
		}
	}
	e.do("GET", "/search?q=holam&lang=pt-BR", "", nil, 200, &l)
	if len(l.Destinations) != 1 || l.Destinations[0].Region != "São Paulo" || l.Destinations[0].Count != 0 {
		t.Errorf("busca: %+v", l)
	}
}
