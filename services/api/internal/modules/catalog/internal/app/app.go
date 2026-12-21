// Package app orquestra o catálogo: leitura para o app, revisão no painel e carga no worker.
package app

import (
	"context"
	"errors"
	"time"

	"bora/services/api/internal/modules/catalog/internal/domain"
)

// Erros que a camada HTTP traduz.
var (
	ErrNotFound       = errors.New("não encontrado")
	ErrConflict       = errors.New("alterado por outra pessoa")
	ErrAlreadyRunning = errors.New("já existe uma carga em andamento para esta cidade")
	ErrDailyLimit     = errors.New("o limite de cidades novas por dia foi atingido")
)

// Limites da carga (P-22).
const (
	MinTarget     = 5
	MaxTarget     = 60
	DefaultTarget = 40
)

// DestinationFilter escolhe uma lista de cidades publicadas.
type DestinationFilter struct {
	CountryCode string // "Populares no [país]"
	World       bool   // "Mais visitadas do mundo"
	ParentID    string // cidades de um país ou estado
	Limit       int
}

// Country é um país com cidades publicadas ("Explore por país").
type Country struct {
	domain.Destination
	Cities []domain.Text
}

// Catalog é a leitura do que já foi publicado.
type Catalog interface {
	Country(ctx context.Context, code string) (domain.Destination, error)
	Destinations(ctx context.Context, f DestinationFilter) ([]domain.Destination, error)
	Destination(ctx context.Context, id string) (domain.Destination, error)
	Countries(ctx context.Context) ([]Country, error)
	// LiveCities lista as cidades publicadas, da mais para a menos popular.
	LiveCities(ctx context.Context) ([]domain.Destination, error)
	// Trending lista as cidades mais abertas pela busca desde since; no empate, as mais populares.
	Trending(ctx context.Context, since time.Time, limit int) ([]domain.Destination, error)
	// AddSearchHit conta uma abertura pela busca. Só cidade publicada conta; o resto é ignorado.
	AddSearchHit(ctx context.Context, destinationID string) error
	Search(ctx context.Context, normalized string, limit int) ([]domain.Destination, error)
	Places(ctx context.Context, destinationID string, limit, offset int) ([]domain.Place, int, error)
	Place(ctx context.Context, id string) (domain.Place, error)
	Nearby(ctx context.Context, at domain.Point, radiusM float64, limit int) ([]domain.Place, error)
}

// Job é o andamento de uma carga.
type Job struct {
	ID           string
	Status       string
	Target       int
	Model        string
	InputTokens  int64
	OutputTokens int64
	Total, Done  int
	Failed       int
	Errors       []string
	CreatedAt    time.Time
	FinishedAt   *time.Time
}

// AdminDestination é a cidade vista pelo painel.
type AdminDestination struct {
	domain.Destination
	Drafts, Approved, Rejected int
	LastJob                    *Job
}

// PlaceFilter filtra a fila de revisão.
type PlaceFilter struct {
	DestinationID, Status string
	Sample                bool // só a amostra de revisão de en e es
	Limit, Offset         int
}

// Admin é a escrita usada pelo painel.
type Admin interface {
	AdminDestinations(ctx context.Context) ([]AdminDestination, error)
	AdminDestination(ctx context.Context, id string) (AdminDestination, error)
	SaveDestination(ctx context.Context, d domain.Destination) error
	AdminPlaces(ctx context.Context, f PlaceFilter) ([]domain.Place, int, error)
	AdminPlace(ctx context.Context, id string) (domain.Place, error)
	SavePlace(ctx context.Context, p domain.Place) error
	SetPlaceStatus(ctx context.Context, id, status, reviewer string, check func(domain.Place) error) error
	SetPlacePhotos(ctx context.Context, placeID string, photoIDs []string) error
	StartJob(ctx context.Context, destinationID, requestedBy string, target int) error
}

// Service tem os casos de uso do app e do painel.
type Service struct {
	Catalog
	Admin
	Photos PhotoLinks // nil sem a chave do Google
}

// Home é a tela Início (RF-10 e RF-13).
type Home struct {
	Country        *domain.Destination
	Popular, World []domain.Destination
}

// Home monta as listas do Início para um país.
func (s *Service) Home(ctx context.Context, countryCode string) (Home, error) {
	var h Home
	var err error
	if countryCode != "" {
		c, err := s.Country(ctx, countryCode)
		if err == nil {
			h.Country = &c
		} else if !errors.Is(err, ErrNotFound) {
			return h, err
		}
		if h.Popular, err = s.Destinations(ctx, DestinationFilter{CountryCode: countryCode, Limit: 10}); err != nil {
			return h, err
		}
	}
	h.World, err = s.Destinations(ctx, DestinationFilter{World: true, Limit: 10})
	return h, err
}

// WorldRegion é uma região do mundo com as principais cidades dela.
type WorldRegion struct {
	Code   string
	Cities []domain.Destination
}

// Explore é a busca antes de digitar: "Destinos em alta" e "Pelo mundo".
type Explore struct {
	Trending []domain.Destination
	Regions  []WorldRegion
}

// Limites de Explore: 5 em alta, como no design, e até 6 cidades por região.
const (
	trendingLimit  = 5
	trendingWindow = 7 * 24 * time.Hour
	regionCities   = 6
)

// Explore monta a busca antes de digitar. Uma região sem cidade publicada não aparece.
func (s *Service) Explore(ctx context.Context, now time.Time) (Explore, error) {
	var e Explore
	var err error
	if e.Trending, err = s.Trending(ctx, now.Add(-trendingWindow), trendingLimit); err != nil {
		return e, err
	}
	cities, err := s.LiveCities(ctx)
	if err != nil {
		return e, err
	}
	by := map[string][]domain.Destination{}
	for _, c := range cities {
		if r := domain.WorldRegion(c.CountryCode); r != "" && len(by[r]) < regionCities {
			by[r] = append(by[r], c)
		}
	}
	for _, code := range domain.WorldRegions {
		if len(by[code]) > 0 {
			e.Regions = append(e.Regions, WorldRegion{Code: code, Cities: by[code]})
		}
	}
	return e, nil
}

// nearbyRadiusM limita "Perto de você" ao que dá para fazer no dia.
const nearbyRadiusM = 100_000

// NearbyPlaces devolve os passeios próximos, do mais perto para o mais longe (RF-12).
func (s *Service) NearbyPlaces(ctx context.Context, at domain.Point, limit int) ([]domain.Place, error) {
	return s.Nearby(ctx, at, nearbyRadiusM, limit)
}

// SearchDestinations busca por cidade, estado e país (RF-14). Com menos de 2 letras, nada.
func (s *Service) SearchDestinations(ctx context.Context, q string) ([]domain.Destination, error) {
	n := domain.Normalize(q)
	if len([]rune(n)) < 2 {
		return nil, nil
	}
	return s.Search(ctx, n, 12)
}

// UpdateDestination grava a revisão de uma cidade.
func (s *Service) UpdateDestination(ctx context.Context, d domain.Destination) error {
	for _, l := range []string{domain.PT, domain.EN} {
		if d.Name[l] == "" {
			return errors.Join(domain.ErrInvalid, errors.New("o nome precisa existir em "+l))
		}
	}
	if d.Status != domain.StatusDraft && d.Status != domain.StatusApproved {
		return errors.Join(domain.ErrInvalid, errors.New("situação desconhecida"))
	}
	if d.Popularity < 0 || d.Popularity > 100 || bad(d.CountryRank) || bad(d.WorldRank) {
		return errors.Join(domain.ErrInvalid, errors.New("popularidade vai de 0 a 100 e a posição começa em 1"))
	}
	return s.SaveDestination(ctx, d)
}

func bad(rank *int) bool { return rank != nil && (*rank < 1 || *rank > 1000) }

// UpdatePlace grava a edição de um passeio. O que já está publicado continua publicável.
func (s *Service) UpdatePlace(ctx context.Context, p domain.Place) error {
	current, err := s.AdminPlace(ctx, p.ID)
	if err != nil {
		return err
	}
	p.Slug = current.Slug
	check := p.Validate
	if current.Status == domain.StatusApproved {
		check = p.ValidateApproval
	}
	if err := check(); err != nil {
		return err
	}
	p.Sources = curated(current, p)
	return s.SavePlace(ctx, p)
}

// curated marca como curadoria só os campos que a pessoa mudou.
func curated(old, now domain.Place) domain.Sources {
	src := domain.Sources{}
	for k, v := range old.Sources {
		src[k] = v
	}
	for field, changed := range map[string]bool{
		"geo":        !equalJSON(old.Geo, now.Geo),
		"duration":   old.DurationMin != now.DurationMin || old.DurationMax != now.DurationMax,
		"best_time":  old.BestTime != now.BestTime,
		"season":     !equalJSON(old.SeasonMonths, now.SeasonMonths),
		"period_fit": !equalJSON(old.PeriodFit, now.PeriodFit) || old.FullDay != now.FullDay,
		"texts": !equalJSON([]any{old.Name, old.Kind, old.Description, old.About, old.Tips},
			[]any{now.Name, now.Kind, now.Description, now.About, now.Tips}),
	} {
		if changed {
			src[field] = domain.Source{Source: domain.SourceCuration, Confidence: "high"}
		}
	}
	return src
}

// Review aprova, rejeita ou devolve um passeio para rascunho.
func (s *Service) Review(ctx context.Context, placeID, status, reviewer string) error {
	check := func(domain.Place) error { return nil }
	switch status {
	case domain.StatusApproved:
		check = domain.Place.ValidateApproval
	case domain.StatusDraft, domain.StatusRejected:
	default:
		return errors.Join(domain.ErrInvalid, errors.New("situação desconhecida"))
	}
	return s.SetPlaceStatus(ctx, placeID, status, reviewer, check)
}

// RequestIngest pede a carga de uma cidade.
func (s *Service) RequestIngest(ctx context.Context, destinationID, requestedBy string, target int) error {
	if target == 0 {
		target = DefaultTarget
	}
	if target < MinTarget || target > MaxTarget {
		return errors.Join(domain.ErrInvalid, errors.New("a carga aceita de 5 a 60 passeios"))
	}
	return s.StartJob(ctx, destinationID, requestedBy, target)
}
