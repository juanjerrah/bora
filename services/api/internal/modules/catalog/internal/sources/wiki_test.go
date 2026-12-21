package sources

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"bora/services/api/internal/modules/catalog/internal/domain"
)

func client(t *testing.T, h http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c := New("teste", "chave-u", "chave-p")
	c.WikipediaURL, c.WikidataURL, c.CommonsURL = srv.URL+"/wiki", srv.URL+"/data", srv.URL+"/commons"
	c.UnsplashURL, c.PexelsURL = srv.URL+"/unsplash", srv.URL+"/pexels"
	c.pace.interval, c.backoff = 0, time.Millisecond
	return c
}

func TestArticles(t *testing.T) {
	c := client(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/data" {
			_, _ = w.Write([]byte(`{"entities":{"Q3":{"claims":{"P625":[{"mainsnak":{"datavalue":{"value":{"latitude":-22.89,"longitude":-43.17}}}}]}}}}`))
			return
		}
		_, _ = w.Write([]byte(`{"query":{
			"normalized":[{"from":"sugarloaf","to":"Sugarloaf"}],
			"redirects":[{"from":"Sugarloaf","to":"Sugarloaf Mountain"}],
			"pages":[
				{"title":"Sugarloaf Mountain","extract":"Um morro.","pageprops":{"wikibase_item":"Q1"},"coordinates":[{"lat":-22.9,"lon":-43.1}]},
				{"title":"Museum of Tomorrow","extract":"Um museu.","pageprops":{"wikibase_item":"Q3"}},
				{"title":"Mercury","pageprops":{"disambiguation":"","wikibase_item":"Q2"}},
				{"title":"Nada","missing":true}]}}`))
	})
	got, err := c.Articles(context.Background(), []string{"sugarloaf", "Museum of Tomorrow", "Mercury", "Nada"})
	if err != nil {
		t.Fatal(err)
	}
	if a := got["sugarloaf"]; a.WikidataID != "Q1" || a.Geo == nil || a.GeoSource != "wikipedia" {
		t.Errorf("redirecionamento: %+v", a)
	}
	if a := got["Museum of Tomorrow"]; a.Geo == nil || a.Geo.Lat != -22.89 || a.GeoSource != "wikidata" {
		t.Errorf("coordenada do Wikidata: %+v", a)
	}
	if len(got) != 2 {
		t.Errorf("desambiguação e título inexistente ficam fora: %v", got)
	}
}

func TestArticlesPeloItemDoWikidata(t *testing.T) {
	c := client(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/data" {
			t.Errorf("só o Wikidata deveria ser consultado: %s", r.URL)
		}
		_, _ = w.Write([]byte(`{"entities":{
			"Q7":{"sitelinks":{"enwiki":{"title":"Some Beach"}},"claims":{"P625":[{"mainsnak":{"datavalue":{"value":{"latitude":-16.5,"longitude":-39.1}}}}]}},
			"Q8":{"claims":{}},
			"Q9":{"id":"Q9","missing":""}}}`))
	})
	got, err := c.Articles(context.Background(), []string{"Q7", "Q8", "Q9"})
	if err != nil || len(got) != 2 {
		t.Fatalf("item inexistente fica fora: %v, erro %v", got, err)
	}
	if a := got["Q7"]; a.Title != "Some Beach" || a.WikidataID != "Q7" || a.Geo == nil || a.Geo.Lat != -16.5 || a.GeoSource != "wikidata" {
		t.Errorf("item com artigo e coordenada: %+v", a)
	}
	if a := got["Q8"]; a.Title != "" || a.Geo != nil || a.GeoSource != "" {
		t.Errorf("item sem coordenada: %+v", a)
	}
}

func TestPhotosPeloNomeSoSemFotoLigada(t *testing.T) {
	searches := 0
	c := client(t, func(w http.ResponseWriter, r *http.Request) {
		switch q := r.URL.Query(); {
		case r.URL.Path == "/data":
			_, _ = w.Write([]byte(`{"entities":{"Q1":{"claims":{"P18":[{"mainsnak":{"datavalue":{"value":"a.jpg"}}}]}}}}`))
		case r.URL.Path != "/commons":
			_, _ = w.Write([]byte(`{}`))
		case q.Get("gsrsearch") == `filetype:bitmap "Praia" "Cidade"`:
			searches++
			_, _ = w.Write([]byte(`{"query":{"pages":[` + commonsFile("nome.jpg", "cc0", "", "") + `]}}`))
		case q.Get("titles") != "":
			_, _ = w.Write([]byte(`{"query":{"pages":[` + commonsFile("a.jpg", "cc0", "", "") + `]}}`))
		default:
			_, _ = w.Write([]byte(`{}`))
		}
	})
	for _, k := range []struct {
		id, page string
		searches int
	}{{"Q1", "https://commons/a.jpg", 0}, {"", "https://commons/nome.jpg", 1}} {
		got, err := c.Photos(context.Background(), PhotoQuery{WikidataID: k.id, Local: `"Praia" "Cidade"`, Limit: 4})
		if err != nil || len(got) != 1 || got[0].PageURL != k.page || searches != k.searches {
			t.Errorf("item %q: %+v, %d buscas, erro %v", k.id, got, searches, err)
		}
	}
}

func commonsFile(name, license, artist, extra string) string {
	return `{"title":"File:` + name + `","imageinfo":[{"width":3000,"height":2000,"mime":"image/jpeg","descriptionurl":"https://commons/` + name + `",
		"thumburl":"https://thumb/` + name + `/1280px-` + name + `?utm=1",
		"extmetadata":{"License":{"value":"` + license + `"},"LicenseShortName":{"value":"` + license + `"},"Artist":{"value":"` + artist + `"}` + extra + `}}]}`
}

func TestPhotos(t *testing.T) {
	c := client(t, func(w http.ResponseWriter, r *http.Request) {
		body := ""
		switch r.URL.Path {
		case "/data":
			body = `{"entities":{"Q1":{"claims":{"P18":[{"mainsnak":{"datavalue":{"value":"a.jpg"}}}]}}}}`
		case "/commons":
			if r.URL.Query().Get("titles") == "File:a.jpg" {
				body = `{"query":{"pages":[` + commonsFile("a.jpg", "cc-by-sa-4.0", `<a href='x'>Ana &amp; Bia</a>`, "") + `]}}`
				break
			}
			body = `{"query":{"pages":[` + strings.Join([]string{
				commonsFile("a.jpg", "cc-by-sa-4.0", "Ana", ""),
				commonsFile("nc.jpg", "cc-by-nc-4.0", "X", ""),
				commonsFile("sem-autor.jpg", "cc-by-4.0", "", ""),
				commonsFile("marca.jpg", "cc0", "X", `,"Restrictions":{"value":"trademarked"}`),
				commonsFile("livre.jpg", "cc0", "", ""),
			}, ",") + `]}}`
		case "/unsplash/search/photos":
			if r.Header.Get("Authorization") != "Client-ID chave-u" {
				t.Error("sem a chave do Unsplash")
			}
			body = `{"results":[{"width":10,"height":10,"urls":{"regular":"https://u/1","small":"https://u/2"},"links":{"html":"https://u"},"user":{"name":"Caio"}}]}`
		case "/pexels/v1/search":
			body = `{"photos":[{"width":10,"height":10,"url":"https://p","photographer":"Duda","src":{"large2x":"https://p/1","medium":"https://p/2"}}]}`
		}
		_, _ = w.Write([]byte(body))
	})
	got, err := c.Photos(context.Background(), PhotoQuery{WikidataID: "Q1", Name: "Lugar", City: "Rio", Limit: 4})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, p := range got {
		names = append(names, p.Source+":"+p.Author)
	}
	if strings.Join(names, " ") != "wikimedia:Ana & Bia wikimedia: unsplash:Caio pexels:Duda" {
		t.Fatalf("fotos: %v", names)
	}
	want := domain.Photo{
		URL: "https://thumb/a.jpg/1280px-a.jpg", ThumbURL: "https://thumb/a.jpg/500px-a.jpg", PageURL: "https://commons/a.jpg",
		Width: 3000, Height: 2000, Source: "wikimedia", Author: "Ana & Bia", License: "cc-by-sa-4.0", CreditRequired: true,
	}
	if got[0] != want {
		t.Errorf("foto: %+v", got[0])
	}
	if got[1].CreditRequired {
		t.Error("CC0 não exige crédito")
	}
}

func TestErroDentroDaResposta200(t *testing.T) {
	c := client(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"error":{"code":"maxlag","info":"espere"}}`))
	})
	if _, err := c.Articles(context.Background(), []string{"x"}); err == nil || !strings.Contains(err.Error(), "maxlag") {
		t.Errorf("quero o erro da API, veio %v", err)
	}
}

func TestServidorPedeCalma(t *testing.T) {
	calls := 0
	c := client(t, func(w http.ResponseWriter, _ *http.Request) {
		if calls++; calls < 3 {
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		_, _ = w.Write([]byte(`{"query":{"pages":[]}}`))
	})
	if _, err := c.Articles(context.Background(), []string{"x"}); err != nil || calls != 3 {
		t.Errorf("deveria insistir depois do 429: %d pedidos, erro %v", calls, err)
	}
	calls = -100
	if _, err := c.Articles(context.Background(), []string{"x"}); err == nil || calls != -95 {
		t.Errorf("deveria desistir na quinta: %d, erro %v", calls+100, err)
	}
}

func TestPacerEspacaOsPedidos(t *testing.T) {
	p := pacer{interval: 20 * time.Millisecond}
	start := time.Now()
	for range 3 {
		if err := p.wait(context.Background(), "a"); err != nil {
			t.Fatal(err)
		}
	}
	if d := time.Since(start); d < 40*time.Millisecond {
		t.Errorf("três pedidos em %v", d)
	}
	p.pause("a", time.Hour)
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	if p.wait(ctx, "b") != nil || p.wait(ctx, "a") == nil {
		t.Error("a pausa vale só para o servidor que pediu")
	}
}
