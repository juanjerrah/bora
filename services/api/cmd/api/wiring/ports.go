package wiring

import (
	"context"
	"errors"

	"bora/services/api/internal/modules/catalog"
	"bora/services/api/internal/modules/discover"
	"bora/services/api/internal/modules/itinerary"
	"bora/services/api/internal/modules/refine"
	"bora/services/api/internal/modules/reviews"
	"bora/services/api/internal/modules/rewards"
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

func (c deckCatalog) Loading(ctx context.Context, destinationID string) (discover.Loading, error) {
	l, err := c.Module.Loading(ctx, destinationID)
	return discover.Loading(l), err
}

func (c deckCatalog) Load(ctx context.Context, destinationID, userID string) error {
	err := c.Module.Load(ctx, destinationID, userID)
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		return discover.ErrNotFound
	case errors.Is(err, catalog.ErrDailyLimit):
		return discover.ErrBusy
	}
	return err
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
			Alternatives: p.Alternatives, Popularity: p.Popularity, BestTime: p.BestTime, Lat: p.Lat, Lng: p.Lng, View: p.View,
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

type reviewCatalog struct{ *catalog.Module }

func (c reviewCatalog) Live(ctx context.Context, placeID string) (bool, error) {
	_, ok, err := c.LivePlace(ctx, placeID)
	return ok, err
}

func (c reviewCatalog) PlaceViews(ctx context.Context, ids []string, lang string) (map[string]any, error) {
	list, err := c.PlacesByID(ctx, ids, lang)
	out := make(map[string]any, len(list))
	for _, p := range list {
		out[p.ID] = p.View
	}
	return out, err
}

// activity reúne o que a pessoa fez em cada módulo, para os pontos e as conquistas.
type activity struct {
	reviews   *reviews.Module
	itinerary *itinerary.Module
	catalog   *catalog.Module
}

func (a activity) Activity(ctx context.Context, userID string) (rewards.Activity, error) {
	var out rewards.Activity
	trips, err := a.itinerary.Sizes(ctx, userID)
	if err != nil {
		return out, err
	}
	for _, t := range trips {
		out.Trips = append(out.Trips, rewards.Trip(t))
	}
	published, err := a.reviews.PublishedBy(ctx, userID)
	if err != nil || len(published) == 0 {
		return out, err
	}
	out.Reviews = len(published)
	placeIDs := make([]string, len(published))
	for i, r := range published {
		placeIDs[i] = r.PlaceID
		if r.WithPhotos {
			out.WithPhotos++
		}
	}
	places, err := a.catalog.PlacesByID(ctx, placeIDs, "")
	if err != nil {
		return out, err
	}
	destinationIDs := make([]string, len(places))
	for i, p := range places {
		destinationIDs[i] = p.DestinationID
		if p.BestTime == "sunset" {
			out.SunsetReviews++
		}
	}
	codes, err := a.catalog.CountryCodes(ctx, destinationIDs)
	countries := map[string]bool{}
	for _, code := range codes {
		countries[code] = true
	}
	out.Countries = len(countries)
	return out, err
}
