package wiring

import (
	"context"

	"bora/services/api/internal/modules/catalog"
	"bora/services/api/internal/modules/discover"
	"bora/services/api/internal/modules/itinerary"
	"bora/services/api/internal/modules/refine"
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
		out[i] = itinerary.Place{ID: p.ID, DestinationID: p.DestinationID, BestTime: p.BestTime, View: p.View}
	}
	return out, err
}

type refineCatalog struct{ *catalog.Module }

func toRefinePlaces(list []catalog.Place) []refine.Place {
	out := make([]refine.Place, len(list))
	for i, p := range list {
		fits := make(map[string]refine.Fit, len(p.PeriodFit))
		for period, f := range p.PeriodFit {
			fits[period] = refine.Fit(f)
		}
		out[i] = refine.Place{
			ID: p.ID, Slug: p.Slug, FullDay: p.FullDay, SeasonMonths: p.SeasonMonths, PeriodFit: fits,
			Alternatives: p.Alternatives, Popularity: p.Popularity, View: p.View,
		}
	}
	return out
}

func (c refineCatalog) PlacesByID(ctx context.Context, ids []string, lang string) ([]refine.Place, error) {
	list, err := c.Module.PlacesByID(ctx, ids, lang)
	return toRefinePlaces(list), err
}

func (c refineCatalog) LivePlaces(ctx context.Context, destinationID, lang string) ([]refine.Place, error) {
	list, err := c.Module.LivePlaces(ctx, destinationID, lang)
	return toRefinePlaces(list), err
}
