// Package httpapi expõe as avaliações em /v1/reviews.
package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"bora/services/api/internal/modules/reviews/internal/app"
	"bora/services/api/internal/modules/reviews/internal/domain"
	"bora/services/api/internal/platform/authn"
	"bora/services/api/internal/platform/httpx"
)

// Handler traduz HTTP para os casos de uso.
type Handler struct {
	Svc *app.Service
	Log *slog.Logger
}

// Register liga as rotas. Ler aceita conta anônima; avaliar, votar e denunciar pedem conta.
func (h *Handler) Register(mux *http.ServeMux) {
	const base = "/v1/reviews"
	mux.HandleFunc("GET "+base+"/places/{place_id}", authn.Require(h.list))
	mux.HandleFunc("GET "+base+"/places/{place_id}/mine", authn.RequireAccount(h.mine))
	mux.HandleFunc("PUT "+base+"/places/{place_id}/mine", authn.RequireAccount(h.save))
	mux.HandleFunc("DELETE "+base+"/places/{place_id}/mine", authn.RequireAccount(h.remove))
	mux.HandleFunc("GET "+base+"/mine", authn.RequireAccount(h.allMine))
	mux.HandleFunc("PUT "+base+"/{id}/helpful", authn.RequireAccount(h.vote(true)))
	mux.HandleFunc("DELETE "+base+"/{id}/helpful", authn.RequireAccount(h.vote(false)))
	mux.HandleFunc("PUT "+base+"/{id}/report", authn.RequireAccount(h.report))
	mux.HandleFunc("GET "+base+"/admin/queue", authn.RequireAdmin(h.queue))
	mux.HandleFunc("PUT "+base+"/admin/{id}/status", authn.RequireAdmin(h.moderate))
}

type reviewDTO struct {
	ID           string    `json:"id"`
	PlaceID      string    `json:"place_id"`
	Author       string    `json:"author"`
	Mine         bool      `json:"mine"`
	Rating       int       `json:"rating"`
	Tags         []string  `json:"tags"`
	Text         string    `json:"text"`
	Photos       []any     `json:"photos"`
	Status       string    `json:"status"`
	HelpfulCount int       `json:"helpful_count"`
	Helpful      bool      `json:"helpful"`
	CreatedAt    time.Time `json:"created_at"`
}

func toDTO(v app.View, viewerID string) reviewDTO {
	return reviewDTO{
		ID: v.ID, PlaceID: v.PlaceID, Author: v.Author, Mine: v.UserID == viewerID, Rating: v.Rating, Tags: v.Tags, Text: v.Text,
		Photos: v.Photos, Status: v.Status, HelpfulCount: v.Helpful, Helpful: v.HelpfulByMe, CreatedAt: v.CreatedAt.UTC(),
	}
}

func userID(r *http.Request) string {
	p, _ := authn.FromContext(r.Context())
	return p.UserID
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	placeID, ok := httpx.PathUUID(w, r, "place_id")
	if !ok {
		return
	}
	limit, offset, ok := paging(w, r)
	if !ok {
		return
	}
	filter := app.All
	if f := r.URL.Query().Get("filter"); f != "" {
		filter = app.Filter(f)
	}
	me := userID(r)
	page, err := h.Svc.Place(r.Context(), placeID, me, filter, limit, offset)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := make([]reviewDTO, len(page.Reviews))
	for i, v := range page.Reviews {
		out[i] = toDTO(v, me)
	}
	var avg *float64
	if page.Count > 0 {
		avg = &page.Average
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"summary": map[string]any{"average": avg, "count": page.Count, "stars": page.Stars},
		"total":   page.Total,
		"reviews": out,
	})
}

func (h *Handler) mine(w http.ResponseWriter, r *http.Request) {
	placeID, ok := httpx.PathUUID(w, r, "place_id")
	if !ok {
		return
	}
	v, found, err := h.Svc.Mine(r.Context(), userID(r), placeID)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	var out *reviewDTO
	if found {
		d := toDTO(v, v.UserID)
		out = &d
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"review": out})
}

func (h *Handler) allMine(w http.ResponseWriter, r *http.Request) {
	list, err := h.Svc.Store.ByUser(r.Context(), userID(r))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	type myReviewDTO struct {
		PlaceID string `json:"place_id"`
		Rating  int    `json:"rating"`
	}
	out := make([]myReviewDTO, len(list))
	for i, v := range list {
		out[i] = myReviewDTO{PlaceID: v.PlaceID, Rating: v.Rating}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"reviews": out})
}

func (h *Handler) save(w http.ResponseWriter, r *http.Request) {
	placeID, ok := httpx.PathUUID(w, r, "place_id")
	if !ok {
		return
	}
	var in struct {
		Rating   int      `json:"rating"`
		Tags     []string `json:"tags"`
		Text     string   `json:"text"`
		PhotoIDs []string `json:"photo_ids"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	for _, id := range in.PhotoIDs {
		if !httpx.IsUUID(id) {
			h.fail(w, r, domain.ErrInvalid)
			return
		}
	}
	v, err := h.Svc.Save(r.Context(), userID(r), placeID, domain.Draft(in))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toDTO(v, v.UserID))
}

func (h *Handler) remove(w http.ResponseWriter, r *http.Request) {
	if placeID, ok := httpx.PathUUID(w, r, "place_id"); ok {
		h.done(w, r, h.Svc.Delete(r.Context(), userID(r), placeID))
	}
}

func (h *Handler) vote(on bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if id, ok := httpx.PathUUID(w, r, "id"); ok {
			h.done(w, r, h.Svc.Store.Vote(r.Context(), id, userID(r), on))
		}
	}
}

func (h *Handler) report(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathUUID(w, r, "id")
	if !ok {
		return
	}
	var in struct{ Reason string }
	if httpx.Decode(w, r, &in) {
		h.done(w, r, h.Svc.Report(r.Context(), id, userID(r), in.Reason))
	}
}

func (h *Handler) queue(w http.ResponseWriter, r *http.Request) {
	limit, offset, ok := paging(w, r)
	if !ok {
		return
	}
	list, total, err := h.Svc.Queue(r.Context(), r.URL.Query().Get("lang"), limit, offset)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	type queuedDTO struct {
		reviewDTO
		Place   any            `json:"place"`
		Reports map[string]int `json:"reports"`
	}
	out := make([]queuedDTO, len(list))
	for i, q := range list {
		out[i] = queuedDTO{reviewDTO: toDTO(q.View, userID(r)), Place: q.Place, Reports: q.Reports}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"total": total, "reviews": out})
}

func (h *Handler) moderate(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathUUID(w, r, "id")
	if !ok {
		return
	}
	var in struct{ Status string }
	if httpx.Decode(w, r, &in) {
		h.done(w, r, h.Svc.Moderate(r.Context(), id, in.Status))
	}
}

func paging(w http.ResponseWriter, r *http.Request) (limit, offset int, ok bool) {
	limit = 20
	var errLimit, errOffset error
	if v := r.URL.Query().Get("limit"); v != "" {
		limit, errLimit = strconv.Atoi(v)
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		offset, errOffset = strconv.Atoi(v)
	}
	if errLimit != nil || errOffset != nil || limit < 1 || limit > 100 || offset < 0 || offset > 100_000 {
		httpx.ErrorCode(w, http.StatusBadRequest, "invalid_request", "limit vai de 1 a 100 e offset começa em 0")
		return 0, 0, false
	}
	return limit, offset, true
}

func (h *Handler) done(w http.ResponseWriter, r *http.Request, err error) {
	if err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		httpx.NotFound(w)
	case errors.Is(err, domain.ErrInvalid):
		httpx.ErrorCode(w, http.StatusBadRequest, "invalid_request", err.Error())
	case errors.Is(err, domain.ErrNoAccount):
		authn.Unauthorized(w)
	case errors.Is(err, domain.ErrDailyLimit):
		w.Header().Set("Retry-After", "3600")
		httpx.ErrorCode(w, http.StatusTooManyRequests, "rate_limited", "Muitas avaliações em um dia. Tente amanhã")
	default:
		h.Log.ErrorContext(r.Context(), "falha em reviews", "error", err, "request_id", httpx.RequestID(r.Context()))
		httpx.ErrorCode(w, http.StatusInternalServerError, "internal", "Erro interno")
	}
}
