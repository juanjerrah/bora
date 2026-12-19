package httpapi

import (
	"net/http"
	"slices"
	"time"

	"bora/services/api/internal/modules/catalog/internal/app"
	"bora/services/api/internal/modules/catalog/internal/domain"
	"bora/services/api/internal/platform/authn"
	"bora/services/api/internal/platform/httpx"
)

type jobDTO struct {
	ID           string     `json:"id"`
	Status       string     `json:"status"`
	Target       int        `json:"target"`
	Model        string     `json:"model"`
	InputTokens  int64      `json:"input_tokens"`
	OutputTokens int64      `json:"output_tokens"`
	Total        int        `json:"tasks_total"`
	Done         int        `json:"tasks_done"`
	Failed       int        `json:"tasks_failed"`
	Errors       []string   `json:"errors"`
	CreatedAt    time.Time  `json:"created_at"`
	FinishedAt   *time.Time `json:"finished_at"`
}

// destinationEdit é o que o painel muda numa cidade.
type destinationEdit struct {
	Name        domain.Text `json:"name"`
	Tagline     domain.Text `json:"tagline"`
	Popularity  int         `json:"popularity"`
	CountryRank *int        `json:"country_rank"`
	WorldRank   *int        `json:"world_rank"`
	Status      string      `json:"status"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

type adminDestinationDTO struct {
	ID          string                `json:"id"`
	Slug        string                `json:"slug"`
	CountryName string                `json:"country_name"`
	Climate     []domain.MonthClimate `json:"climate"`
	Drafts      int                   `json:"drafts"`
	Approved    int                   `json:"approved"`
	Rejected    int                   `json:"rejected"`
	LastJob     *jobDTO               `json:"last_job"`
	destinationEdit
}

func toAdminDestination(d app.AdminDestination) adminDestinationDTO {
	out := adminDestinationDTO{
		ID: d.ID, Slug: d.Slug, CountryName: d.CountryName.In(domain.PT), Climate: d.Climate,
		Drafts: d.Drafts, Approved: d.Approved, Rejected: d.Rejected,
		destinationEdit: destinationEdit{
			Name: d.Name, Tagline: full(d.Tagline), Popularity: d.Popularity, CountryRank: d.CountryRank,
			WorldRank: d.WorldRank, Status: d.Status, UpdatedAt: d.UpdatedAt,
		},
	}
	if d.LastJob != nil {
		j := jobDTO(*d.LastJob)
		out.LastJob = &j
	}
	return out
}

// full garante a chave dos três idiomas, para o painel não tratar ausência.
func full(t domain.Text) domain.Text {
	out := domain.Text{}
	for _, l := range domain.Langs {
		out[l] = t[l]
	}
	return out
}

func fullList(t domain.TextList) domain.TextList {
	out := domain.TextList{}
	for _, l := range domain.Langs {
		out[l] = slices.Concat([]string{}, t[l])
	}
	return out
}

// placeEdit é o que o painel muda num passeio.
type placeEdit struct {
	Name         domain.Text           `json:"name"`
	Kind         domain.Text           `json:"kind"`
	Neighborhood string                `json:"neighborhood"`
	Categories   []string              `json:"categories"`
	Description  domain.Text           `json:"description"`
	About        domain.Text           `json:"about"`
	Tips         domain.TextList       `json:"tips"`
	Geo          *domain.Point         `json:"geo"`
	DurationMin  int                   `json:"duration_min"`
	DurationMax  int                   `json:"duration_max"`
	BestTime     string                `json:"best_time"`
	FullDay      bool                  `json:"full_day"`
	SeasonMonths []int                 `json:"season_months"`
	PeriodFit    map[string]domain.Fit `json:"period_fit"`
	Alternatives []string              `json:"alternatives"`
	Popularity   int                   `json:"popularity"`
	UpdatedAt    time.Time             `json:"updated_at"`
}

type adminPlaceDTO struct {
	ID                string         `json:"id"`
	DestinationID     string         `json:"destination_id"`
	DestinationName   string         `json:"destination_name"`
	Slug              string         `json:"slug"`
	Status            string         `json:"status"`
	WikipediaTitle    string         `json:"wikipedia_title"`
	Sources           domain.Sources `json:"sources"`
	TranslationSample bool           `json:"translation_sample"`
	Warnings          []string       `json:"warnings"`
	Photos            []photoDTO     `json:"photos"`
	placeEdit
}

func toAdminPlace(p domain.Place) adminPlaceDTO {
	fit := map[string]domain.Fit{}
	for k, f := range p.PeriodFit {
		fit[k] = domain.Fit{Status: f.Status, Reason: full(f.Reason)}
	}
	return adminPlaceDTO{
		ID: p.ID, DestinationID: p.DestinationID, DestinationName: p.DestinationName.In(domain.PT), Slug: p.Slug, Status: p.Status,
		WikipediaTitle: p.WikipediaTitle, Sources: p.Sources, TranslationSample: p.TranslationSample,
		Warnings: p.Warnings(), Photos: toPhotos(p.Photos),
		placeEdit: placeEdit{
			Name: full(p.Name), Kind: full(p.Kind), Neighborhood: p.Neighborhood, Categories: p.Categories,
			Description: full(p.Description), About: full(p.About), Tips: fullList(p.Tips), Geo: p.Geo,
			DurationMin: p.DurationMin, DurationMax: p.DurationMax, BestTime: p.BestTime, FullDay: p.FullDay,
			SeasonMonths: p.SeasonMonths, PeriodFit: fit, Alternatives: p.Alternatives,
			Popularity: p.Popularity, UpdatedAt: p.UpdatedAt,
		},
	}
}

func (h *Handler) adminDestinations(w http.ResponseWriter, r *http.Request) {
	list, err := h.Svc.AdminDestinations(r.Context())
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"destinations": mapList(list, toAdminDestination)})
}

func (h *Handler) adminDestination(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		h.writeDestination(w, r, http.StatusOK, id)
	}
}

func (h *Handler) writeDestination(w http.ResponseWriter, r *http.Request, status int, id string) {
	d, err := h.Svc.AdminDestination(r.Context(), id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, status, toAdminDestination(d))
}

func (h *Handler) saveDestination(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	var in destinationEdit
	if !ok || !httpx.Decode(w, r, &in) {
		return
	}
	err := h.Svc.UpdateDestination(r.Context(), domain.Destination{
		ID: id, Name: in.Name, Tagline: in.Tagline, Popularity: in.Popularity, CountryRank: in.CountryRank,
		WorldRank: in.WorldRank, Status: in.Status, UpdatedAt: in.UpdatedAt,
	})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	h.writeDestination(w, r, http.StatusOK, id)
}

func (h *Handler) ingest(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	var in struct {
		Places int `json:"places"`
	}
	if !ok || !httpx.Decode(w, r, &in) {
		return
	}
	p, _ := authn.FromContext(r.Context())
	if err := h.Svc.RequestIngest(r.Context(), id, p.UserID, in.Places); err != nil {
		h.fail(w, r, err)
		return
	}
	h.writeDestination(w, r, http.StatusAccepted, id)
}

func (h *Handler) adminPlaces(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := app.PlaceFilter{DestinationID: q.Get("destination"), Status: q.Get("status"), Sample: q.Get("sample") == "true"}
	if f.DestinationID != "" && !uuidRe.MatchString(f.DestinationID) {
		invalid(w, "destination inválido")
		return
	}
	var ok bool
	if f.Limit, f.Offset, ok = paging(w, r, 100); !ok {
		return
	}
	list, total, err := h.Svc.AdminPlaces(r.Context(), f)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"total": total, "places": mapList(list, toAdminPlace)})
}

func (h *Handler) adminPlace(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		h.writePlace(w, r, id)
	}
}

func (h *Handler) writePlace(w http.ResponseWriter, r *http.Request, id string) {
	p, err := h.Svc.AdminPlace(r.Context(), id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toAdminPlace(p))
}

func (h *Handler) savePlace(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	var in placeEdit
	if !ok || !httpx.Decode(w, r, &in) {
		return
	}
	err := h.Svc.UpdatePlace(r.Context(), domain.Place{
		ID: id, Name: in.Name, Kind: in.Kind, Neighborhood: in.Neighborhood, Categories: in.Categories,
		Description: in.Description, About: in.About, Tips: in.Tips, Geo: in.Geo,
		DurationMin: in.DurationMin, DurationMax: in.DurationMax, BestTime: in.BestTime, FullDay: in.FullDay,
		SeasonMonths: in.SeasonMonths, PeriodFit: in.PeriodFit, Alternatives: in.Alternatives,
		Popularity: in.Popularity, UpdatedAt: in.UpdatedAt,
	})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	h.writePlace(w, r, id)
}

func (h *Handler) reviewPlace(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	var in struct {
		Status string `json:"status"`
	}
	if !ok || !httpx.Decode(w, r, &in) {
		return
	}
	p, _ := authn.FromContext(r.Context())
	if err := h.Svc.Review(r.Context(), id, in.Status, p.UserID); err != nil {
		h.fail(w, r, err)
		return
	}
	h.writePlace(w, r, id)
}

func (h *Handler) savePhotos(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	var in struct {
		PhotoIDs []string `json:"photo_ids"`
	}
	if !ok || !httpx.Decode(w, r, &in) {
		return
	}
	if slices.ContainsFunc(in.PhotoIDs, func(s string) bool { return !uuidRe.MatchString(s) }) {
		invalid(w, "photo_ids inválido")
		return
	}
	if err := h.Svc.SetPlacePhotos(r.Context(), id, in.PhotoIDs); err != nil {
		h.fail(w, r, err)
		return
	}
	h.writePlace(w, r, id)
}
