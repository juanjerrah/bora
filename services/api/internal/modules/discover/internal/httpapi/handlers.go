// Package httpapi expõe o baralho em /v1/discover. Funciona também com conta anônima (P-07).
package httpapi

import (
	"errors"
	"log/slog"
	"net/http"

	"bora/services/api/internal/modules/discover/internal/app"
	"bora/services/api/internal/modules/discover/internal/domain"
	"bora/services/api/internal/platform/authn"
	"bora/services/api/internal/platform/httpx"
)

// batch é quantos passeios vão por vez (RNF-02); o app pede mais quando o baralho está no fim.
const batch = 20

// Handler traduz HTTP para os casos de uso.
type Handler struct {
	Svc *app.Service
	Log *slog.Logger
}

// Register liga as rotas.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/discover/decks/{destination_id}", authn.Require(h.deck))
	mux.HandleFunc("POST /v1/discover/decks/{destination_id}/load", authn.Require(h.load))
	mux.HandleFunc("POST /v1/discover/decks/{destination_id}/restart", authn.Require(h.restart))
	mux.HandleFunc("GET /v1/discover/swipes/{place_id}", authn.Require(h.decision))
	mux.HandleFunc("PUT /v1/discover/swipes/{place_id}", authn.Require(h.decide))
	mux.HandleFunc("DELETE /v1/discover/swipes/{place_id}", authn.Require(h.undo))
}

func userID(r *http.Request) string {
	p, _ := authn.FromContext(r.Context())
	return p.UserID
}

func (h *Handler) deck(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathUUID(w, r, "destination_id")
	if !ok {
		return
	}
	d, err := h.Svc.Deck(r.Context(), userID(r), id, r.URL.Query().Get("lang"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	places := make([]any, min(len(d.Places), batch))
	for i := range places {
		places[i] = d.Places[i].View
	}
	out := map[string]any{
		"total": d.Total, "seen": d.Seen, "added": d.Added, "skipped": d.Skipped, "places": places,
	}
	if l := d.Loading; l.Status != "" {
		loading := map[string]string{"status": l.Status}
		if l.Stage != "" {
			loading["stage"] = l.Stage
		}
		out["loading"] = loading
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) load(w http.ResponseWriter, r *http.Request) {
	if id, ok := httpx.PathUUID(w, r, "destination_id"); ok {
		h.done(w, r, h.Svc.Load(r.Context(), userID(r), id))
	}
}

func (h *Handler) restart(w http.ResponseWriter, r *http.Request) {
	if id, ok := httpx.PathUUID(w, r, "destination_id"); ok {
		h.done(w, r, h.Svc.Restart(r.Context(), userID(r), id))
	}
}

func (h *Handler) decision(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathUUID(w, r, "place_id")
	if !ok {
		return
	}
	decision, err := h.Svc.Decision(r.Context(), userID(r), id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	out := map[string]any{"decision": nil}
	if decision != "" {
		out["decision"] = decision
	}
	httpx.JSON(w, http.StatusOK, out)
}

func (h *Handler) decide(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathUUID(w, r, "place_id")
	if !ok {
		return
	}
	var body struct {
		Decision string `json:"decision"`
	}
	if httpx.Decode(w, r, &body) {
		h.done(w, r, h.Svc.Decide(r.Context(), userID(r), id, body.Decision))
	}
}

func (h *Handler) undo(w http.ResponseWriter, r *http.Request) {
	if id, ok := httpx.PathUUID(w, r, "place_id"); ok {
		h.done(w, r, h.Svc.Undo(r.Context(), userID(r), id))
	}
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
		httpx.ErrorCode(w, http.StatusBadRequest, "invalid_request", "decision é add ou skip")
	case errors.Is(err, domain.ErrBusy):
		httpx.ErrorCode(w, http.StatusTooManyRequests, "daily_limit", "Muitas cidades novas hoje. Tente de novo amanhã")
	default:
		h.Log.ErrorContext(r.Context(), "falha em discover", "error", err, "request_id", httpx.RequestID(r.Context()))
		httpx.ErrorCode(w, http.StatusInternalServerError, "internal", "Erro interno")
	}
}
