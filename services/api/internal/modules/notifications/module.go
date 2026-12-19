// Package notifications: Push e e-mail transacional.
//
// Este pacote é a única porta de entrada do módulo. Ele não importa outros
// módulos; fala com eles por eventos (outbox → RabbitMQ) ou por portas
// ligadas em cmd/api/wiring.
package notifications

import (
	"net/http"

	"bora/services/api/internal/modules/notifications/internal/otpmail"
	"bora/services/api/internal/platform/config"
	"bora/services/api/internal/platform/mail"
	"bora/services/api/internal/platform/messaging"
	"bora/services/api/internal/platform/module"
)

// Name é o nome do módulo e do seu schema no PostgreSQL.
const Name = "notifications"

// Module implementa module.Module e module.Subscriber.
type Module struct {
	deps module.Deps
	smtp mail.SMTP
}

// New cria o módulo com as dependências entregues pela raiz de composição.
func New(deps module.Deps, cfg config.SMTP) *Module {
	return &Module{deps: deps.WithModule(Name), smtp: mail.SMTP(cfg)}
}

// Name devolve o nome do módulo.
func (m *Module) Name() string { return Name }

// RegisterRoutes liga as rotas do módulo. Ainda sem rotas: o push entra com o roteiro.
func (m *Module) RegisterRoutes(_ *http.ServeMux) {}

// Subscriptions liga as filas que o worker consome.
func (m *Module) Subscriptions() []messaging.Subscription {
	otp := &otpmail.Handler{Mailer: m.smtp, Log: m.deps.Log}
	return []messaging.Subscription{
		{Queue: "email.otp", Events: []string{otpmail.EventName}, Handle: otp.Handle},
	}
}
