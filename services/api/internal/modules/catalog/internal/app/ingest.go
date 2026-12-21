package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"log/slog"
	"reflect"
	"slices"
	"strings"

	"bora/services/api/internal/modules/catalog/internal/domain"
	"bora/services/api/internal/modules/catalog/internal/generate"
	"bora/services/api/internal/modules/catalog/internal/sources"
)

// Tipos de tarefa de uma carga.
const (
	TaskOutline = "outline" // a cidade e a lista de passeios
	TaskPlaces  = "places"  // textos e atributos de um lote
	TaskPhotos  = "photos"  // fotos de um passeio
)

const (
	batchSize    = 8 // passeios por pedido: cabe com folga no limite de saída
	photosLimit  = 5
	maxAttempts  = 4 // uma a menos que a fila: quem desiste é a tarefa, e o painel mostra o erro
	sampleOneIn  = 10
	candidateMax = 120
)

// Task é uma tarefa pronta para rodar.
type Task struct {
	ID, JobID, Kind string
	Payload         json.RawMessage
	Attempts        int
	Target          int
	// OnDemand é a carga que uma pessoa disparou ao abrir o baralho: tem alguém esperando, e o que
	// passa nas conferências é publicado sem revisão.
	OnDemand bool
	City     domain.Destination
}

// NewTask é uma tarefa a criar.
type NewTask struct {
	Kind    string
	Payload any
}

// Result é o que uma tarefa grava ao terminar, tudo na mesma transação.
type Result struct {
	Outline *generate.Outline
	Places  []domain.Place
	Photos  []domain.Photo
	PlaceID string // dono de Photos
	Next    []NewTask
	Model   string
	Usage   generate.Usage
}

// Jobs guarda o andamento das cargas.
type Jobs interface {
	// Claim marca a tarefa como em andamento. ok=false: já terminou ou não existe mais.
	Claim(ctx context.Context, taskID string) (t Task, ok bool, err error)
	Finish(ctx context.Context, t Task, r Result) error
	Fail(ctx context.Context, t Task, cause error, giveUp bool) error
	// Release devolve a tarefa sem contar a tentativa (o worker está parando).
	Release(ctx context.Context, t Task) error
	PhotoTarget(ctx context.Context, placeID string) (domain.Place, error)
}

// Facts são as fontes factuais.
type Facts interface {
	Articles(ctx context.Context, titles []string) (map[string]sources.Article, error)
	Photos(ctx context.Context, q sources.PhotoQuery) ([]domain.Photo, error)
}

// Ingest roda as tarefas da carga no worker.
type Ingest struct {
	Jobs      Jobs
	Facts     Facts
	Generator generate.Generator
	// Curator e Maps servem à carga sob demanda. Sem Maps, só a Wikipedia confirma um lugar.
	Curator generate.Curator
	Maps    Maps
	Log     *slog.Logger
}

type placesPayload struct {
	Batch []generate.Candidate `json:"batch"`
	Slugs []string             `json:"slugs"`
	// Google é o que o curador já achou no mapa, por slug.
	Google map[string]domain.GooglePlace `json:"google,omitempty"`
}

type photosPayload struct {
	PlaceID string `json:"place_id"`
}

// Run processa uma tarefa. Devolve erro só quando vale tentar de novo.
func (s *Ingest) Run(ctx context.Context, taskID string) error {
	t, ok, err := s.Jobs.Claim(ctx, taskID)
	if err != nil || !ok {
		return err
	}
	r, err := s.run(ctx, t)
	if err == nil {
		err = s.Jobs.Finish(ctx, t, r)
	}
	if err == nil {
		s.Log.Info("tarefa da carga pronta", "city", t.City.Slug, "kind", t.Kind, "output_tokens", r.Usage.OutputTokens)
		return nil
	}
	if ctx.Err() != nil {
		return errors.Join(err, s.Jobs.Release(context.WithoutCancel(ctx), t))
	}
	giveUp := errors.Is(err, generate.ErrPermanent) || errors.Is(err, sources.ErrDenied) || t.Attempts >= maxAttempts ||
		// Cada curadoria é uma conversa inteira com o modelo, e há alguém esperando.
		t.OnDemand && t.Kind == TaskOutline && t.Attempts >= maxCurations
	s.Log.Warn("tarefa da carga falhou", "city", t.City.Slug, "kind", t.Kind, "attempt", t.Attempts, "give_up", giveUp, "error", err)
	if failErr := s.Jobs.Fail(ctx, t, err, giveUp); failErr != nil {
		return failErr
	}
	if giveUp {
		return nil
	}
	return err
}

func (s *Ingest) run(ctx context.Context, t Task) (Result, error) {
	city := generate.City{Slug: t.City.Slug, Name: t.City.Name.In(domain.EN), Country: t.City.CountryName.In(domain.EN)}
	switch t.Kind {
	case TaskOutline:
		if t.OnDemand {
			return s.curate(ctx, city, t)
		}
		return s.outline(ctx, city, t.Target)
	case TaskPlaces:
		var p placesPayload
		if err := json.Unmarshal(t.Payload, &p); err != nil {
			return Result{}, fmt.Errorf("%w: %w", generate.ErrPermanent, err)
		}
		return s.places(ctx, city, p, t.City)
	case TaskPhotos:
		var p photosPayload
		if err := json.Unmarshal(t.Payload, &p); err != nil {
			return Result{}, fmt.Errorf("%w: %w", generate.ErrPermanent, err)
		}
		return s.photos(ctx, city, p.PlaceID)
	}
	return Result{}, fmt.Errorf("%w: tarefa %q desconhecida", generate.ErrPermanent, t.Kind)
}

func (s *Ingest) outline(ctx context.Context, city generate.City, target int) (Result, error) {
	o, usage, err := s.Generator.Outline(ctx, city, target)
	if err != nil {
		return Result{}, err
	}
	list, slugs := distinct(o.Places, target)
	r := Result{Outline: &o, Model: s.Generator.Name(), Usage: usage}
	for batch := range slices.Chunk(list, batchSize) {
		r.Next = append(r.Next, NewTask{Kind: TaskPlaces, Payload: placesPayload{Batch: batch, Slugs: slugs}})
	}
	return r, nil
}

// distinct tira os nomes repetidos ou inválidos e corta no tamanho pedido.
func distinct(places []generate.Candidate, target int) (list []generate.Candidate, slugs []string) {
	for _, c := range places {
		slug := domain.Slug(c.Name)
		if slug == "" || len(slug) > candidateMax || slices.Contains(slugs, slug) || len(list) == target {
			continue
		}
		slugs = append(slugs, slug)
		list = append(list, c)
	}
	return list, slugs
}

func (s *Ingest) places(ctx context.Context, city generate.City, p placesPayload, dest domain.Destination) (Result, error) {
	var titles []string
	for _, c := range p.Batch {
		if t := wikiTitle(c); t != "" {
			titles = append(titles, t)
		}
	}
	articles, err := s.Facts.Articles(ctx, titles)
	if err != nil {
		return Result{}, err
	}
	facts := make([]generate.Facts, 0, len(p.Batch))
	for _, c := range p.Batch {
		facts = append(facts, generate.Facts{Candidate: c, Slug: domain.Slug(c.Name), Extract: articles[strings.TrimSpace(c.WikipediaTitle)].Extract})
	}
	written, usage, err := s.Generator.Places(ctx, city, facts, p.Slugs)
	if err != nil {
		return Result{}, err
	}
	r := Result{Model: s.Generator.Name(), Usage: usage}
	var problems []error
	for _, f := range facts {
		i := slices.IndexFunc(written, func(w generate.Place) bool { return w.Slug == f.Slug })
		if i < 0 {
			problems = append(problems, fmt.Errorf("%s não veio na resposta", f.Slug))
			continue
		}
		article := articles[strings.TrimSpace(f.WikipediaTitle)]
		byItem := article.WikidataID != "" && article.WikidataID == strings.TrimSpace(f.WikipediaTitle)
		place := s.toPlace(written[i], article, byItem, p.Slugs, dest)
		if g, ok := p.Google[f.Slug]; ok {
			place.Google, place.Geo = &g, &g.Geo
			place.Sources["geo"] = domain.Source{Source: domain.SourceGoogle, Confidence: "high"}
		}
		if err := place.Validate(); err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", f.Slug, err))
			continue
		}
		r.Places = append(r.Places, place)
	}
	// Um lote com defeito é pedido de novo inteiro: gravar a metade esconderia o que faltou.
	return r, errors.Join(problems...)
}

// toPlace junta o texto gerado com os fatos da Wikipedia, que têm prioridade. Quem escolheu o
// passeio pelo item do Wikidata (byItem) pode corrigir a coordenada dele.
func (s *Ingest) toPlace(w generate.Place, a sources.Article, byItem bool, slugs []string, dest domain.Destination) domain.Place {
	p := domain.Place{
		DestinationID: dest.ID, Slug: w.Slug, Name: w.Name, Kind: w.Kind, Neighborhood: w.Neighborhood,
		Categories: w.Categories, Description: w.Description, About: w.About, Tips: w.Tips,
		DurationMin: w.DurationMin, DurationMax: w.DurationMax, BestTime: w.BestTime, FullDay: w.FullDay,
		SeasonMonths: w.SeasonMonths, PeriodFit: w.PeriodFit, Popularity: w.Popularity,
		WikipediaTitle: a.Title, WikidataID: a.WikidataID, Sources: domain.Sources{},
	}
	for _, alt := range w.Alternatives {
		if alt != w.Slug && slices.Contains(slugs, alt) && !slices.Contains(p.Alternatives, alt) {
			p.Alternatives = append(p.Alternatives, alt)
		}
	}
	for field, confidence := range w.Confidence {
		if slices.Contains(domain.Confidences, confidence) {
			p.Sources[field] = domain.Source{Source: s.Generator.Name(), Confidence: confidence}
		}
	}
	g := domain.Point{Lat: w.Lat, Lng: w.Lng}
	switch {
	case g.Valid() && byItem: // foi conferida: há item do Wikidata com o ponto errado
		p.Geo = &g
	case a.Geo != nil:
		p.Geo = a.Geo
		p.Sources["geo"] = domain.Source{Source: a.GeoSource, Confidence: "high"}
	case g.Valid():
		p.Geo = &g
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(dest.Slug + "/" + w.Slug))
	p.TranslationSample = h.Sum32()%sampleOneIn == 0
	return p
}

func (s *Ingest) photos(ctx context.Context, city generate.City, placeID string) (Result, error) {
	p, err := s.Jobs.PhotoTarget(ctx, placeID)
	if errors.Is(err, ErrNotFound) {
		return Result{}, nil // o passeio foi apagado; não há o que fazer
	}
	if err != nil {
		return Result{}, err
	}
	photos, err := s.Facts.Photos(ctx, sources.PhotoQuery{
		WikidataID: p.WikidataID, Name: p.Name.In(domain.EN), City: city.Name, Limit: photosLimit,
		Local: fmt.Sprintf("%q %q", p.Name.In(domain.PT), p.DestinationName.In(domain.PT)),
	})
	if err == nil && len(photos) == 0 && p.Google != nil {
		photos = googlePhotos(placeID, *p.Google)
	}
	return Result{PlaceID: placeID, Photos: photos}, err
}

func equalJSON(a, b any) bool {
	if reflect.DeepEqual(a, b) {
		return true
	}
	x, errX := json.Marshal(a)
	y, errY := json.Marshal(b)
	return errX == nil && errY == nil && string(x) == string(y)
}
