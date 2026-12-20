// Package httpapi expõe os casos de uso de conta em /v1/identity.
package httpapi

import (
	"errors"
	"log/slog"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"bora/services/api/internal/modules/identity/internal/app"
	"bora/services/api/internal/modules/identity/internal/domain"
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
	mux.HandleFunc("POST /v1/identity/anonymous", h.anonymous)
	mux.HandleFunc("POST /v1/identity/otp", h.requestOTP)
	mux.HandleFunc("POST /v1/identity/otp/verify", h.verifyOTP)
	mux.HandleFunc("POST /v1/identity/google", h.provider(domain.ProviderGoogle))
	mux.HandleFunc("POST /v1/identity/apple", h.provider(domain.ProviderApple))
	mux.HandleFunc("POST /v1/identity/refresh", h.refresh)
	mux.HandleFunc("POST /v1/identity/logout", h.logout)
	mux.HandleFunc("GET /v1/identity/me", authn.Require(h.me))
	mux.HandleFunc("PATCH /v1/identity/me", authn.RequireAccount(h.updateMe))
	mux.HandleFunc("DELETE /v1/identity/me", authn.RequireAccount(h.deleteMe))
}

type userDTO struct {
	ID              string    `json:"id"`
	Anonymous       bool      `json:"anonymous"`
	Name            string    `json:"name"`
	Email           *string   `json:"email"`
	Interests       []string  `json:"interests"`
	NeedsOnboarding bool      `json:"needs_onboarding"`
	Admin           bool      `json:"admin"`
	CreatedAt       time.Time `json:"created_at"`
}

type sessionDTO struct {
	AccessToken  string  `json:"access_token"`
	ExpiresIn    int     `json:"expires_in"`
	RefreshToken string  `json:"refresh_token"`
	User         userDTO `json:"user"`
}

func (h *Handler) toUser(u domain.User) userDTO {
	d := userDTO{
		ID: u.ID, Anonymous: u.Anonymous, Name: u.Name, Interests: u.Interests,
		NeedsOnboarding: u.NeedsOnboarding(), CreatedAt: u.CreatedAt.UTC(), Admin: h.Svc.IsAdmin(u),
	}
	if u.Email != "" {
		d.Email = &u.Email
	}
	if d.Interests == nil {
		d.Interests = []string{}
	}
	return d
}

func (h *Handler) session(w http.ResponseWriter, r *http.Request, status int, s app.SignedIn, err error) {
	if err != nil {
		h.fail(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	httpx.JSON(w, status, sessionDTO{
		AccessToken:  s.Tokens.Access,
		ExpiresIn:    int(s.Tokens.ExpiresIn.Seconds()),
		RefreshToken: s.Tokens.Refresh,
		User:         h.toUser(s.User),
	})
}

func (h *Handler) anonymous(w http.ResponseWriter, r *http.Request) {
	s, err := h.Svc.StartAnonymous(r.Context(), httpx.ClientIP(r))
	h.session(w, r, http.StatusCreated, s, err)
}

func (h *Handler) requestOTP(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email, Locale string }
	if !httpx.Decode(w, r, &in) {
		return
	}
	if err := h.Svc.RequestOTP(r.Context(), in.Email, in.Locale, httpx.ClientIP(r)); err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusAccepted, map[string]int{
		"resend_after": int(app.OTPResendAfter.Seconds()),
		"expires_in":   int(app.OTPTTL.Seconds()),
	})
}

var codeRe = regexp.MustCompile(`^[0-9]{6}$`)

func (h *Handler) verifyOTP(w http.ResponseWriter, r *http.Request) {
	var in struct{ Email, Code string }
	if !httpx.Decode(w, r, &in) {
		return
	}
	if !codeRe.MatchString(in.Code) {
		httpx.ErrorCode(w, http.StatusBadRequest, "invalid_request", "O código tem 6 dígitos")
		return
	}
	anon, ok := anonymousID(w, r)
	if !ok {
		return
	}
	s, err := h.Svc.VerifyOTP(r.Context(), in.Email, in.Code, anon)
	h.session(w, r, http.StatusOK, s, err)
}

func (h *Handler) provider(p domain.Provider) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			IDToken string `json:"id_token"`
			Name    string `json:"name"`
		}
		if !httpx.Decode(w, r, &in) {
			return
		}
		anon, ok := anonymousID(w, r)
		if !ok {
			return
		}
		s, err := h.Svc.SignInWith(r.Context(), p, in.IDToken, in.Name, anon)
		h.session(w, r, http.StatusOK, s, err)
	}
}

// anonymousID devolve a conta anônima a unir. Um token vencido responde 401 antes de
// gastar o código: entrar sem ele perderia em silêncio o que a pessoa já escolheu.
func anonymousID(w http.ResponseWriter, r *http.Request) (string, bool) {
	if authn.Rejected(r.Context()) {
		authn.Unauthorized(w)
		return "", false
	}
	if p, ok := authn.FromContext(r.Context()); ok && p.Anonymous {
		return p.UserID, true
	}
	return "", true
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (h *Handler) refresh(w http.ResponseWriter, r *http.Request) {
	var in refreshRequest
	if !httpx.Decode(w, r, &in) {
		return
	}
	s, err := h.Svc.Refresh(r.Context(), in.RefreshToken)
	h.session(w, r, http.StatusOK, s, err)
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	var in refreshRequest
	if !httpx.Decode(w, r, &in) {
		return
	}
	if err := h.Svc.Logout(r.Context(), in.RefreshToken); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	p, _ := authn.FromContext(r.Context())
	u, err := h.Svc.Me(r.Context(), p.UserID)
	h.user(w, r, u, err)
}

func (h *Handler) updateMe(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name      *string   `json:"name"`
		Interests *[]string `json:"interests"`
	}
	if !httpx.Decode(w, r, &in) {
		return
	}
	var interests []string
	if in.Interests != nil {
		interests = append([]string{}, *in.Interests...) // lista vazia também passa pela validação
	}
	p, _ := authn.FromContext(r.Context())
	u, err := h.Svc.UpdateProfile(r.Context(), p.UserID, in.Name, interests)
	h.user(w, r, u, err)
}

func (h *Handler) deleteMe(w http.ResponseWriter, r *http.Request) {
	p, _ := authn.FromContext(r.Context())
	if err := h.Svc.DeleteAccount(r.Context(), p.UserID); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) user(w http.ResponseWriter, r *http.Request, u domain.User, err error) {
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, h.toUser(u))
}

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	var limit app.RateLimitError
	switch {
	case errors.As(err, &limit):
		w.Header().Set("Retry-After", strconv.Itoa(int(math.Ceil(limit.RetryAfter.Seconds()))))
		httpx.ErrorCode(w, http.StatusTooManyRequests, "rate_limited", "Muitas tentativas. Espere um pouco")
	case errors.Is(err, domain.ErrEmail), errors.Is(err, domain.ErrName), errors.Is(err, domain.ErrInterests):
		httpx.ErrorCode(w, http.StatusBadRequest, "invalid_request", err.Error())
	case errors.Is(err, app.ErrOTPWrong):
		httpx.ErrorCode(w, http.StatusUnprocessableEntity, "otp_invalid", "Código incorreto")
	case errors.Is(err, app.ErrOTPExpired):
		httpx.ErrorCode(w, http.StatusUnprocessableEntity, "otp_expired", "Código vencido. Peça outro")
	case errors.Is(err, app.ErrIDToken):
		h.Log.WarnContext(r.Context(), "ID token recusado", "error", err, "request_id", httpx.RequestID(r.Context()))
		httpx.ErrorCode(w, http.StatusUnprocessableEntity, "invalid_token", "Não foi possível confirmar o login")
	case errors.Is(err, app.ErrProviderUnavailable):
		h.Log.WarnContext(r.Context(), "provedor de login indisponível", "error", err, "request_id", httpx.RequestID(r.Context()))
		httpx.ErrorCode(w, http.StatusServiceUnavailable, "provider_unavailable", "Login indisponível agora")
	case errors.Is(err, app.ErrSession), errors.Is(err, app.ErrUserNotFound):
		authn.Unauthorized(w)
	default:
		h.Log.ErrorContext(r.Context(), "falha em identity", "error", err, "request_id", httpx.RequestID(r.Context()))
		httpx.ErrorCode(w, http.StatusInternalServerError, "internal", "Erro interno")
	}
}
