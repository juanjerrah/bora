package wiring

import (
	"context"

	"bora/services/api/internal/modules/catalog"
	"bora/services/api/internal/modules/discover"
	"bora/services/api/internal/modules/itinerary"
)

// Adaptadores entre as portas de cada módulo e o catálogo: cada um declara só o que usa.

type deckCatalog struct{ *catalog.Module }

func toDeckPlace(p catalog.Place) discover.Place {
	return discover.Place{ID: p.ID, DestinationID: p.DestinationID, Categories: p.Categories, Popularity: p.Popularity, View: p.View}
}

func (c deckCatalog) LivePlaces(ctx context.Context, destinationID, lang string) ([]discover.Place, error) {
	list, err := c.Module.LivePlaces(ctx, destinationID, lang)
	out := make([]discover.Place, len(list))
	for i, p := range list {
		out[i] = toDeckPlace(p)
	}
	return out, err
}

func (c deckCatalog) LivePlace(ctx context.Context, id string) (discover.Place, bool, error) {
	p, ok, err := c.Module.LivePlace(ctx, id)
	return toDeckPlace(p), ok, err
}

type itineraryCatalog struct{ *catalog.Module }

func (c itineraryCatalog) PlacesByID(ctx context.Context, ids []string, lang string) ([]itinerary.Place, error) {
	list, err := c.Module.PlacesByID(ctx, ids, lang)
	out := make([]itinerary.Place, len(list))
	for i, p := range list {
		out[i] = itinerary.Place{ID: p.ID, BestTime: p.BestTime, View: p.View}
	}
	return out, err
}
