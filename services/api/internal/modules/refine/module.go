// Package refine: Motor de regras do Refinar: temporada, dia inteiro, encaixe por período e clima.
//
// Este pacote é a única porta de entrada do módulo. Ele não importa outros
// módulos; fala com eles por eventos (outbox → RabbitMQ) ou por portas
// ligadas em cmd/api/wiring.
package refine

import (
	"net/http"

	"bora/services/api/internal/platform/module"
)

// Name é o nome do módulo e do seu schema no PostgreSQL.
const Name = "refine"

// Module implementa module.Module.
type Module struct {
	deps module.Deps
}

// New cria o módulo com as dependências entregues pela raiz de composição.
func New(deps module.Deps) *Module {
	return &Module{deps: deps.WithModule(Name)}
}

// Name devolve o nome do módulo.
func (m *Module) Name() string { return Name }

// RegisterRoutes liga as rotas do módulo. Ainda sem rotas na Fase 1.
func (m *Module) RegisterRoutes(_ *http.ServeMux) {}
