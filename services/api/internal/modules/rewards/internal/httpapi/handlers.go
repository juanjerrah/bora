// Package httpapi expõe pontos, nível e conquistas em /v1/rewards.
package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"bora/services/api/internal/modules/rewards/internal/app"
	"bora/services/api/internal/platform/authn"
	"bora/services/api/internal/platform/httpx"
)

// Handler traduz HTTP para o caso de uso.
type Handler struct {
	Svc *app.Service
	Log *slog.Logger
}

// Register liga a rota.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/rewards/me", authn.RequireAccount(h.me))
}

type badgeDTO struct {
	ID       string     `json:"id"`
	Progress int        `json:"progress"`
	Target   int        `json:"target"`
	EarnedAt *time.Time `json:"earned_at"`
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	p, _ := authn.FromContext(r.Context())
	v, err := h.Svc.Of(r.Context(), p.UserID)
	if err != nil {
		h.Log.ErrorContext(r.Context(), "falha em rewards", "error", err, "request_id", httpx.RequestID(r.Context()))
		httpx.ErrorCode(w, http.StatusInternalServerError, "internal", "Erro interno")
		return
	}
	var next *int
	if v.Level.Next > 0 {
		next = &v.Level.Next
	}
	badges := make([]badgeDTO, len(v.Badges))
	for i, b := range v.Badges {
		badges[i] = badgeDTO{ID: b.ID, Progress: b.Progress, Target: b.Target, EarnedAt: b.EarnedAt}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"points": v.Points(),
		"level":  map[string]any{"number": v.Level.Number, "from": v.Level.From, "next": next},
		"stats":  map[string]int{"reviews": v.Reviews, "itinerary_places": v.TripPlaces(), "countries": v.Countries},
		"badges": badges,
	})
}
