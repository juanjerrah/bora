// Package app orquestra os casos de uso do roteiro.
package app

import (
	"context"
	"fmt"
	"slices"

	"bora/services/api/internal/modules/itinerary/internal/domain"
)

// Place é o que o roteiro precisa saber de um passeio.
type Place struct {
	ID, DestinationID, BestTime string
	// View é o passeio no formato da API pública, repassado como veio.
	View any
}

// Catalog é a porta para o catálogo, ligada na raiz de composição.
type Catalog interface {
	PlacesByID(ctx context.Context, ids []string, lang string) ([]Place, error)
	DestinationViews(ctx context.Context, ids []string, lang string) (map[string]any, error)
}

// Store guarda os roteiros.
type Store interface {
	List(ctx context.Context, userID string) ([]domain.Itinerary, error)
	// Get e Update devolvem domain.ErrNotFound se a pessoa não tem roteiro no destino.
	Get(ctx context.Context, userID, destinationID string) (domain.Itinerary, error)
	Update(ctx context.Context, userID, destinationID string, change func(*domain.Itinerary) error) (domain.Itinerary, error)
	// Upsert é o Update que cria o roteiro se ele não existe.
	Upsert(ctx context.Context, userID, destinationID string, change func(*domain.Itinerary) error) error
}

// Service tem os casos de uso.
type Service struct {
	Store   Store
	Catalog Catalog
}

// ItemView é um item com o passeio.
type ItemView struct {
	domain.Item
	Place any
}

// View é um roteiro pronto para mostrar.
type View struct {
	domain.Itinerary
	Destination any
	Items       []ItemView
}

// Summary é um roteiro na lista.
type Summary struct {
	domain.Itinerary
	Destination any
}

// List devolve os roteiros com ao menos um passeio, do mexido mais recentemente ao mais antigo.
func (s *Service) List(ctx context.Context, userID, lang string) ([]Summary, error) {
	list, err := s.Store.List(ctx, userID)
	if err != nil || len(list) == 0 {
		return nil, err
	}
	ids := make([]string, len(list))
	for i, it := range list {
		ids[i] = it.DestinationID
	}
	destinations, err := s.Catalog.DestinationViews(ctx, ids, lang)
	if err != nil {
		return nil, err
	}
	out := make([]Summary, 0, len(list))
	for _, it := range list {
		if d, ok := destinations[it.DestinationID]; ok {
			out = append(out, Summary{Itinerary: it, Destination: d})
		}
	}
	return out, nil
}

// Get devolve o roteiro da pessoa num destino.
func (s *Service) Get(ctx context.Context, userID, destinationID, lang string) (View, error) {
	it, err := s.Store.Get(ctx, userID, destinationID)
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, it, lang)
}

// Change aplica uma mudança e devolve o roteiro como ficou.
func (s *Service) Change(ctx context.Context, userID, destinationID, lang string, change func(*domain.Itinerary) error) (View, error) {
	it, err := s.Store.Update(ctx, userID, destinationID, change)
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, it, lang)
}

// MoveItem põe um passeio num dia, período ou posição.
func (s *Service) MoveItem(ctx context.Context, userID, destinationID, placeID, lang string, m domain.Move) (View, error) {
	places, err := s.Catalog.PlacesByID(ctx, []string{placeID}, lang)
	if err != nil {
		return View{}, err
	}
	if len(places) == 0 {
		return View{}, domain.ErrNotFound
	}
	return s.Change(ctx, userID, destinationID, lang, func(it *domain.Itinerary) error {
		return it.Move(placeID, m, places[0].BestTime)
	})
}

// Refine grava a viagem descrita no Refinar e as mudanças que a pessoa aceitou (RF-47).
func (s *Service) Refine(ctx context.Context, userID, destinationID, lang string, t domain.Trip) (View, error) {
	var added []string
	for _, c := range t.Changes {
		if c.Add != "" && !slices.Contains(added, c.Add) {
			added = append(added, c.Add)
		}
	}
	if len(added) > 0 {
		places, err := s.Catalog.PlacesByID(ctx, added, lang)
		if err != nil {
			return View{}, err
		}
		places = slices.DeleteFunc(places, func(p Place) bool { return p.DestinationID != destinationID })
		if len(places) < len(added) {
			return View{}, fmt.Errorf("%w: passeio de outro destino", domain.ErrInvalid)
		}
	}
	return s.Change(ctx, userID, destinationID, lang, func(it *domain.Itinerary) error { return it.Refine(t) })
}

func (s *Service) view(ctx context.Context, it domain.Itinerary, lang string) (View, error) {
	destinations, err := s.Catalog.DestinationViews(ctx, []string{it.DestinationID}, lang)
	if err != nil {
		return View{}, err
	}
	v := View{Itinerary: it, Destination: destinations[it.DestinationID]}
	if v.Destination == nil {
		return View{}, domain.ErrNotFound
	}
	ids := make([]string, len(it.Items))
	for i, item := range it.Items {
		ids[i] = item.PlaceID
	}
	places, err := s.Catalog.PlacesByID(ctx, ids, lang)
	if err != nil {
		return View{}, err
	}
	byID := make(map[string]any, len(places))
	for _, p := range places {
		byID[p.ID] = p.View
	}
	for _, item := range it.Items {
		if p, ok := byID[item.PlaceID]; ok {
			v.Items = append(v.Items, ItemView{Item: item, Place: p})
		}
	}
	return v, nil
}
