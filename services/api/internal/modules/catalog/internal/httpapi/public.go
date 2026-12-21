// Package httpapi expõe o catálogo em /v1/catalog: leitura para o app e revisão para o painel.
package httpapi

import (
	"errors"
	"log/slog"
	"math"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"bora/services/api/internal/modules/catalog/internal/app"
	"bora/services/api/internal/modules/catalog/internal/domain"
	"bora/services/api/internal/platform/authn"
	"bora/services/api/internal/platform/httpx"
)

// Handler traduz HTTP para os casos de uso.
type Handler struct {
	Svc *app.Service
	Log *slog.Logger
}

// Register liga as rotas. A leitura é aberta; o painel exige administrador.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/catalog/home", h.home)
	mux.HandleFunc("GET /v1/catalog/nearby", h.nearby)
	mux.HandleFunc("GET /v1/catalog/search", h.search)
	mux.HandleFunc("GET /v1/catalog/countries", h.countries)
	mux.HandleFunc("GET /v1/catalog/explore", h.explore)
	mux.HandleFunc("POST /v1/catalog/destinations/{id}/search-hits", h.searchHit)
	mux.HandleFunc("GET /v1/catalog/destinations", h.destinations)
	mux.HandleFunc("GET /v1/catalog/destinations/{id}", h.destination)
	mux.HandleFunc("GET /v1/catalog/destinations/{id}/places", h.places)
	mux.HandleFunc("GET /v1/catalog/places/{id}", h.place)
	mux.HandleFunc("GET /v1/catalog/places/{id}/google-photos/{n}", h.googlePhoto)

	mux.HandleFunc("GET /v1/catalog/admin/destinations", authn.RequireAdmin(h.adminDestinations))
	mux.HandleFunc("GET /v1/catalog/admin/destinations/{id}", authn.RequireAdmin(h.adminDestination))
	mux.HandleFunc("PUT /v1/catalog/admin/destinations/{id}", authn.RequireAdmin(h.saveDestination))
	mux.HandleFunc("POST /v1/catalog/admin/destinations/{id}/ingest", authn.RequireAdmin(h.ingest))
	mux.HandleFunc("GET /v1/catalog/admin/places", authn.RequireAdmin(h.adminPlaces))
	mux.HandleFunc("GET /v1/catalog/admin/places/{id}", authn.RequireAdmin(h.adminPlace))
	mux.HandleFunc("PUT /v1/catalog/admin/places/{id}", authn.RequireAdmin(h.savePlace))
	mux.HandleFunc("PUT /v1/catalog/admin/places/{id}/status", authn.RequireAdmin(h.reviewPlace))
	mux.HandleFunc("PUT /v1/catalog/admin/places/{id}/photos", authn.RequireAdmin(h.savePhotos))
}

type destinationDTO struct {
	ID          string    `json:"id"`
	Kind        string    `json:"kind"`
	Name        string    `json:"name"`
	CountryCode string    `json:"country_code"`
	CountryName string    `json:"country_name"`
	RegionName  string    `json:"region_name"`
	RegionCode  string    `json:"region_code"`
	Code        string    `json:"code"`
	Tagline     string    `json:"tagline"`
	PlacesCount int       `json:"places_count"`
	CoverPhoto  *photoDTO `json:"cover_photo"`
}

func toDestination(d domain.Destination, lang string) destinationDTO {
	var cover *photoDTO
	if d.Cover != nil {
		p := photoDTO(*d.Cover)
		cover = &p
	}
	return destinationDTO{
		ID: d.ID, Kind: d.Kind, Name: d.Name.In(lang), CountryCode: d.CountryCode, CountryName: d.CountryName.In(lang),
		RegionName: d.RegionName.In(lang), RegionCode: d.RegionCode, Code: d.Code, Tagline: d.Tagline.In(lang),
		PlacesCount: d.PlacesCount, CoverPhoto: cover,
	}
}

type climateDTO struct {
	Month    int    `json:"month"`
	TempMinC int    `json:"temp_min_c"`
	TempMaxC int    `json:"temp_max_c"`
	Rain     string `json:"rain"`
	Text     string `json:"text"`
}

type destinationDetailDTO struct {
	destinationDTO
	Climate []climateDTO `json:"climate"`
}

type photoDTO struct {
	ID             string `json:"id"`
	URL            string `json:"url"`
	ThumbURL       string `json:"thumb_url"`
	PageURL        string `json:"page_url"`
	Width          int    `json:"width"`
	Height         int    `json:"height"`
	Source         string `json:"source"`
	Author         string `json:"author"`
	License        string `json:"license"`
	LicenseURL     string `json:"license_url"`
	CreditRequired bool   `json:"credit_required"`
}

func toPhotos(in []domain.Photo) []photoDTO {
	out := make([]photoDTO, len(in))
	for i, p := range in {
		out[i] = photoDTO(p)
	}
	return out
}

type placeDTO struct {
	ID            string     `json:"id"`
	DestinationID string     `json:"destination_id"`
	Name          string     `json:"name"`
	Kind          string     `json:"kind"`
	Neighborhood  string     `json:"neighborhood"`
	Categories    []string   `json:"categories"`
	Description   string     `json:"description"`
	DurationMin   int        `json:"duration_min"`
	DurationMax   int        `json:"duration_max"`
	BestTime      string     `json:"best_time"`
	FullDay       bool       `json:"full_day"`
	Lat           float64    `json:"lat"`
	Lng           float64    `json:"lng"`
	Photos        []photoDTO `json:"photos"`
	RatingAvg     *float64   `json:"rating_avg"`
	RatingCount   int        `json:"rating_count"`
	Google        *googleDTO `json:"google,omitempty"`
}

// googleDTO é a nota do Google Maps, mostrada à parte da nota do Bora e sempre com a origem.
type googleDTO struct {
	Rating float64 `json:"rating"`
	Count  int     `json:"count"`
	URL    string  `json:"url"`
}

func toPlace(p domain.Place, lang string) placeDTO {
	d := placeDTO{
		ID: p.ID, DestinationID: p.DestinationID, Name: p.Name.In(lang), Kind: p.Kind.In(lang), Neighborhood: p.Neighborhood,
		Categories: p.Categories, Description: p.Description.In(lang), DurationMin: p.DurationMin, DurationMax: p.DurationMax,
		BestTime: p.BestTime, FullDay: p.FullDay, Photos: toPhotos(p.Photos), RatingAvg: p.RatingAvg, RatingCount: p.RatingCount,
	}
	if p.Geo != nil {
		d.Lat, d.Lng = p.Geo.Lat, p.Geo.Lng
	}
	if g := p.Google; g != nil && g.Rating != nil {
		d.Google = &googleDTO{Rating: *g.Rating, Count: g.RatingCount, URL: g.MapsURL}
	}
	return d
}

type nearbyDTO struct {
	placeDTO
	DistanceM     int    `json:"distance_m"`
	TravelMode    string `json:"travel_mode"`
	TravelMinutes int    `json:"travel_minutes"`
}

type placeDetailDTO struct {
	placeDTO
	DestinationName string   `json:"destination_name"`
	About           string   `json:"about"`
	Tips            []string `json:"tips"`
	SeasonMonths    []int    `json:"season_months"`
}

func mapList[A, B any](in []A, f func(A) B) []B {
	out := make([]B, len(in))
	for i, v := range in {
		out[i] = f(v)
	}
	return out
}

// lang lê ?lang=; valor ausente ou desconhecido vira inglês, o padrão do produto (P-14).
func lang(r *http.Request) string { return supported(r.URL.Query().Get("lang")) }

func supported(l string) string {
	if slices.Contains(domain.Langs, l) {
		return l
	}
	return domain.EN
}

// PlaceView monta o passeio para outro módulo devolver dentro da própria resposta.
func PlaceView(p domain.Place, lang string) any { return toPlace(p, supported(lang)) }

// DestinationView faz o mesmo com a cidade.
func DestinationView(d domain.Destination, lang string) any { return toDestination(d, supported(lang)) }

func (h *Handler) home(w http.ResponseWriter, r *http.Request) {
	code, ok := countryCode(w, r)
	if !ok {
		return
	}
	home, err := h.Svc.Home(r.Context(), code)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	l := lang(r)
	toDTO := func(d domain.Destination) destinationDTO { return toDestination(d, l) }
	out := map[string]any{"country": nil, "popular": mapList(home.Popular, toDTO), "world": mapList(home.World, toDTO)}
	if c := home.Country; c != nil {
		out["country"] = map[string]string{"code": c.CountryCode, "name": c.Name.In(l), "locative": c.Locative.In(l)}
	}
	cached(w)
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) nearby(w http.ResponseWriter, r *http.Request) {
	lat, errLat := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lng, errLng := strconv.ParseFloat(r.URL.Query().Get("lng"), 64)
	at := domain.Point{Lat: lat, Lng: lng}
	if errLat != nil || errLng != nil || math.IsNaN(lat+lng) || !at.Valid() {
		invalid(w, "Informe lat e lng")
		return
	}
	places, err := h.Svc.NearbyPlaces(r.Context(), at, 20)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	l := lang(r)
	httpx.JSON(w, http.StatusOK, map[string]any{"places": mapList(places, func(p domain.Place) nearbyDTO {
		mode, minutes := domain.Travel(p.DistanceM)
		return nearbyDTO{placeDTO: toPlace(p, l), DistanceM: int(math.Round(p.DistanceM)), TravelMode: mode, TravelMinutes: minutes}
	})})
}

func (h *Handler) search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if len(q) > 200 {
		invalid(w, "Busca longa demais")
		return
	}
	found, err := h.Svc.SearchDestinations(r.Context(), q)
	h.destinationList(w, r, found, err)
}

func (h *Handler) destinationList(w http.ResponseWriter, r *http.Request, list []domain.Destination, err error) {
	if err != nil {
		h.fail(w, r, err)
		return
	}
	l := lang(r)
	cached(w)
	httpx.JSON(w, http.StatusOK, map[string]any{
		"destinations": mapList(list, func(d domain.Destination) destinationDTO { return toDestination(d, l) }),
	})
}

func (h *Handler) countries(w http.ResponseWriter, r *http.Request) {
	list, err := h.Svc.Countries(r.Context())
	if err != nil {
		h.fail(w, r, err)
		return
	}
	type countryDTO struct {
		ID     string   `json:"id"`
		Code   string   `json:"code"`
		Name   string   `json:"name"`
		Cities []string `json:"cities"`
	}
	l := lang(r)
	cached(w)
	httpx.JSON(w, http.StatusOK, map[string]any{"countries": mapList(list, func(c app.Country) countryDTO {
		return countryDTO{ID: c.ID, Code: c.CountryCode, Name: c.Name.In(l), Cities: mapList(c.Cities, func(t domain.Text) string { return t.In(l) })}
	})})
}

func (h *Handler) explore(w http.ResponseWriter, r *http.Request) {
	e, err := h.Svc.Explore(r.Context(), time.Now())
	if err != nil {
		h.fail(w, r, err)
		return
	}
	type regionDTO struct {
		Code   string           `json:"code"`
		Cities []destinationDTO `json:"cities"`
	}
	l := lang(r)
	toDTO := func(d domain.Destination) destinationDTO { return toDestination(d, l) }
	cached(w)
	httpx.JSON(w, http.StatusOK, map[string]any{
		"trending": mapList(e.Trending, toDTO),
		"regions": mapList(e.Regions, func(g app.WorldRegion) regionDTO {
			return regionDTO{Code: g.Code, Cities: mapList(g.Cities, toDTO)}
		}),
	})
}

// searchHit conta que alguém abriu o destino pela busca. Não diz quem: é só a contagem.
func (h *Handler) searchHit(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.Svc.AddSearchHit(r.Context(), id); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) destinations(w http.ResponseWriter, r *http.Request) {
	f := app.DestinationFilter{Limit: 100, World: r.URL.Query().Get("world") == "true", ParentID: r.URL.Query().Get("parent")}
	code, ok := countryCode(w, r)
	if !ok {
		return
	}
	f.CountryCode = code
	if f.ParentID != "" && !uuidRe.MatchString(f.ParentID) || !f.World && f.ParentID == "" && code == "" {
		invalid(w, "Informe world=true, country ou parent")
		return
	}
	list, err := h.Svc.Destinations(r.Context(), f)
	h.destinationList(w, r, list, err)
}

func (h *Handler) destination(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	d, err := h.Svc.Destination(r.Context(), id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	l := lang(r)
	cached(w)
	httpx.JSON(w, http.StatusOK, destinationDetailDTO{
		destinationDTO: toDestination(d, l),
		Climate: mapList(d.Climate, func(m domain.MonthClimate) climateDTO {
			return climateDTO{Month: m.Month, TempMinC: m.TempMinC, TempMaxC: m.TempMaxC, Rain: m.Rain, Text: m.Text.In(l)}
		}),
	})
}

func (h *Handler) places(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	limit, offset, ok := paging(w, r, 20)
	if !ok {
		return
	}
	list, total, err := h.Svc.Places(r.Context(), id, limit, offset)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	l := lang(r)
	cached(w)
	httpx.JSON(w, http.StatusOK, map[string]any{
		"total": total, "places": mapList(list, func(p domain.Place) placeDTO { return toPlace(p, l) }),
	})
}

func (h *Handler) place(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	p, err := h.Svc.Place(r.Context(), id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	l := lang(r)
	cached(w)
	httpx.JSON(w, http.StatusOK, placeDetailDTO{
		placeDTO: toPlace(p, l), DestinationName: p.DestinationName.In(l), About: p.About.In(l),
		Tips: p.Tips.In(l), SeasonMonths: p.SeasonMonths,
	})
}

// googlePhoto leva ao endereço atual de uma foto do Google, que expira e por isso não é guardado.
func (h *Handler) googlePhoto(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	n, err := strconv.Atoi(r.PathValue("n"))
	if err != nil {
		notFound(w)
		return
	}
	url, err := h.Svc.GooglePhoto(r.Context(), id, n, r.URL.Query().Get("size") == "thumb")
	if err != nil {
		h.fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=900")
	http.Redirect(w, r, url, http.StatusFound)
}

// cached deixa app e proxies reaproveitarem a leitura por pouco tempo: correção do painel
// aparece em até um minuto.
func cached(w http.ResponseWriter) { w.Header().Set("Cache-Control", "public, max-age=60") }

var (
	uuidRe    = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	countryRe = regexp.MustCompile(`^[A-Z]{2}$`)
)

func pathID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := r.PathValue("id")
	if !uuidRe.MatchString(id) {
		notFound(w)
		return "", false
	}
	return id, true
}

// countryCode lê ?country=, que é opcional.
func countryCode(w http.ResponseWriter, r *http.Request) (string, bool) {
	code := strings.ToUpper(r.URL.Query().Get("country"))
	if code != "" && !countryRe.MatchString(code) {
		invalid(w, "country é o código de 2 letras do país")
		return "", false
	}
	return code, true
}

func paging(w http.ResponseWriter, r *http.Request, size int) (limit, offset int, ok bool) {
	read := func(key string, fallback, maximum int) int {
		v := r.URL.Query().Get(key)
		if v == "" {
			return fallback
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 || n > maximum {
			return -1
		}
		return n
	}
	limit, offset = read("limit", size, 100), read("offset", 0, 100_000)
	if limit < 1 || offset < 0 {
		invalid(w, "limit vai de 1 a 100 e offset começa em 0")
		return 0, 0, false
	}
	return limit, offset, true
}

func invalid(w http.ResponseWriter, title string) {
	httpx.ErrorCode(w, http.StatusBadRequest, "invalid_request", title)
}

func notFound(w http.ResponseWriter) {
	httpx.ErrorCode(w, http.StatusNotFound, "not_found", "Não encontrado")
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, app.ErrNotFound):
		notFound(w)
	case errors.Is(err, domain.ErrInvalid):
		invalid(w, strings.ReplaceAll(err.Error(), "\n", ": "))
	case errors.Is(err, app.ErrConflict):
		httpx.ErrorCode(w, http.StatusConflict, "conflict", "Outra pessoa mudou este item. Recarregue antes de salvar")
	case errors.Is(err, app.ErrAlreadyRunning):
		httpx.ErrorCode(w, http.StatusConflict, "ingest_running", "Já existe uma carga em andamento para esta cidade")
	default:
		h.Log.ErrorContext(r.Context(), "falha em catalog", "error", err, "request_id", httpx.RequestID(r.Context()))
		httpx.ErrorCode(w, http.StatusInternalServerError, "internal", "Erro interno")
	}
}
