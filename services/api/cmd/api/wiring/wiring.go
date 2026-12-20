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
	"bora/services/api/internal/platform/authn"
	"bora/services/api/internal/platform/config"
	"bora/services/api/internal/platform/module"
)

// Modules cria todos os módulos, na ordem em que as rotas são registradas, e devolve
// também quem confere os tokens de acesso.
func Modules(deps module.Deps, cfg config.Config) ([]module.Module, authn.Verifier) {
	id := identity.New(deps, cfg.Auth)
	cat := catalog.New(deps, cfg.Catalog)
	itin := itinerary.New(deps, itineraryCatalog{cat})
	med := media.New(deps)
	revs := reviews.New(deps, reviews.Ports{Catalog: reviewCatalog{cat}, Authors: id, Media: med})
	disc := discover.New(deps, discover.Ports{Catalog: deckCatalog{cat}, Interests: id, Itinerary: itin})
	return []module.Module{
		id,
		cat,
		disc,
		itin,
		refine.New(deps, refine.Ports{Catalog: refineCatalog{cat}, Itinerary: itin, Deck: disc}),
		revs,
		rewards.New(deps, activity{reviews: revs, itinerary: itin, catalog: cat}),
		med,
		notifications.New(deps, cfg.SMTP),
	}, id.Verifier()
}

// Routes registra as rotas de todos os módulos.
func Routes(mux *http.ServeMux, mods []module.Module) {
	for _, m := range mods {
		m.RegisterRoutes(mux)
	}
}
