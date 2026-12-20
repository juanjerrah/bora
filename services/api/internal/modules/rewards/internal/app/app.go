// Package app junta o que a pessoa fez nos outros módulos e calcula pontos e conquistas.
package app

import (
	"context"
	"time"

	"bora/services/api/internal/modules/rewards/internal/domain"
)

// Activity é a porta para o que a pessoa já fez, reunido dos outros módulos na raiz de composição.
type Activity interface {
	Activity(ctx context.Context, userID string) (domain.Activity, error)
}

// Store guarda as conquistas ganhas.
type Store interface {
	// Earn guarda as conquistas novas e devolve todas, com a data de cada uma.
	Earn(ctx context.Context, userID string, badges []string) (map[string]time.Time, error)
}

// Service tem o caso de uso.
type Service struct {
	Activity Activity
	Store    Store
}

// Badge é uma conquista com a data, vazia enquanto não foi ganha.
type Badge struct {
	domain.Badge
	EarnedAt *time.Time
}

// Rewards é o que o perfil mostra.
type Rewards struct {
	domain.Activity
	Level  domain.Level
	Badges []Badge
}

// Of calcula os pontos, o nível e as conquistas da pessoa.
func (s *Service) Of(ctx context.Context, userID string) (Rewards, error) {
	a, err := s.Activity.Activity(ctx, userID)
	if err != nil {
		return Rewards{}, err
	}
	out := Rewards{Activity: a, Level: domain.LevelOf(a.Points())}
	done := []string{}
	badges := a.Badges()
	for _, b := range badges {
		if b.Done() {
			done = append(done, b.ID)
		}
	}
	earned, err := s.Store.Earn(ctx, userID, done)
	if err != nil {
		return Rewards{}, err
	}
	for _, b := range badges {
		v := Badge{Badge: b}
		if at, ok := earned[b.ID]; ok {
			v.EarnedAt, v.Progress = &at, b.Target
		}
		out.Badges = append(out.Badges, v)
	}
	return out, nil
}
