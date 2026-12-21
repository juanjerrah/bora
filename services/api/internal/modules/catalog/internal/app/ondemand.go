package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"bora/services/api/internal/modules/catalog/internal/domain"
	"bora/services/api/internal/modules/catalog/internal/generate"
	"bora/services/api/internal/modules/catalog/internal/sources"
)

// Carga sob demanda: a primeira pessoa que abre o baralho de uma cidade sem passeios dispara o
// curador, que pesquisa os principais pontos turísticos e confere cada um no mapa. Os textos e as
// fotos seguem o caminho da carga normal, em lotes menores para os primeiros cards saírem logo.

const (
	// OnDemandTarget é quantos passeios uma cidade ganha: um baralho inteiro, sem a espera e o custo
	// dos 40 da carga pelo painel, que pode completar depois.
	OnDemandTarget  = 20
	onDemandBatch   = 4
	maxCurations    = 2
	maxChecks       = 45 // consultas pagas ao mapa por curadoria
	maxDistanceM    = 120_000
	samePlaceM      = 300
	photoWidth      = 1280
	photoThumbWidth = 500
)

// Situações de uma carga sob demanda.
const (
	LoadIdle    = "idle"    // pode começar
	LoadRunning = "running" // em andamento
	LoadFailed  = "failed"  // terminou sem nenhum passeio publicado
)

// Loading é o andamento da carga de uma cidade. Vazio quer dizer que não há o que esperar.
type Loading struct{ Status, Stage string }

// Maps é o mapa que confirma os lugares e completa nota, coordenada e fotos.
type Maps interface {
	Find(ctx context.Context, name, city string, near domain.Point) ([]domain.GooglePlace, error)
}

func (s *Ingest) curate(ctx context.Context, city generate.City, t Task) (Result, error) {
	if s.Curator == nil {
		return Result{}, fmt.Errorf("%w: a carga sob demanda precisa de ANTHROPIC_API_KEY", generate.ErrPermanent)
	}
	r := &research{facts: s.Facts, maps: s.Maps, city: t.City, seen: map[string]finding{}}
	o, usage, err := s.Curator.Curate(ctx, city, t.Target, r)
	if err != nil {
		return Result{Usage: usage}, err
	}
	// O que o modelo insistiu em mandar sem confirmação fica de fora.
	var confirmed []generate.Candidate
	for _, c := range o.Places {
		if r.seen[domain.Slug(c.Name)].Confirmed {
			confirmed = append(confirmed, c)
		}
	}
	list, slugs := distinct(confirmed, t.Target)
	if len(list) == 0 {
		return Result{Usage: usage}, errors.New("nenhum passeio foi confirmado")
	}
	res := Result{Outline: &o, Model: s.Generator.Name(), Usage: usage}
	for start := 0; start < len(list); start += onDemandBatch {
		p := placesPayload{Batch: list[start:min(start+onDemandBatch, len(list))], Slugs: slugs, Google: map[string]domain.GooglePlace{}}
		for _, c := range p.Batch {
			slug := domain.Slug(c.Name)
			if g := r.seen[slug].google; g != nil {
				p.Google[slug] = *g
			}
		}
		res.Next = append(res.Next, NewTask{Kind: TaskPlaces, Payload: p})
	}
	return res, nil
}

type finding struct {
	generate.Verdict
	google *domain.GooglePlace
}

// research é o que o curador consulta. O modelo só recebe "confirmado" ou o motivo de não ser: nota,
// horário e fotos do Google não entram na conversa, porque os termos proíbem criar texto a partir deles.
type research struct {
	facts Facts
	maps  Maps
	city  domain.Destination

	mu       sync.Mutex
	seen     map[string]finding // por slug
	checks   int
	reviewed bool
}

// Check confere os candidatos ainda não vistos.
func (r *research) Check(ctx context.Context, list []generate.Candidate) ([]generate.Verdict, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var titles []string
	for _, c := range list {
		if t := wikiTitle(c); t != "" {
			titles = append(titles, t)
		}
	}
	articles, err := r.facts.Articles(ctx, titles)
	if err != nil {
		return nil, err
	}
	out := make([]generate.Verdict, len(list))
	for i, c := range list {
		slug := domain.Slug(c.Name)
		f, ok := r.seen[slug]
		// Um nome recusado antes pode voltar com o artigo certo.
		if !ok || !f.Confirmed {
			if f, err = r.check(ctx, c, articles[wikiTitle(c)]); err != nil {
				return nil, err
			}
			r.seen[slug] = f
		}
		out[i] = f.Verdict
		out[i].Name = c.Name
	}
	return out, nil
}

func (r *research) check(ctx context.Context, c generate.Candidate, a sources.Article) (finding, error) {
	refuse := func(reason string) (finding, error) {
		return finding{Verdict: generate.Verdict{Name: c.Name, Reason: reason}}, nil
	}
	if domain.Slug(c.Name) == "" {
		return refuse("nome vazio")
	}
	near := func(p domain.Point) bool { return r.city.Geo == nil || r.city.Geo.DistanceM(p) <= maxDistanceM }
	if r.maps == nil {
		switch {
		case a.Geo == nil:
			return refuse("sem artigo com coordenada na Wikipedia")
		case !near(*a.Geo):
			return refuse("fica longe demais da cidade")
		}
		return finding{Verdict: generate.Verdict{Name: c.Name, Confirmed: true}}, nil
	}
	if r.checks >= maxChecks {
		return refuse("limite de conferências atingido: entregue a lista com os já confirmados")
	}
	r.checks++
	var at domain.Point
	if r.city.Geo != nil {
		at = *r.city.Geo
	}
	found, err := r.maps.Find(ctx, c.Name, r.city.Name.In(domain.PT)+", "+r.city.CountryName.In(domain.PT), at)
	if err != nil {
		return finding{}, err
	}
	reason := "não encontrado no mapa"
	for _, g := range found {
		// Um artigo longe da cidade é título errado e não serve de prova.
		onArticle := a.Geo != nil && near(*a.Geo) && a.Geo.DistanceM(g.Geo) <= samePlaceM
		if !domain.SameName(c.Name, g.Name) && !onArticle {
			continue
		}
		switch {
		case !g.Geo.Valid() || !near(g.Geo):
			reason = "fica longe demais da cidade"
		case g.Closed:
			reason = "fechou de vez"
		default:
			if other := r.holder(g.ID); other != "" {
				return refuse("é o mesmo lugar que " + other)
			}
			return finding{Verdict: generate.Verdict{Name: c.Name, Confirmed: true}, google: &g}, nil
		}
	}
	return refuse(reason)
}

func (r *research) holder(googleID string) string {
	for _, f := range r.seen {
		if f.google != nil && f.google.ID == googleID {
			return f.Name
		}
	}
	return ""
}

// Review devolve a lista uma vez se houver lugar sem confirmação; na segunda, eles só saem dela.
func (r *research) Review(o generate.Outline) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	var pending []string
	confirmed := 0
	for _, c := range o.Places {
		if r.seen[domain.Slug(c.Name)].Confirmed {
			confirmed++
		} else {
			pending = append(pending, c.Name)
		}
	}
	if confirmed == 0 {
		return errors.New("nenhum lugar da lista foi confirmado por check_places")
	}
	if len(pending) == 0 || r.reviewed {
		return nil
	}
	r.reviewed = true
	return fmt.Errorf("sem confirmação, com o nome exato da lista: %s. Confira com check_places, troque ou tire", strings.Join(pending, "; "))
}

// wikiTitle limpa o título; "|" separa títulos na API da Wikipedia.
func wikiTitle(c generate.Candidate) string {
	t := strings.TrimSpace(c.WikipediaTitle)
	if strings.Contains(t, "|") {
		return ""
	}
	return t
}

// googlePhotos aponta para a rota da API que pede a foto ao Google na hora: o endereço dela expira.
func googlePhotos(placeID string, g domain.GooglePlace) []domain.Photo {
	out := make([]domain.Photo, len(g.Photos))
	for i, f := range g.Photos {
		url := fmt.Sprintf("/v1/catalog/places/%s/google-photos/%d", placeID, i)
		page := f.AuthorURL
		if page == "" {
			page = g.MapsURL
		}
		out[i] = domain.Photo{
			URL: url, ThumbURL: url + "?size=thumb", PageURL: page, Width: f.Width, Height: f.Height,
			Source: domain.SourceGoogle, Author: f.Author, License: "Google Maps",
			LicenseURL: "https://www.google.com/help/terms_maps/", CreditRequired: true,
		}
	}
	return out
}

// PhotoLinks resolve o endereço, válido só por um tempo, de uma foto do Google.
type PhotoLinks interface {
	PhotoURL(ctx context.Context, googleID, author string, width int) (string, error)
}

// GooglePhoto devolve o endereço atual da foto n de um passeio.
func (s *Service) GooglePhoto(ctx context.Context, placeID string, n int, thumb bool) (string, error) {
	if s.Photos == nil {
		return "", ErrNotFound
	}
	p, err := s.AdminPlace(ctx, placeID)
	if err != nil {
		return "", err
	}
	if p.Google == nil || n < 0 || n >= len(p.Google.Photos) {
		return "", ErrNotFound
	}
	width := photoWidth
	if thumb {
		width = photoThumbWidth
	}
	url, err := s.Photos.PhotoURL(ctx, p.Google.ID, p.Google.Photos[n].Author, width)
	if err == nil && url == "" {
		err = ErrNotFound
	}
	return url, err
}
