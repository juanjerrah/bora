// Package media: Fotos enviadas pelas pessoas: confere, reduz, guarda e entrega.
//
// Este pacote é a única porta de entrada do módulo. Ele não importa outros
// módulos; fala com eles por eventos (outbox → RabbitMQ) ou por portas
// ligadas em cmd/api/wiring.
package media

import (
	"context"
	"net/http"

	"bora/services/api/internal/modules/media/internal/httpapi"
	"bora/services/api/internal/modules/media/internal/infra"
	"bora/services/api/internal/platform/messaging"
	"bora/services/api/internal/platform/module"
)

// Name é o nome do módulo e do seu schema no PostgreSQL.
const Name = "media"

// Module implementa module.Module e module.Subscriber.
type Module struct {
	deps  module.Deps
	store *infra.Store
}

// New cria o módulo com as dependências entregues pela raiz de composição.
func New(deps module.Deps) *Module {
	return &Module{deps: deps.WithModule(Name), store: &infra.Store{DB: deps.DB}}
}

// Name devolve o nome do módulo.
func (m *Module) Name() string { return Name }

// RegisterRoutes liga as rotas do módulo.
func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	h := &httpapi.Handler{Store: m.store, Log: m.deps.Log}
	h.Register(mux)
}

// Subscriptions liga a fila que apaga as fotos de uma conta excluída (RF-64).
func (m *Module) Subscriptions() []messaging.Subscription {
	type payload struct {
		UserID string `json:"user_id"`
	}
	return []messaging.Subscription{{
		Queue: "media.purge", Events: []string{"identity.account_deleted.v1"},
		Handle: messaging.Decoded(func(ctx context.Context, p payload) error { return m.store.Purge(ctx, p.UserID) }),
	}}
}

// Claim marca as fotos como usadas, para não serem apagadas como sobra. Devolve false se alguma
// não existe ou é de outra pessoa.
func (m *Module) Claim(ctx context.Context, userID string, ids []string) (bool, error) {
	return m.store.Claim(ctx, userID, ids)
}

// Release apaga fotos que deixaram de ser usadas.
func (m *Module) Release(ctx context.Context, userID string, ids []string) error {
	return m.store.Delete(ctx, userID, ids)
}

// Photos busca fotos em lote, por id, como a API as mostra (esquema UserPhoto do OpenAPI).
func (m *Module) Photos(ctx context.Context, ids []string) (map[string]any, error) {
	files, err := m.store.Files(ctx, ids)
	out := make(map[string]any, len(files))
	for _, f := range files {
		out[f.ID] = httpapi.View(f)
	}
	return out, err
}
