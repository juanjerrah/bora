// Package catalog: Cidades, passeios, atributos e traduções. Fonte da verdade do catálogo.
//
// Este pacote é a única porta de entrada do módulo. Ele não importa outros
// módulos; fala com eles por eventos (outbox → RabbitMQ) ou por portas
// ligadas em cmd/api/wiring.
package catalog

import (
	"context"
	"encoding/json"
	"net/http"

	"bora/services/api/internal/modules/catalog/internal/app"
	"bora/services/api/internal/modules/catalog/internal/generate"
	"bora/services/api/internal/modules/catalog/internal/httpapi"
	"bora/services/api/internal/modules/catalog/internal/infra"
	"bora/services/api/internal/modules/catalog/internal/sources"
	"bora/services/api/internal/platform/config"
	"bora/services/api/internal/platform/events"
	"bora/services/api/internal/platform/messaging"
	"bora/services/api/internal/platform/module"
)

// Name é o nome do módulo e do seu schema no PostgreSQL.
const Name = "catalog"

// Module implementa module.Module e module.Subscriber.
type Module struct {
	deps  module.Deps
	cfg   config.Catalog
	store *infra.Store
}

// New cria o módulo com as dependências entregues pela raiz de composição.
func New(deps module.Deps, cfg config.Catalog) *Module {
	return &Module{deps: deps.WithModule(Name), cfg: cfg, store: &infra.Store{DB: deps.DB, Module: Name}}
}

// Name devolve o nome do módulo.
func (m *Module) Name() string { return Name }

// RegisterRoutes liga as rotas do módulo.
func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	h := &httpapi.Handler{Svc: &app.Service{Catalog: m.store, Admin: m.store}, Log: m.deps.Log}
	h.Register(mux)
}

// Subscriptions liga as filas da carga por IA (P-23). São eventos do próprio módulo: a API
// grava o pedido no outbox e o worker o executa.
func (m *Module) Subscriptions() []messaging.Subscription {
	var gen generate.Generator = generate.Sample{}
	if m.cfg.AnthropicAPIKey != "" {
		gen = generate.NewClaude(m.cfg.AnthropicAPIKey, m.cfg.Model, m.cfg.Effort)
	}
	m.deps.Log.Info("gerador do catálogo", "source", gen.Name())
	return m.subscriptions(gen, sources.New(m.cfg.UserAgent, m.cfg.UnsplashKey, m.cfg.PexelsKey))
}

func (m *Module) subscriptions(gen generate.Generator, facts app.Facts) []messaging.Subscription {
	ingest := &app.Ingest{Jobs: m.store, Facts: facts, Generator: gen, Log: m.deps.Log}
	handle := func(ctx context.Context, e events.Envelope) error {
		var p struct {
			TaskID string `json:"task_id"`
		}
		if err := json.Unmarshal(e.Payload, &p); err != nil {
			return err
		}
		return ingest.Run(ctx, p.TaskID)
	}
	return []messaging.Subscription{
		{Queue: "catalog.ingest", Events: []string{infra.EventTaskQueued}, Workers: 4, Prefetch: 1, Handle: handle},
		{Queue: "catalog.photos", Events: []string{infra.EventPhotosQueued}, Workers: 2, Prefetch: 1, Handle: handle},
	}
}
