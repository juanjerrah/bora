// Package app orquestra avaliar, ler, votar, denunciar e moderar.
package app

import (
	"context"
	"log/slog"
	"slices"

	"bora/services/api/internal/modules/reviews/internal/domain"
)

// Catalog é a porta para os passeios.
type Catalog interface {
	// Live diz se o passeio existe e está publicado.
	Live(ctx context.Context, placeID string) (bool, error)
	// PlaceViews busca passeios em lote no formato da API pública, publicados ou não.
	PlaceViews(ctx context.Context, ids []string, lang string) (map[string]any, error)
}

// Authors é a porta para os nomes. Conta que não existe fica de fora.
type Authors interface {
	FirstNames(ctx context.Context, userIDs []string) (map[string]string, error)
}

// Media é a porta para as fotos.
type Media interface {
	// Claim devolve false se alguma foto não é da pessoa.
	Claim(ctx context.Context, userID string, ids []string) (bool, error)
	Release(ctx context.Context, userID string, ids []string) error
	Photos(ctx context.Context, ids []string) (map[string]any, error)
}

// Ports são as dependências de outros módulos, ligadas na raiz de composição.
type Ports struct {
	Catalog Catalog
	Authors Authors
	Media   Media
}

// Filter escolhe quais avaliações listar (RF-53).
type Filter string

// Filtros da tela.
const (
	All      Filter = "all"
	Photos   Filter = "photos"
	Five     Filter = "five"
	Critical Filter = "critical"
)

// Summary é o resumo das notas de um passeio.
type Summary struct {
	Average float64
	Count   int
	// Stars tem a contagem de 1 a 5 estrelas, nessa ordem.
	Stars [5]int
}

// Queued é uma avaliação na fila de moderação.
type Queued struct {
	domain.Review
	Reports map[string]int // motivo → quantas pessoas
}

// Store guarda as avaliações. Os que mudam o que está publicado também avisam a nova média.
type Store interface {
	// Save cria ou troca a avaliação da pessoa e devolve as fotos que saíram dela.
	Save(ctx context.Context, userID, placeID string, d domain.Draft, suspicious bool) (domain.Review, []string, error)
	// Delete devolve as fotos da avaliação apagada.
	Delete(ctx context.Context, userID, placeID string) ([]string, error)
	// Mine devolve false se a pessoa ainda não avaliou o passeio.
	Mine(ctx context.Context, userID, placeID string) (domain.Review, bool, error)
	ByUser(ctx context.Context, userID string) ([]domain.Review, error)
	List(ctx context.Context, placeID, viewerID string, f Filter, limit, offset int) ([]domain.Review, int, error)
	Summary(ctx context.Context, placeID string) (Summary, error)
	Vote(ctx context.Context, reviewID, userID string, on bool) error
	Report(ctx context.Context, reviewID, userID, reason string) error
	Queue(ctx context.Context, limit, offset int) ([]Queued, int, error)
	Moderate(ctx context.Context, reviewID, status string) error
}

// Service tem os casos de uso.
type Service struct {
	Ports
	Store Store
	Log   *slog.Logger
}

// View é uma avaliação pronta para mostrar.
type View struct {
	domain.Review
	Author string
	Photos []any
}

// Page é a tela de avaliações de um passeio.
type Page struct {
	Summary
	Total   int
	Reviews []View
}

// Save publica ou edita a avaliação da pessoa sobre um passeio (RF-51).
func (s *Service) Save(ctx context.Context, userID, placeID string, d domain.Draft) (View, error) {
	d, err := d.Normalize()
	if err != nil {
		return View{}, err
	}
	live, err := s.Catalog.Live(ctx, placeID)
	if err != nil {
		return View{}, err
	}
	if !live {
		return View{}, domain.ErrNotFound
	}
	// O token de acesso ainda vale por alguns minutos depois que a conta é excluída.
	names, err := s.Authors.FirstNames(ctx, []string{userID})
	if err != nil {
		return View{}, err
	}
	if _, ok := names[userID]; !ok {
		return View{}, domain.ErrNoAccount
	}
	if len(d.PhotoIDs) > 0 {
		ok, err := s.Media.Claim(ctx, userID, d.PhotoIDs)
		if err != nil {
			return View{}, err
		}
		if !ok {
			return View{}, domain.ErrInvalid
		}
	}
	r, dropped, err := s.Store.Save(ctx, userID, placeID, d, domain.Suspicious(d.Text))
	if err != nil {
		return View{}, err
	}
	s.release(ctx, userID, dropped)
	return s.view(ctx, r)
}

// Delete apaga a avaliação da pessoa. Se não há nenhuma, o resultado já é o desejado.
func (s *Service) Delete(ctx context.Context, userID, placeID string) error {
	photos, err := s.Store.Delete(ctx, userID, placeID)
	if err == nil {
		s.release(ctx, userID, photos)
	}
	return err
}

// release apaga fotos fora de uso. A avaliação já mudou: uma falha aqui só deixa sobra no banco.
func (s *Service) release(ctx context.Context, userID string, ids []string) {
	if len(ids) == 0 {
		return
	}
	if err := s.Media.Release(ctx, userID, ids); err != nil {
		s.Log.WarnContext(ctx, "fotos não apagadas", "error", err)
	}
}

// Mine devolve a avaliação da pessoa, em qualquer estado, ou false.
func (s *Service) Mine(ctx context.Context, userID, placeID string) (View, bool, error) {
	r, ok, err := s.Store.Mine(ctx, userID, placeID)
	if err != nil || !ok {
		return View{}, false, err
	}
	v, err := s.view(ctx, r)
	return v, err == nil, err
}

// Place lista as avaliações publicadas de um passeio, das mais novas para as mais antigas.
func (s *Service) Place(ctx context.Context, placeID, viewerID string, f Filter, limit, offset int) (Page, error) {
	if !slices.Contains([]Filter{All, Photos, Five, Critical}, f) {
		return Page{}, domain.ErrInvalid
	}
	sum, err := s.Store.Summary(ctx, placeID)
	if err != nil {
		return Page{}, err
	}
	list, total, err := s.Store.List(ctx, placeID, viewerID, f, limit, offset)
	if err != nil {
		return Page{}, err
	}
	views, err := s.views(ctx, list)
	return Page{Summary: sum, Total: total, Reviews: views}, err
}

// Report denuncia uma avaliação (P-13).
func (s *Service) Report(ctx context.Context, reviewID, userID, reason string) error {
	if !slices.Contains(domain.Reasons, reason) {
		return domain.ErrInvalid
	}
	return s.Store.Report(ctx, reviewID, userID, reason)
}

// QueuedView é um item da fila de moderação pronto para mostrar.
type QueuedView struct {
	View
	Place   any
	Reports map[string]int
}

// Queue lista o que espera moderação, do mais antigo ao mais novo (P-19).
func (s *Service) Queue(ctx context.Context, lang string, limit, offset int) ([]QueuedView, int, error) {
	list, total, err := s.Store.Queue(ctx, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	reviews, placeIDs := make([]domain.Review, len(list)), make([]string, len(list))
	for i, q := range list {
		reviews[i], placeIDs[i] = q.Review, q.PlaceID
	}
	views, err := s.views(ctx, reviews)
	if err != nil {
		return nil, 0, err
	}
	places, err := s.Catalog.PlaceViews(ctx, placeIDs, lang)
	if err != nil {
		return nil, 0, err
	}
	out := make([]QueuedView, len(list))
	for i, q := range list {
		out[i] = QueuedView{View: views[i], Place: places[q.PlaceID], Reports: q.Reports}
	}
	return out, total, nil
}

// Moderate decide se uma avaliação fica no ar.
func (s *Service) Moderate(ctx context.Context, reviewID, status string) error {
	if status != domain.Published && status != domain.Rejected {
		return domain.ErrInvalid
	}
	return s.Store.Moderate(ctx, reviewID, status)
}

func (s *Service) view(ctx context.Context, r domain.Review) (View, error) {
	list, err := s.views(ctx, []domain.Review{r})
	if err != nil {
		return View{}, err
	}
	return list[0], nil
}

func (s *Service) views(ctx context.Context, list []domain.Review) ([]View, error) {
	if len(list) == 0 {
		return nil, nil
	}
	userIDs, photoIDs := make([]string, len(list)), []string{}
	for i, r := range list {
		userIDs[i] = r.UserID
		photoIDs = append(photoIDs, r.PhotoIDs...)
	}
	names, err := s.Authors.FirstNames(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	photos, err := s.Media.Photos(ctx, photoIDs)
	if err != nil {
		return nil, err
	}
	out := make([]View, len(list))
	for i, r := range list {
		out[i] = View{Review: r, Author: names[r.UserID], Photos: []any{}}
		for _, id := range r.PhotoIDs {
			if p, ok := photos[id]; ok {
				out[i].Photos = append(out[i].Photos, p)
			}
		}
	}
	return out, nil
}
