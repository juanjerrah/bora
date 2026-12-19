// Package refine: Motor de regras do Refinar: temporada, dia inteiro, encaixe por período e capacidade.
//
// Este pacote é a única porta de entrada do módulo. Ele não importa outros
// módulos; lê o roteiro e os passeios por portas ligadas em cmd/api/wiring.
// Não guarda nada: quem grava a viagem é o roteiro.
package refine

import (
	"net/http"

	"bora/services/api/internal/modules/refine/internal/app"
	"bora/services/api/internal/modules/refine/internal/domain"
	"bora/services/api/internal/modules/refine/internal/httpapi"
	"bora/services/api/internal/platform/module"
)

// Name é o nome do módulo e do seu schema no PostgreSQL.
const Name = "refine"

// Ports são as portas que a raiz de composição liga a outros módulos.
type Ports = app.Ports

// Place é o que as regras precisam saber de um passeio.
type Place = domain.Place

// Fit é o encaixe de um passeio num período.
type Fit = domain.Fit

// Module implementa module.Module.
type Module struct {
	deps  module.Deps
	ports Ports
}

// New cria o módulo com as dependências entregues pela raiz de composição.
func New(deps module.Deps, ports Ports) *Module {
	return &Module{deps: deps.WithModule(Name), ports: ports}
}

// Name devolve o nome do módulo.
func (m *Module) Name() string { return Name }

// RegisterRoutes liga as rotas do módulo.
func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	h := &httpapi.Handler{Svc: &app.Service{Ports: m.ports}, Log: m.deps.Log}
	h.Register(mux)
}
