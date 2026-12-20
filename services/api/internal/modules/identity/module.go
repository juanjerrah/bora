// Package identity: Contas (inclusive anônimas), login sem senha por e-mail e sessões.
//
// Este pacote é a única porta de entrada do módulo. Ele não importa outros
// módulos; fala com eles por eventos (outbox → RabbitMQ) ou por portas
// ligadas em cmd/api/wiring.
package identity

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"errors"
	"net/http"
	"strings"

	"bora/services/api/internal/modules/identity/internal/app"
	"bora/services/api/internal/modules/identity/internal/domain"
	"bora/services/api/internal/modules/identity/internal/httpapi"
	"bora/services/api/internal/modules/identity/internal/infra"
	"bora/services/api/internal/platform/authn"
	"bora/services/api/internal/platform/config"
	"bora/services/api/internal/platform/module"
)

// Name é o nome do módulo e do seu schema no PostgreSQL.
const Name = "identity"

// Module implementa module.Module.
type Module struct {
	http   *httpapi.Handler
	access infra.Access
	users  *infra.Users
}

// New cria o módulo com as dependências entregues pela raiz de composição.
func New(deps module.Deps, cfg config.Auth) *Module {
	deps = deps.WithModule(Name)
	access := infra.Access{Key: deriveKey(cfg.Secret, "access/v1")}
	providers := map[domain.Provider]app.IDTokens{}
	if len(cfg.GoogleClientIDs) > 0 {
		providers[domain.ProviderGoogle] = infra.NewGoogle(cfg.GoogleClientIDs)
	}
	if len(cfg.AppleClientIDs) > 0 {
		providers[domain.ProviderApple] = infra.NewApple(cfg.AppleClientIDs)
	}
	admins := map[string]bool{}
	for _, raw := range cfg.AdminEmails {
		if email, err := domain.NormalizeEmail(raw); err == nil {
			admins[email] = true
		} else {
			deps.Log.Warn("ADMIN_EMAILS tem um e-mail inválido; ignorado")
		}
	}
	users := &infra.Users{DB: deps.DB, Module: Name}
	svc := &app.Service{
		Users:        users,
		Ephemeral:    &infra.Ephemeral{Redis: deps.Cache},
		Access:       access,
		Providers:    providers,
		OTPKey:       deriveKey(cfg.Secret, "otp/v1"),
		OTPPerIPHour: cfg.OTPPerIPHour,
		Admins:       admins,
	}
	return &Module{http: &httpapi.Handler{Svc: svc, Log: deps.Log}, access: access, users: users}
}

// Name devolve o nome do módulo.
func (m *Module) Name() string { return Name }

// RegisterRoutes liga as rotas do módulo.
func (m *Module) RegisterRoutes(mux *http.ServeMux) { m.http.Register(mux) }

// Verifier confere os tokens de acesso; a raiz de composição o liga ao middleware.
func (m *Module) Verifier() authn.Verifier { return m.access }

// deriveKey separa a chave de cada uso a partir do mesmo segredo.
func deriveKey(secret, purpose string) []byte {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte("bora/identity/" + purpose))
	return m.Sum(nil)
}

// Interests devolve os interesses da conta, na ordem de preferência. Conta sem interesses
// (anônima) ou que não existe mais devolve uma lista vazia. É porta para outros módulos.
func (m *Module) Interests(ctx context.Context, userID string) ([]string, error) {
	u, err := m.users.ByID(ctx, userID)
	if errors.Is(err, app.ErrUserNotFound) {
		return nil, nil
	}
	return u.Interests, err
}

// FirstNames devolve o primeiro nome de cada conta, o único que outras pessoas veem (RF-52). Conta
// que não existe mais fica de fora. É porta para outros módulos.
func (m *Module) FirstNames(ctx context.Context, userIDs []string) (map[string]string, error) {
	names, err := m.users.Names(ctx, userIDs)
	for id, name := range names {
		names[id], _, _ = strings.Cut(strings.TrimSpace(name), " ")
	}
	return names, err
}
