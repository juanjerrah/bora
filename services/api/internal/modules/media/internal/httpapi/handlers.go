// Package httpapi recebe e entrega as fotos em /v1/media.
package httpapi

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"bora/services/api/internal/modules/media/internal/infra"
	"bora/services/api/internal/modules/media/internal/photo"
	"bora/services/api/internal/platform/authn"
	"bora/services/api/internal/platform/httpx"
)

// uploadTime é o prazo para a foto chegar, maior que o das outras rotas: a rede de quem viaja é lenta.
const uploadTime = time.Minute

// maxUpload cobre com folga uma foto já reduzida no app.
const maxUpload = 8 << 20

const base = "/v1/media/photos"

// Handler traduz HTTP para o armazenamento.
type Handler struct {
	Store *infra.Store
	Log   *slog.Logger
}

// Register liga as rotas. Ver uma foto é aberto: o id não dá para adivinhar, e quem mostra a lista
// decide quais aparecem.
func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST "+base, authn.RequireAccount(h.upload))
	mux.HandleFunc("GET "+base+"/{id}", h.serve(false))
	mux.HandleFunc("GET "+base+"/{id}/thumb", h.serve(true))
}

type photoDTO struct {
	ID       string `json:"id"`
	URL      string `json:"url"`
	ThumbURL string `json:"thumb_url"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
}

// View monta a foto para outro módulo devolver dentro da própria resposta.
func View(f infra.File) any {
	return photoDTO{ID: f.ID, URL: base + "/" + f.ID, ThumbURL: base + "/" + f.ID + "/thumb", Width: f.Width, Height: f.Height}
}

func (h *Handler) upload(w http.ResponseWriter, r *http.Request) {
	p, _ := authn.FromContext(r.Context())
	if err := h.Store.CheckRoom(r.Context(), p.UserID); err != nil {
		h.fail(w, r, err)
		return
	}
	// Sem suporte a prazos (como nos testes), valem os do servidor.
	conn := http.NewResponseController(w)
	_ = conn.SetReadDeadline(time.Now().Add(uploadTime))
	_ = conn.SetWriteDeadline(time.Now().Add(uploadTime + 30*time.Second))
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxUpload))
	if err != nil {
		h.fail(w, r, photo.ErrInvalid) // grande demais ou cortada no caminho
		return
	}
	ready, err := photo.Process(raw)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	f, err := h.Store.Save(r.Context(), p.UserID, ready)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, View(f))
}

func (h *Handler) serve(thumb bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := httpx.PathUUID(w, r, "id")
		if !ok {
			return
		}
		b, err := h.Store.Bytes(r.Context(), id, thumb)
		if err != nil {
			h.fail(w, r, err)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Content-Length", strconv.Itoa(len(b)))
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// Um dia, e não para sempre: foto apagada precisa sumir também dos caches.
		w.Header().Set("Cache-Control", "public, max-age=86400")
		_, _ = w.Write(b)
	}
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, infra.ErrNotFound):
		httpx.NotFound(w)
	case errors.Is(err, infra.ErrTooMany):
		w.Header().Set("Retry-After", "3600")
		httpx.ErrorCode(w, http.StatusTooManyRequests, "rate_limited", "Muitas fotos enviadas. Publique uma avaliação antes de enviar mais")
	case errors.Is(err, photo.ErrInvalid):
		httpx.ErrorCode(w, http.StatusUnprocessableEntity, "invalid_image", err.Error())
	default:
		h.Log.ErrorContext(r.Context(), "falha em media", "error", err, "request_id", httpx.RequestID(r.Context()))
		httpx.ErrorCode(w, http.StatusInternalServerError, "internal", "Erro interno")
	}
}
