// Package wiring é a raiz de composição da API: o único lugar que importa módulos.
// Portas entre módulos (um módulo precisa de algo de outro) são ligadas aqui.
package wiring

import (
	"net/http"

	"bora/services/api/internal/modules/catalog"
	"bora/services/api/internal/modules/discover"
	"bora/services/api/internal/modules/identity"
	"bora/services/api/internal/modules/itinerary"
	"bora/services/api/internal/modules/media"
	"bora/services/api/internal/modules/notifications"
	"bora/services/api/internal/modules/refine"
	"bora/services/api/internal/modules/reviews"
	"bora/services/api/internal/modules/rewards"
	"bora/services/api/internal/platform/module"
)

// Modules cria todos os módulos, na ordem em que as rotas são registradas.
func Modules(deps module.Deps) []module.Module {
	return []module.Module{
		identity.New(deps),
		catalog.New(deps),
		discover.New(deps),
		itinerary.New(deps),
		refine.New(deps),
		reviews.New(deps),
		rewards.New(deps),
		media.New(deps),
		notifications.New(deps),
	}
}

// Routes registra as rotas de todos os módulos.
func Routes(mux *http.ServeMux, mods []module.Module) {
	for _, m := range mods {
		m.RegisterRoutes(mux)
	}
}
