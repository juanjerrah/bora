package sources

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bora/services/api/internal/modules/catalog/internal/domain"
)

func fakeGoogle(t *testing.T, h http.HandlerFunc) *Google {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	g := NewGoogle("segredo")
	g.URL, g.pace.interval = srv.URL, 0
	return g
}

func TestGoogleFind(t *testing.T) {
	g := fakeGoogle(t, func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			TextQuery    string
			LocationBias struct {
				Circle struct{ Center struct{ Latitude float64 } }
			}
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if r.URL.Path != "/places:searchText" || r.Header.Get("X-Goog-Api-Key") != "segredo" || !strings.Contains(r.Header.Get("X-Goog-FieldMask"), "places.rating") ||
			body.TextQuery != "Mirante, Bonito" || body.LocationBias.Circle.Center.Latitude != -21.1 {
			t.Errorf("pedido: %s %v %+v", r.URL, r.Header, body)
		}
		_, _ = w.Write([]byte(`{"places":[{"id":"g1","displayName":{"text":"Mirante"},"location":{"latitude":-21.2,"longitude":-56.5},
			"businessStatus":"CLOSED_PERMANENTLY","googleMapsUri":"https://maps/g1","rating":4.6,"userRatingCount":321,
			"regularOpeningHours":{"periods":[{"open":{"day":0,"hour":8}}]},
			"photos":[
				{"name":"places/g1/photos/a","widthPx":4000,"heightPx":3000,"authorAttributions":[{"displayName":"Ana","uri":"https://ana"}]},
				{"name":"places/g1/photos/b","widthPx":4000,"heightPx":3000,"authorAttributions":[{"displayName":"Ana"}]},
				{"name":"places/g1/photos/c","widthPx":4000,"heightPx":800,"authorAttributions":[{"displayName":"Bia"}]},
				{"name":"places/g1/photos/d","widthPx":4000,"heightPx":3000}]},
			{"id":"g2","displayName":{"text":"Sem nota"},"location":{"latitude":1,"longitude":1}}]}`))
	})
	got, err := g.Find(context.Background(), "Mirante", "Bonito", domain.Point{Lat: -21.1, Lng: -56.4})
	if err != nil || len(got) != 2 {
		t.Fatal(got, err)
	}
	p := got[0]
	if !p.Closed || *p.Rating != 4.6 || p.RatingCount != 321 || p.Geo.Lng != -56.5 || !strings.Contains(string(p.Hours), `"hour":8`) {
		t.Errorf("lugar: %+v", p)
	}
	// Uma foto por autor; panorâmica e foto sem crédito ficam fora.
	if len(p.Photos) != 1 || p.Photos[0].Author != "Ana" || p.Photos[0].AuthorURL != "https://ana" {
		t.Errorf("fotos: %+v", p.Photos)
	}
	if got[1].Rating != nil {
		t.Error("sem nota precisa ficar vazio")
	}
}

func TestGooglePhotoURL(t *testing.T) {
	calls := 0
	g := fakeGoogle(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path == "/places/g1" {
			_, _ = w.Write([]byte(`{"photos":[
				{"name":"places/g1/photos/x","widthPx":4000,"heightPx":3000,"authorAttributions":[{"displayName":"Bia"}]},
				{"name":"places/g1/photos/y","widthPx":4000,"heightPx":3000,"authorAttributions":[{"displayName":"Ana"}]}]}`))
			return
		}
		if r.URL.Path != "/places/g1/photos/y/media" || r.URL.Query().Get("maxWidthPx") != "500" || r.URL.Query().Get("skipHttpRedirect") != "true" {
			t.Errorf("pedido: %s", r.URL)
		}
		_, _ = w.Write([]byte(`{"photoUri":"https://lh3/foto"}`))
	})
	for range 2 { // a segunda sai da memória
		if u, err := g.PhotoURL(context.Background(), "g1", "Ana", 500); err != nil || u != "https://lh3/foto" {
			t.Fatal(u, err)
		}
	}
	if calls != 2 {
		t.Errorf("%d chamadas, quero 2", calls)
	}
	if u, err := g.PhotoURL(context.Background(), "g1", "Caio", 500); err != nil || u != "" {
		t.Error("foto que sumiu:", u, err)
	}
}

func TestGoogleFalhas(t *testing.T) {
	for status, denied := range map[int]bool{403: true, 400: true, 429: false, 500: false} {
		g := fakeGoogle(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"error":{"status":"X","message":"não"}}`))
		})
		_, err := g.Find(context.Background(), "a", "b", domain.Point{})
		if err == nil || errors.Is(err, ErrDenied) != denied || strings.Contains(err.Error(), "segredo") {
			t.Errorf("%d: %v", status, err)
		}
	}
	if NewGoogle("") != nil {
		t.Error("sem chave a fonte fica desligada")
	}
}

func TestReadCities(t *testing.T) {
	row := func(id, name, ascii, others, code, people string) string {
		return strings.Join([]string{id, name, ascii, others, "-23.5", "-46.6", "P", code, "BR", "", "27", "", "", "", people, "", "", "", ""}, "\t")
	}
	got, err := ReadCities(strings.NewReader(strings.Join([]string{
		row("1", "São Paulo", "Sao Paulo", "SAO,San Pablo,Сан-Паулу", "PPLA", "12400232"),
		row("2", "Moema", "Moema", "", "PPLX", "80000"),
		row("3", "Holambra", "Holambra", "", "PPL", "9000"),
	}, "\n")), strings.NewReader("BR.27\tSão Paulo\tSao Paulo\t3448433\n"))
	if err != nil || len(got) != 2 {
		t.Fatal(got, err)
	}
	sp := got[0]
	if sp.Slug != "sao-paulo-1" || sp.Region != "sao paulo" || strings.Join(sp.Names, "|") != "sao paulo|san pablo" || sp.Popularity != 40 || got[1].Popularity >= 20 {
		t.Errorf("cidades: %+v", got)
	}
	if _, err := ReadCities(strings.NewReader("<html>"), strings.NewReader("")); err == nil {
		t.Error("arquivo errado precisa falhar")
	}
}
