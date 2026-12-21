// Package httpapi expõe o roteiro em /v1/itinerary. Todas as rotas pedem conta (P-07).
package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"bora/services/api/internal/modules/itinerary/internal/app"
	"bora/services/api/internal/modules/itinerary/internal/domain"
	"bora/services/api/internal/platform/authn"
	"bora/services/api/internal/platform/httpx"
)

// Handler traduz HTTP para os casos de uso.
type Handler struct {
	Svc *app.Service
	Log *slog.Logger
}

// Register liga as rotas. O roteiro é identificado pelo destino, porque há um por destino (P-05).
func (h *Handler) Register(mux *http.ServeMux) {
	const base = "/v1/itinerary/itineraries"
	mux.HandleFunc("GET "+base, authn.RequireAccount(h.list))
	mux.HandleFunc("GET "+base+"/{destination_id}", authn.RequireAccount(h.get))
	mux.HandleFunc("PUT "+base+"/{destination_id}/trip", authn.RequireAccount(h.refine))
	mux.HandleFunc("PUT "+base+"/{destination_id}/plan", authn.RequireAccount(h.arrange))
	mux.HandleFunc("POST "+base+"/{destination_id}/days", authn.RequireAccount(h.addDay))
	mux.HandleFunc("DELETE "+base+"/{destination_id}/days/{day}", authn.RequireAccount(h.removeDay))
	mux.HandleFunc("PUT "+base+"/{destination_id}/items/{place_id}", authn.RequireAccount(h.moveItem))
	mux.HandleFunc("DELETE "+base+"/{destination_id}/items/{place_id}", authn.RequireAccount(h.removeItem))
}

type summaryDTO struct {
	ID               string `json:"id"`
	Destination      any    `json:"destination"`
	Days             int    `json:"days"`
	PlacesCount      int    `json:"places_count"`
	UnscheduledCount int    `json:"unscheduled_count"`
}

type itemDTO struct {
	Day    *int    `json:"day"`
	Period *string `json:"period"`
	Place  any     `json:"place"`
}

type itineraryDTO struct {
	ID          string    `json:"id"`
	Destination any       `json:"destination"`
	Days        int       `json:"days"`
	Month       *int      `json:"month"`
	FreeTime    *string   `json:"free_time"`
	Items       []itemDTO `json:"items"`
}

func toDTO(v app.View) itineraryDTO {
	out := itineraryDTO{ID: v.ID, Destination: v.Destination, Days: v.Days, Items: make([]itemDTO, len(v.Items))}
	if v.Month > 0 {
		out.Month, out.FreeTime = &v.Month, &v.FreeTime
	}
	for i, item := range v.Items {
		out.Items[i].Place = item.Place
		if item.Day > 0 {
			out.Items[i].Day, out.Items[i].Period = &item.Day, &item.Period
		}
	}
	return out
}

func userID(r *http.Request) string {
	p, _ := authn.FromContext(r.Context())
	return p.UserID
}

func lang(r *http.Request) string { return r.URL.Query().Get("lang") }

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	list, err := h.Svc.List(r.Context(), userID(r), lang(r))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := make([]summaryDTO, len(list))
	for i, it := range list {
		out[i] = summaryDTO{ID: it.ID, Destination: it.Destination, Days: it.Days, PlacesCount: len(it.Items)}
		for _, item := range it.Items {
			if item.Day == 0 {
				out[i].UnscheduledCount++
			}
		}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"itineraries": out})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	destinationID, ok := httpx.PathUUID(w, r, "destination_id")
	if !ok {
		return
	}
	v, err := h.Svc.Get(r.Context(), userID(r), destinationID, lang(r))
	h.respond(w, r, v, err)
}

func (h *Handler) respond(w http.ResponseWriter, r *http.Request, v app.View, err error) {
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toDTO(v))
}

func (h *Handler) change(w http.ResponseWriter, r *http.Request, change func(*domain.Itinerary) error) {
	destinationID, ok := httpx.PathUUID(w, r, "destination_id")
	if !ok {
		return
	}
	v, err := h.Svc.Change(r.Context(), userID(r), destinationID, lang(r), change)
	h.respond(w, r, v, err)
}

func (h *Handler) refine(w http.ResponseWriter, r *http.Request) {
	destinationID, ok := httpx.PathUUID(w, r, "destination_id")
	if !ok {
		return
	}
	var body struct {
		Month    int    `json:"month"`
		Days     int    `json:"days"`
		FreeTime string `json:"free_time"`
		Changes  []struct {
			Remove string `json:"remove"`
			Add    string `json:"add"`
		} `json:"changes"`
		Plan []stopDTO `json:"plan"`
	}
	if !httpx.Decode(w, r, &body) {
		return
	}
	plan, ok := toPlan(body.Plan)
	if !ok {
		h.fail(w, r, domain.ErrInvalid)
		return
	}
	t := domain.Trip{Month: body.Month, Days: body.Days, FreeTime: body.FreeTime, Changes: make([]domain.Change, len(body.Changes)), Plan: plan}
	for i, c := range body.Changes {
		for _, id := range []string{c.Remove, c.Add} {
			if id != "" && !httpx.IsUUID(id) {
				h.fail(w, r, domain.ErrInvalid)
				return
			}
		}
		t.Changes[i] = domain.Change(c)
	}
	v, err := h.Svc.Refine(r.Context(), userID(r), destinationID, lang(r), t)
	h.respond(w, r, v, err)
}

// stopDTO é um passeio num dia do plano.
type stopDTO struct {
	PlaceID string `json:"place_id"`
	Day     int    `json:"day"`
	Period  string `json:"period"`
}

// toPlan converte o plano do corpo. Sem plano no corpo, devolve nil: os dias ficam como estão.
func toPlan(list []stopDTO) ([]domain.Item, bool) {
	if list == nil {
		return nil, true
	}
	plan := make([]domain.Item, len(list))
	for i, s := range list {
		if !httpx.IsUUID(s.PlaceID) {
			return nil, false
		}
		plan[i] = domain.Item(s)
	}
	return plan, true
}

func (h *Handler) arrange(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Plan []stopDTO `json:"plan"`
	}
	if !httpx.Decode(w, r, &body) {
		return
	}
	plan, ok := toPlan(body.Plan)
	if !ok || plan == nil {
		h.fail(w, r, domain.ErrInvalid)
		return
	}
	h.change(w, r, func(it *domain.Itinerary) error { return it.Arrange(plan) })
}

func (h *Handler) addDay(w http.ResponseWriter, r *http.Request) {
	h.change(w, r, (*domain.Itinerary).AddDay)
}

func (h *Handler) removeDay(w http.ResponseWriter, r *http.Request) {
	day, err := strconv.Atoi(r.PathValue("day"))
	if err != nil {
		httpx.NotFound(w)
		return
	}
	h.change(w, r, func(it *domain.Itinerary) error { return it.RemoveDay(day) })
}

func (h *Handler) removeItem(w http.ResponseWriter, r *http.Request) {
	placeID, ok := httpx.PathUUID(w, r, "place_id")
	if !ok {
		return
	}
	h.change(w, r, func(it *domain.Itinerary) error {
		it.Remove(placeID)
		return nil
	})
}

func (h *Handler) moveItem(w http.ResponseWriter, r *http.Request) {
	destinationID, ok := httpx.PathUUID(w, r, "destination_id")
	if !ok {
		return
	}
	placeID, ok := httpx.PathUUID(w, r, "place_id")
	if !ok {
		return
	}
	var body struct {
		Day    *int   `json:"day"`
		Period string `json:"period"`
		Index  *int   `json:"index"`
	}
	if !httpx.Decode(w, r, &body) {
		return
	}
	m := domain.Move{Period: body.Period, Index: body.Index}
	if body.Day != nil {
		if *body.Day < 1 { // 0 é "sem dia" só por dentro; na API, sem dia é null
			h.fail(w, r, domain.ErrInvalid)
			return
		}
		m.Day = *body.Day
	}
	v, err := h.Svc.MoveItem(r.Context(), userID(r), destinationID, placeID, lang(r), m)
	h.respond(w, r, v, err)
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		httpx.NotFound(w)
	case errors.Is(err, domain.ErrInvalid):
		httpx.ErrorCode(w, http.StatusBadRequest, "invalid_request", err.Error())
	default:
		h.Log.ErrorContext(r.Context(), "falha em itinerary", "error", err, "request_id", httpx.RequestID(r.Context()))
		httpx.ErrorCode(w, http.StatusInternalServerError, "internal", "Erro interno")
	}
}
