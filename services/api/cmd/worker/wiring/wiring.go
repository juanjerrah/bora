// Package wiring é a raiz de composição do worker: liga as filas e o outbox de cada módulo.
package wiring

import (
	"bora/services/api/internal/modules/catalog"
	"bora/services/api/internal/modules/discover"
	"bora/services/api/internal/modules/identity"
	"bora/services/api/internal/modules/itinerary"
	"bora/services/api/internal/modules/media"
	"bora/services/api/internal/modules/notifications"
	"bora/services/api/internal/modules/refine"
	"bora/services/api/internal/modules/reviews"
	"bora/services/api/internal/modules/rewards"
	"bora/services/api/internal/platform/config"
	"bora/services/api/internal/platform/messaging"
	"bora/services/api/internal/platform/module"
)

// OutboxModules lista os módulos cujo outbox o worker publica.
func OutboxModules() []string {
	return []string{
		identity.Name, catalog.Name, discover.Name, itinerary.Name, refine.Name,
		reviews.Name, rewards.Name, media.Name, notifications.Name,
	}
}

// Subscriptions junta as filas dos módulos que consomem eventos.
func Subscriptions(deps module.Deps, cfg config.Config) []messaging.Subscription {
	var subs []messaging.Subscription
	for _, m := range []module.Subscriber{
		notifications.New(deps, cfg.SMTP),
		catalog.New(deps, cfg.Catalog),
		// As portas só servem às rotas, que o worker não tem.
		discover.New(deps, discover.Ports{}),
		itinerary.New(deps, nil),
		reviews.New(deps, reviews.Ports{}),
		rewards.New(deps, nil),
		media.New(deps),
	} {
		subs = append(subs, m.Subscriptions()...)
	}
	return subs
}
