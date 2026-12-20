// Package reviews: Avaliações, votos úteis, denúncias e fila de moderação.
//
// Este pacote é a única porta de entrada do módulo. Ele não importa outros
// módulos; fala com eles por eventos (outbox → RabbitMQ) ou por portas
// ligadas em cmd/api/wiring.
package reviews

import (
	"context"
	"net/http"

	"bora/services/api/internal/modules/reviews/internal/app"
	"bora/services/api/internal/modules/reviews/internal/domain"
	"bora/services/api/internal/modules/reviews/internal/httpapi"
	"bora/services/api/internal/modules/reviews/internal/infra"
	"bora/services/api/internal/platform/messaging"
	"bora/services/api/internal/platform/module"
)

// Name é o nome do módulo e do seu schema no PostgreSQL.
const Name = "reviews"

// Ports são as portas que a raiz de composição liga a outros módulos.
type Ports = app.Ports

// Module implementa module.Module e module.Subscriber.
type Module struct {
	deps  module.Deps
	store *infra.Store
	ports Ports
}

// New cria o módulo com as dependências entregues pela raiz de composição. O worker, que só
// consome eventos, passa Ports vazio.
func New(deps module.Deps, ports Ports) *Module {
	return &Module{deps: deps.WithModule(Name), store: &infra.Store{DB: deps.DB, Module: Name}, ports: ports}
}

// Name devolve o nome do módulo.
func (m *Module) Name() string { return Name }

// RegisterRoutes liga as rotas do módulo.
func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	h := &httpapi.Handler{Svc: &app.Service{Ports: m.ports, Store: m.store, Log: m.deps.Log}, Log: m.deps.Log}
	h.Register(mux)
}

// Subscriptions liga a fila que apaga as avaliações de uma conta excluída (RF-64).
func (m *Module) Subscriptions() []messaging.Subscription {
	type payload struct {
		UserID string `json:"user_id"`
	}
	return []messaging.Subscription{{
		Queue: "reviews.purge", Events: []string{"identity.account_deleted.v1"},
		Handle: messaging.Decoded(func(ctx context.Context, p payload) error { return m.store.Purge(ctx, p.UserID) }),
	}}
}

// Published é uma avaliação no ar, no que interessa a outros módulos.
type Published struct {
	PlaceID    string
	WithPhotos bool
}

// PublishedBy lista as avaliações da pessoa que estão no ar.
func (m *Module) PublishedBy(ctx context.Context, userID string) ([]Published, error) {
	list, err := m.store.ByUser(ctx, userID)
	out := make([]Published, 0, len(list))
	for _, r := range list {
		if r.Status == domain.Published {
			out = append(out, Published{PlaceID: r.PlaceID, WithPhotos: len(r.PhotoIDs) > 0})
		}
	}
	return out, err
}
