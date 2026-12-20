// Package rewards: Pontos, níveis e conquistas.
//
// Este pacote é a única porta de entrada do módulo. Ele não importa outros
// módulos; fala com eles por eventos (outbox → RabbitMQ) ou por portas
// ligadas em cmd/api/wiring.
package rewards

import (
	"context"
	"net/http"

	"bora/services/api/internal/modules/rewards/internal/app"
	"bora/services/api/internal/modules/rewards/internal/domain"
	"bora/services/api/internal/modules/rewards/internal/httpapi"
	"bora/services/api/internal/modules/rewards/internal/infra"
	"bora/services/api/internal/platform/messaging"
	"bora/services/api/internal/platform/module"
)

// Name é o nome do módulo e do seu schema no PostgreSQL.
const Name = "rewards"

// ActivitySource é a porta para o que a pessoa já fez nos outros módulos.
type ActivitySource = app.Activity

// Activity é o que a pessoa já fez.
type Activity = domain.Activity

// Trip é um dos roteiros dela.
type Trip = domain.Trip

// Module implementa module.Module e module.Subscriber.
type Module struct {
	deps     module.Deps
	store    *infra.Store
	activity ActivitySource
}

// New cria o módulo com as dependências entregues pela raiz de composição. O worker, que só
// consome eventos, passa activity nil.
func New(deps module.Deps, activity ActivitySource) *Module {
	return &Module{deps: deps.WithModule(Name), store: &infra.Store{DB: deps.DB}, activity: activity}
}

// Name devolve o nome do módulo.
func (m *Module) Name() string { return Name }

// RegisterRoutes liga as rotas do módulo.
func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	h := &httpapi.Handler{Svc: &app.Service{Activity: m.activity, Store: m.store}, Log: m.deps.Log}
	h.Register(mux)
}

// Subscriptions liga a fila que apaga as conquistas de uma conta excluída (RF-64).
func (m *Module) Subscriptions() []messaging.Subscription {
	type payload struct {
		UserID string `json:"user_id"`
	}
	return []messaging.Subscription{{
		Queue: "rewards.purge", Events: []string{"identity.account_deleted.v1"},
		Handle: messaging.Decoded(func(ctx context.Context, p payload) error { return m.store.Purge(ctx, p.UserID) }),
	}}
}
