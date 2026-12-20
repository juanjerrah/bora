// Package itinerary: Roteiros (um por destino), com dias, períodos e "Ainda sem dia".
//
// Este pacote é a única porta de entrada do módulo. Ele não importa outros
// módulos; fala com eles por eventos (outbox → RabbitMQ) ou por portas
// ligadas em cmd/api/wiring.
package itinerary

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"bora/services/api/internal/modules/itinerary/internal/app"
	"bora/services/api/internal/modules/itinerary/internal/domain"
	"bora/services/api/internal/modules/itinerary/internal/httpapi"
	"bora/services/api/internal/modules/itinerary/internal/infra"
	"bora/services/api/internal/platform/events"
	"bora/services/api/internal/platform/messaging"
	"bora/services/api/internal/platform/module"
)

// Name é o nome do módulo e do seu schema no PostgreSQL.
const Name = "itinerary"

// Catalog é a porta para ler passeios e cidades.
type Catalog = app.Catalog

// Place é o que o roteiro precisa saber de um passeio.
type Place = app.Place

// Module implementa module.Module e module.Subscriber.
type Module struct {
	deps    module.Deps
	store   *infra.Store
	catalog Catalog
}

// New cria o módulo com as dependências entregues pela raiz de composição. O worker, que só
// consome eventos, passa catalog nil.
func New(deps module.Deps, catalog Catalog) *Module {
	return &Module{deps: deps.WithModule(Name), store: &infra.Store{DB: deps.DB}, catalog: catalog}
}

// Name devolve o nome do módulo.
func (m *Module) Name() string { return Name }

// RegisterRoutes liga as rotas do módulo.
func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	h := &httpapi.Handler{Svc: &app.Service{Store: m.store, Catalog: m.catalog}, Log: m.deps.Log}
	h.Register(mux)
}

// Subscriptions liga as filas que unem os roteiros da conta anônima à conta (P-07) e que apagam os
// de uma conta excluída (RF-64).
func (m *Module) Subscriptions() []messaging.Subscription {
	type deleted struct {
		UserID string `json:"user_id"`
	}
	return []messaging.Subscription{{
		Queue: "itinerary.merge", Events: []string{"identity.anonymous_merged.v1"},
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
		Queue: "itinerary.purge", Events: []string{"identity.account_deleted.v1"},
		Handle: messaging.Decoded(func(ctx context.Context, p deleted) error { return m.store.Purge(ctx, p.UserID) }),
	}}
}

// Add põe um passeio em "Ainda sem dia", criando o roteiro se preciso. Repetir não muda nada.
// É porta para o swipe, que funciona também com conta anônima.
func (m *Module) Add(ctx context.Context, userID, destinationID, placeID string) error {
	return m.store.Upsert(ctx, userID, destinationID, func(it *domain.Itinerary) error {
		it.Add(placeID)
		return nil
	})
}

// Remove tira um passeio do roteiro, se estiver lá. É porta para o desfazer do swipe.
func (m *Module) Remove(ctx context.Context, userID, destinationID, placeID string) error {
	_, err := m.store.Update(ctx, userID, destinationID, func(it *domain.Itinerary) error {
		it.Remove(placeID)
		return nil
	})
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}
	return err
}

// PlaceIDs lista os passeios do roteiro da pessoa num destino.
func (m *Module) PlaceIDs(ctx context.Context, userID, destinationID string) ([]string, error) {
	it, err := m.store.Get(ctx, userID, destinationID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, nil
	}
	ids := make([]string, len(it.Items))
	for i, item := range it.Items {
		ids[i] = item.PlaceID
	}
	return ids, err
}

// Size é o tamanho de um roteiro: quantos passeios tem e quantos ainda estão sem dia.
type Size struct{ Places, Unscheduled int }

// Sizes resume os roteiros da pessoa que têm ao menos um passeio.
func (m *Module) Sizes(ctx context.Context, userID string) ([]Size, error) {
	list, err := m.store.List(ctx, userID)
	out := make([]Size, len(list))
	for i, it := range list {
		out[i].Places = len(it.Items)
		for _, item := range it.Items {
			if item.Day == 0 {
				out[i].Unscheduled++
			}
		}
	}
	return out, err
}
