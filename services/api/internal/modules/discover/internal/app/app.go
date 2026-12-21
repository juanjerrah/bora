// Package app orquestra o baralho do swipe.
package app

import (
	"context"
	"slices"

	"bora/services/api/internal/modules/discover/internal/domain"
)

// Catalog é a porta para os passeios publicados.
type Catalog interface {
	LivePlaces(ctx context.Context, destinationID, lang string) ([]domain.Place, error)
	// LivePlace devolve false se o passeio não existe ou saiu do ar.
	LivePlace(ctx context.Context, id string) (domain.Place, bool, error)
	// Loading devolve vazio se o destino não está sendo preparado nem pode ser.
	Loading(ctx context.Context, destinationID string) (domain.Loading, error)
	// Load começa a preparar um destino sem passeios. Repetir é seguro.
	Load(ctx context.Context, destinationID, userID string) error
}

// Interests é a porta para os interesses da conta.
type Interests interface {
	Interests(ctx context.Context, userID string) ([]string, error)
}

// Itinerary é a porta para o roteiro. A escrita é na hora, e não por evento, para o roteiro já
// estar certo quando a pessoa o abre logo depois do swipe. Add e Remove aceitam repetição.
type Itinerary interface {
	Add(ctx context.Context, userID, destinationID, placeID string) error
	Remove(ctx context.Context, userID, destinationID, placeID string) error
	PlaceIDs(ctx context.Context, userID, destinationID string) ([]string, error)
}

// Ports são as dependências de outros módulos, ligadas na raiz de composição.
type Ports struct {
	Catalog   Catalog
	Interests Interests
	Itinerary Itinerary
}

// Swipe é uma decisão guardada.
type Swipe struct{ PlaceID, DestinationID, Decision string }

// Store guarda as decisões.
type Store interface {
	Save(ctx context.Context, userID string, s Swipe) error
	// Get devolve false se não há decisão.
	Get(ctx context.Context, userID, placeID string) (Swipe, bool, error)
	Delete(ctx context.Context, userID, placeID string) error
	Seen(ctx context.Context, userID, destinationID string) (map[string]bool, error)
	// Forget apaga as decisões do destino, menos as dos passeios em keep.
	Forget(ctx context.Context, userID, destinationID string, keep []string) error
}

// Service tem os casos de uso.
type Service struct {
	Ports
	Store Store
}

// Deck monta o baralho de um destino.
func (s *Service) Deck(ctx context.Context, userID, destinationID, lang string) (domain.Deck, error) {
	// O andamento é lido antes: o passeio publicado entre as duas leituras aparece como novo, e não
	// como "acabou" sem ele.
	loading, err := s.Catalog.Loading(ctx, destinationID)
	if err != nil {
		return domain.Deck{}, err
	}
	live, err := s.Catalog.LivePlaces(ctx, destinationID, lang)
	if err != nil {
		return domain.Deck{}, err
	}
	if len(live) == 0 && loading.Status == "" {
		return domain.Deck{}, domain.ErrNotFound
	}
	interests, err := s.Interests.Interests(ctx, userID)
	if err != nil {
		return domain.Deck{}, err
	}
	swiped, err := s.Store.Seen(ctx, userID, destinationID)
	if err != nil {
		return domain.Deck{}, err
	}
	added, err := s.Itinerary.PlaceIDs(ctx, userID, destinationID)
	if err != nil {
		return domain.Deck{}, err
	}
	inItinerary := make(map[string]bool, len(added))
	for _, id := range added {
		inItinerary[id] = true
	}
	d := domain.NewDeck(live, interests, swiped, inItinerary)
	d.Loading = loading
	return d, nil
}

// Load prepara os passeios de um destino que ainda não tem nenhum.
func (s *Service) Load(ctx context.Context, userID, destinationID string) error {
	return s.Catalog.Load(ctx, destinationID, userID)
}

// Decide grava uma decisão. O roteiro muda primeiro: se algo falhar no meio, repetir conserta.
func (s *Service) Decide(ctx context.Context, userID, placeID, decision string) error {
	if decision != domain.Add && decision != domain.Skip {
		return domain.ErrInvalid
	}
	p, ok, err := s.Catalog.LivePlace(ctx, placeID)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrNotFound
	}
	if decision == domain.Add {
		err = s.Itinerary.Add(ctx, userID, p.DestinationID, placeID)
	} else {
		err = s.Itinerary.Remove(ctx, userID, p.DestinationID, placeID)
	}
	if err != nil {
		return err
	}
	return s.Store.Save(ctx, userID, Swipe{PlaceID: placeID, DestinationID: p.DestinationID, Decision: decision})
}

// Undo desfaz a decisão: o passeio volta ao baralho e sai do roteiro (RF-21).
func (s *Service) Undo(ctx context.Context, userID, placeID string) error {
	swipe, ok, err := s.Store.Get(ctx, userID, placeID)
	if err != nil || !ok {
		return err
	}
	if swipe.Decision == domain.Add {
		if err := s.Itinerary.Remove(ctx, userID, swipe.DestinationID, placeID); err != nil {
			return err
		}
	}
	return s.Store.Delete(ctx, userID, placeID)
}

// Decision diz em que pé está um passeio: no roteiro, pulado ou sem decisão (vazio).
func (s *Service) Decision(ctx context.Context, userID, placeID string) (string, error) {
	p, ok, err := s.Catalog.LivePlace(ctx, placeID)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", domain.ErrNotFound
	}
	added, err := s.Itinerary.PlaceIDs(ctx, userID, p.DestinationID)
	if err != nil {
		return "", err
	}
	if slices.Contains(added, placeID) {
		return domain.Add, nil
	}
	_, swiped, err := s.Store.Get(ctx, userID, placeID)
	if err != nil || !swiped {
		return "", err
	}
	return domain.Skip, nil
}

// Restart traz os pulados de volta ao baralho. O roteiro fica como está (RF-23).
func (s *Service) Restart(ctx context.Context, userID, destinationID string) error {
	added, err := s.Itinerary.PlaceIDs(ctx, userID, destinationID)
	if err != nil {
		return err
	}
	return s.Store.Forget(ctx, userID, destinationID, added)
}
