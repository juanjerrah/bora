// Package httpapi expõe o Refinar em /v1/refine. Pede conta (P-07).
package httpapi

import (
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"

	"bora/services/api/internal/modules/refine/internal/app"
	"bora/services/api/internal/modules/refine/internal/domain"
	"bora/services/api/internal/platform/authn"
	"bora/services/api/internal/platform/httpx"
)

// Handler traduz HTTP para os casos de uso.
type Handler struct {
	Svc *app.Service
	Log *slog.Logger
}

// Register liga as rotas.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/refine/itineraries/{destination_id}", authn.RequireAccount(h.analyze))
}

type itemDTO struct {
	Place          any    `json:"place"`
	Status         string `json:"status"`
	Reason         string `json:"reason"`
	ReasonText     string `json:"reason_text"`
	SeasonMonths   []int  `json:"season_months"`
	SuggestedMonth *int   `json:"suggested_month"`
	Alternative    any    `json:"alternative"`
}

type capacityDTO struct {
	DaysNeeded int `json:"days_needed"`
	FreeDays   int `json:"free_days"`
}

type stopDTO struct {
	PlaceID string `json:"place_id"`
	Day     int    `json:"day"`
	Period  string `json:"period"`
}

type analysisDTO struct {
	Items       []itemDTO   `json:"items"`
	Capacity    capacityDTO `json:"capacity"`
	Suggestions []any       `json:"suggestions"`
	Plan        []stopDTO   `json:"plan"`
}

func toDTO(a domain.Analysis) analysisDTO {
	out := analysisDTO{Items: make([]itemDTO, len(a.Items)), Capacity: capacityDTO(a.Capacity), Suggestions: make([]any, len(a.Suggestions)),
		Plan: make([]stopDTO, len(a.Plan))}
	for i, s := range a.Plan {
		out.Plan[i] = stopDTO(s)
	}
	for i, item := range a.Items {
		dto := itemDTO{Place: item.View, Status: item.Status, Reason: item.Reason, ReasonText: item.Text, SeasonMonths: item.SeasonMonths}
		if item.SuggestedMonth > 0 {
			dto.SuggestedMonth = &item.SuggestedMonth
		}
		if item.Alternative != nil {
			dto.Alternative = item.Alternative.View
		}
		out.Items[i] = dto
	}
	for i, p := range a.Suggestions {
		out.Suggestions[i] = p.View
	}
	return out
}

func (h *Handler) analyze(w http.ResponseWriter, r *http.Request) {
	destinationID, ok := httpx.PathUUID(w, r, "destination_id")
	if !ok {
		return
	}
	who, _ := authn.FromContext(r.Context())
	q := r.URL.Query()
	a, err := h.Svc.Analyze(r.Context(), app.Request{
		UserID: who.UserID, DestinationID: destinationID, Lang: q.Get("lang"),
		Trip:   domain.Trip{Month: number(q, "month"), Days: number(q, "days"), FreeTime: q.Get("free_time")},
		Remove: q["remove"], Add: q["add"],
	})
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toDTO(a))
}

// number lê um número da URL. Ausente ou errado vira 0, que o domínio recusa.
func number(q url.Values, key string) int {
	n, err := strconv.Atoi(q.Get(key))
	if err != nil {
		return 0
	}
	return n
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		httpx.NotFound(w)
	case errors.Is(err, domain.ErrInvalid):
		httpx.ErrorCode(w, http.StatusBadRequest, "invalid_request", err.Error())
	default:
		h.Log.ErrorContext(r.Context(), "falha em refine", "error", err, "request_id", httpx.RequestID(r.Context()))
		httpx.ErrorCode(w, http.StatusInternalServerError, "internal", "Erro interno")
	}
}
