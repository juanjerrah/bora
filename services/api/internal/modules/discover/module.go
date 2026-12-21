// Package discover: Baralho do swipe: ordena por interesses e popularidade; pulados não voltam.
//
// Este pacote é a única porta de entrada do módulo. Ele não importa outros
// módulos; fala com eles por eventos (outbox → RabbitMQ) ou por portas
// ligadas em cmd/api/wiring.
package discover

import (
	"context"
	"encoding/json"
	"net/http"

	"bora/services/api/internal/modules/discover/internal/app"
	"bora/services/api/internal/modules/discover/internal/domain"
	"bora/services/api/internal/modules/discover/internal/httpapi"
	"bora/services/api/internal/modules/discover/internal/infra"
	"bora/services/api/internal/platform/events"
	"bora/services/api/internal/platform/messaging"
	"bora/services/api/internal/platform/module"
)

// Name é o nome do módulo e do seu schema no PostgreSQL.
const Name = "discover"

// Ports são as portas que a raiz de composição liga a outros módulos.
type Ports = app.Ports

// Place é o que o baralho precisa saber de um passeio.
type Place = domain.Place

// Loading é o preparo dos passeios de um destino.
type Loading = domain.Loading

// Erros que a porta do catálogo devolve em Load.
var (
	ErrNotFound = domain.ErrNotFound
	ErrBusy     = domain.ErrBusy
)

// Module implementa module.Module e module.Subscriber.
type Module struct {
	deps  module.Deps
	store *infra.Store
	ports Ports
}

// New cria o módulo com as dependências entregues pela raiz de composição. O worker, que só
// consome eventos, passa Ports vazio.
func New(deps module.Deps, ports Ports) *Module {
	return &Module{deps: deps.WithModule(Name), store: &infra.Store{DB: deps.DB}, ports: ports}
}

// Name devolve o nome do módulo.
func (m *Module) Name() string { return Name }

// RegisterRoutes liga as rotas do módulo.
func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	h := &httpapi.Handler{Svc: &app.Service{Ports: m.ports, Store: m.store}, Log: m.deps.Log}
	h.Register(mux)
}

// Seen lista os passeios do destino que a pessoa já decidiu no baralho.
func (m *Module) Seen(ctx context.Context, userID, destinationID string) (map[string]bool, error) {
	return m.store.Seen(ctx, userID, destinationID)
}

// Subscriptions liga as filas que unem as decisões da conta anônima à conta (P-07) e que apagam as
// de uma conta excluída (RF-64).
func (m *Module) Subscriptions() []messaging.Subscription {
	type deleted struct {
		UserID string `json:"user_id"`
	}
	return []messaging.Subscription{{
		Queue: "discover.merge", Events: []string{"identity.anonymous_merged.v1"},
		Handle: func(ctx context.Context, e events.Envelope) error {
			var p struct {
				From string `json:"from_user_id"`
				To   string `json:"to_user_id"`
			}
			if err := json.Unmarshal(e.Payload, &p); err != nil {
				return err
			}
			return m.store.Merge(ctx, p.From, p.To)
		},
	}, {
		Queue: "discover.purge", Events: []string{"identity.account_deleted.v1"},
		Handle: messaging.Decoded(func(ctx context.Context, p deleted) error { return m.store.Purge(ctx, p.UserID) }),
	}}
}
