package sources

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"time"

	"bora/services/api/internal/modules/catalog/internal/domain"
)

// ErrDenied é a chave recusada ou sem permissão: tentar de novo não resolve.
var ErrDenied = errors.New("o Google recusou a chave (GOOGLE_PLACES_API_KEY)")

// googleFields são os campos pedidos na busca. Nota e horário levam o pedido para a faixa
// "Enterprise" de preço; pedir menos não barateia se um deles ficar.
const googleFields = "places.id,places.displayName,places.location,places.businessStatus,places.googleMapsUri," +
	"places.rating,places.userRatingCount,places.regularOpeningHours.periods,places.photos"

// biasRadiusM é o maior raio que a busca aceita como preferência; lugares fora dele ainda aparecem.
const biasRadiusM = 50_000

const photoURLLife = 30 * time.Minute

// Google fala com a Places API (New). Cada chamada é cobrada além da cota grátis do mês.
type Google struct {
	HTTP     *http.Client
	Key, URL string

	pace pacer

	mu     sync.Mutex
	photos map[string]cachedURL
}

type cachedURL struct {
	url   string
	until time.Time
}

// NewGoogle cria o cliente. Sem chave devolve nil, e quem usa trata a fonte como desligada.
func NewGoogle(key string) *Google {
	if key == "" {
		return nil
	}
	return &Google{
		HTTP: &http.Client{Timeout: 15 * time.Second}, Key: key, URL: "https://places.googleapis.com/v1",
		pace: pacer{interval: 100 * time.Millisecond},
	}
}

type googlePhoto struct {
	Name               string
	WidthPx, HeightPx  int
	AuthorAttributions []struct{ DisplayName, URI string }
}

func (p googlePhoto) author() (name, uri string) {
	if len(p.AuthorAttributions) == 0 {
		return "", ""
	}
	return p.AuthorAttributions[0].DisplayName, p.AuthorAttributions[0].URI
}

// Find procura um lugar pelo nome, de preferência perto de near. Devolve até 3 candidatos, do mais
// para o menos provável; quem chama confere se algum é mesmo o lugar.
func (g *Google) Find(ctx context.Context, name, city string, near domain.Point) ([]domain.GooglePlace, error) {
	body := map[string]any{
		"textQuery": name + ", " + city, "languageCode": domain.PT, "pageSize": 3,
		"locationBias": map[string]any{"circle": map[string]any{
			"center": map[string]float64{"latitude": near.Lat, "longitude": near.Lng}, "radius": biasRadiusM,
		}},
	}
	var res struct {
		Places []struct {
			ID                  string
			DisplayName         struct{ Text string }
			Location            struct{ Latitude, Longitude float64 }
			BusinessStatus      string
			GoogleMapsURI       string
			Rating              *float64
			UserRatingCount     int
			RegularOpeningHours struct{ Periods json.RawMessage }
			Photos              []googlePhoto
		}
	}
	if err := g.call(ctx, http.MethodPost, "/places:searchText", googleFields, body, &res); err != nil {
		return nil, err
	}
	out := make([]domain.GooglePlace, 0, len(res.Places))
	for _, r := range res.Places {
		p := domain.GooglePlace{
			ID: r.ID, Name: r.DisplayName.Text, Geo: domain.Point{Lat: r.Location.Latitude, Lng: r.Location.Longitude},
			Closed: r.BusinessStatus == "CLOSED_PERMANENTLY", Rating: r.Rating, RatingCount: r.UserRatingCount,
			MapsURL: r.GoogleMapsURI, Hours: r.RegularOpeningHours.Periods, Photos: []domain.GooglePhoto{},
		}
		for _, f := range r.Photos {
			if photo, ok := usable(f, p.Photos); ok && len(p.Photos) < 3 {
				p.Photos = append(p.Photos, photo)
			}
		}
		out = append(out, p)
	}
	return out, nil
}

// usable aceita foto que cabe no card e tem a quem dar crédito. É uma por autor: o nome dele é o que
// permite achar a mesma foto depois, já que o endereço expira.
func usable(f googlePhoto, have []domain.GooglePhoto) (domain.GooglePhoto, bool) {
	author, uri := f.author()
	ratio := float64(f.WidthPx) / float64(max(f.HeightPx, 1))
	if author == "" || f.WidthPx < 1000 || ratio < 0.6 || ratio > 2.4 {
		return domain.GooglePhoto{}, false
	}
	for _, h := range have {
		if h.Author == author {
			return domain.GooglePhoto{}, false
		}
	}
	return domain.GooglePhoto{Author: author, AuthorURL: uri, Width: f.WidthPx, Height: f.HeightPx}, true
}

// PhotoURL devolve um endereço que vale agora para a foto deste autor, ou vazio se o lugar não tem
// mais foto dele. O endereço fica alguns minutos na memória, para não pagar de novo a cada pessoa.
func (g *Google) PhotoURL(ctx context.Context, googleID, author string, width int) (string, error) {
	key := googleID + "|" + author + "|" + strconv.Itoa(width)
	g.mu.Lock()
	hit := g.photos[key]
	g.mu.Unlock()
	if time.Now().Before(hit.until) {
		return hit.url, nil
	}
	var place struct{ Photos []googlePhoto }
	if err := g.call(ctx, http.MethodGet, "/places/"+url.PathEscape(googleID), "photos", nil, &place); err != nil {
		return "", err
	}
	name := ""
	for _, f := range place.Photos {
		if _, ok := usable(f, nil); !ok {
			continue
		}
		if a, _ := f.author(); a == author {
			name = f.Name
			break
		}
	}
	if name == "" {
		return "", nil
	}
	var media struct{ PhotoURI string }
	path := fmt.Sprintf("/%s/media?maxWidthPx=%d&skipHttpRedirect=true", name, width)
	if err := g.call(ctx, http.MethodGet, path, "", nil, &media); err != nil {
		return "", err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.photos == nil || len(g.photos) >= 2000 {
		g.photos = map[string]cachedURL{}
	}
	g.photos[key] = cachedURL{url: media.PhotoURI, until: time.Now().Add(photoURLLife)}
	return media.PhotoURI, nil
}

func (g *Google) call(ctx context.Context, method, path, fields string, body, v any) error {
	var payload io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, g.URL+path, payload)
	if err != nil {
		return err
	}
	// A chave vai no cabeçalho, e não na URL, para não aparecer em mensagem de erro nem em log.
	req.Header.Set("X-Goog-Api-Key", g.Key)
	if fields != "" {
		req.Header.Set("X-Goog-FieldMask", fields)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if err := g.pace.wait(ctx, req.URL.Host); err != nil {
		return err
	}
	res, err := g.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, maxResponse))
	if err != nil {
		return err
	}
	if res.StatusCode != http.StatusOK {
		var failure struct {
			Error struct{ Status, Message string }
		}
		_ = json.Unmarshal(raw, &failure)
		err := fmt.Errorf("google places respondeu %d: %s %s", res.StatusCode, failure.Error.Status, failure.Error.Message)
		switch res.StatusCode {
		case http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden:
			return fmt.Errorf("%w: %w", ErrDenied, err)
		}
		return err
	}
	return json.Unmarshal(raw, v)
}
