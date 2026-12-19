// Package app junta o roteiro, o catálogo e o baralho para o motor do Refinar.
package app

import (
	"context"
	"slices"

	"bora/services/api/internal/modules/refine/internal/domain"
)

// Catalog é a porta para os passeios.
type Catalog interface {
	// PlacesByID vale também para passeio fora do ar, que segue no roteiro de quem o guardou.
	PlacesByID(ctx context.Context, ids []string, lang string) ([]domain.Place, error)
	LivePlaces(ctx context.Context, destinationID, lang string) ([]domain.Place, error)
}

// Itinerary é a porta para o roteiro.
type Itinerary interface {
	PlaceIDs(ctx context.Context, userID, destinationID string) ([]string, error)
}

// Deck é a porta para o baralho: Seen traz os passeios que a pessoa já decidiu.
type Deck interface {
	Seen(ctx context.Context, userID, destinationID string) (map[string]bool, error)
}

// Ports são as dependências de outros módulos, ligadas na raiz de composição.
type Ports struct {
	Catalog   Catalog
	Itinerary Itinerary
	Deck      Deck
}

// Request é o pedido de análise. Remove e Add são mudanças que a pessoa ainda não aplicou.
type Request struct {
	UserID, DestinationID, Lang string
	Trip                        domain.Trip
	Remove, Add                 []string
}

// Service tem os casos de uso.
type Service struct{ Ports }

// Analyze julga o roteiro da pessoa num destino, sem gravar nada.
func (s *Service) Analyze(ctx context.Context, r Request) (domain.Analysis, error) {
	if err := r.Trip.Validate(); err != nil {
		return domain.Analysis{}, err
	}
	ids, err := s.Itinerary.PlaceIDs(ctx, r.UserID, r.DestinationID)
	if err != nil {
		return domain.Analysis{}, err
	}
	if len(ids) == 0 {
		return domain.Analysis{}, domain.ErrNotFound
	}
	saved, err := s.Catalog.PlacesByID(ctx, ids, r.Lang)
	if err != nil {
		return domain.Analysis{}, err
	}
	live, err := s.Catalog.LivePlaces(ctx, r.DestinationID, r.Lang)
	if err != nil {
		return domain.Analysis{}, err
	}
	seen, err := s.Deck.Seen(ctx, r.UserID, r.DestinationID)
	if err != nil {
		return domain.Analysis{}, err
	}
	byID := make(map[string]domain.Place, len(saved)+len(live))
	for _, p := range slices.Concat(live, saved) {
		byID[p.ID] = p
	}
	var chosen []domain.Place
	for _, id := range slices.Concat(ids, r.Add) {
		// Apagar do mapa evita contar duas vezes o que foi adicionado e já está no roteiro.
		if p, ok := byID[id]; ok && !slices.Contains(r.Remove, id) {
			chosen = append(chosen, p)
			delete(byID, id)
		}
	}
	return domain.Analyze(chosen, live, seen, r.Trip), nil
}
