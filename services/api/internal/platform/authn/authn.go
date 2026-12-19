// Package authn leva a identidade de quem chama no contexto da requisição.
// Quem emite e verifica o token é o módulo identity; os demais só leem o Principal.
package authn

import (
	"context"
	"net/http"
	"strings"

	"bora/services/api/internal/platform/httpx"
)

// Principal é quem fez a requisição.
type Principal struct {
	UserID string
	// Anonymous marca a conta criada por "Explorar sem conta" (P-07).
	Anonymous bool
	// Admin marca quem revisa o catálogo no painel (P-19). Vem de ADMIN_EMAILS.
	Admin bool
}

// Verifier confere um token de acesso.
type Verifier interface {
	VerifyAccess(token string) (Principal, error)
}

type ctxKey int

const (
	principalKey ctxKey = iota
	rejectedKey
)

// WithPrincipal guarda o Principal no contexto.
func WithPrincipal(ctx context.Context, p Principal) context.Context {
	return context.WithValue(ctx, principalKey, p)
}

// FromContext devolve o Principal, se a requisição trouxe um token válido.
func FromContext(ctx context.Context) (Principal, bool) {
	p, ok := ctx.Value(principalKey).(Principal)
	return p, ok
}

// Rejected informa que a requisição trouxe um token, mas ele não vale mais.
// Rotas em que o token é opcional usam isto para não tratar a pessoa como nova.
func Rejected(ctx context.Context) bool {
	v, _ := ctx.Value(rejectedKey).(bool)
	return v
}

// Middleware lê "Authorization: Bearer". Não barra ninguém: quem exige login é Require.
func Middleware(v Verifier) httpx.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" {
				next.ServeHTTP(w, r)
				return
			}
			ctx := r.Context()
			scheme, token, _ := strings.Cut(header, " ")
			p, err := Principal{}, error(nil)
			if strings.EqualFold(scheme, "Bearer") {
				p, err = v.VerifyAccess(strings.TrimSpace(token))
			}
			if err != nil || p.UserID == "" {
				ctx = context.WithValue(ctx, rejectedKey, true)
			} else {
				ctx = WithPrincipal(ctx, p)
			}
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// Require responde 401 se não houver token válido. Conta anônima passa.
func Require(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := FromContext(r.Context()); !ok {
			Unauthorized(w)
			return
		}
		next(w, r)
	}
}

// RequireAccount exige conta de verdade: anônima recebe 403 com o código
// "account_required", que o app usa para mostrar o convite ao login (P-07).
func RequireAccount(next http.HandlerFunc) http.HandlerFunc {
	return Require(func(w http.ResponseWriter, r *http.Request) {
		if p, _ := FromContext(r.Context()); p.Anonymous {
			httpx.ErrorCode(w, http.StatusForbidden, "account_required", "Entre na sua conta para continuar")
			return
		}
		next(w, r)
	})
}

// RequireAdmin libera só quem cuida do painel; os demais recebem 403 "admin_required".
func RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return Require(func(w http.ResponseWriter, r *http.Request) {
		if p, _ := FromContext(r.Context()); !p.Admin {
			httpx.ErrorCode(w, http.StatusForbidden, "admin_required", "Sua conta não tem acesso ao painel")
			return
		}
		next(w, r)
	})
}

// Unauthorized responde 401 no formato padrão.
func Unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	httpx.ErrorCode(w, http.StatusUnauthorized, "unauthorized", "Sessão inválida ou expirada")
}
