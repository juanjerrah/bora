// Package catalog: Cidades, passeios, atributos e traduções. Fonte da verdade do catálogo.
//
// Este pacote é a única porta de entrada do módulo. Ele não importa outros
// módulos; fala com eles por eventos (outbox → RabbitMQ) ou por portas
// ligadas em cmd/api/wiring.
package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"bora/services/api/internal/modules/catalog/internal/app"
	"bora/services/api/internal/modules/catalog/internal/domain"
	"bora/services/api/internal/modules/catalog/internal/generate"
	"bora/services/api/internal/modules/catalog/internal/httpapi"
	"bora/services/api/internal/modules/catalog/internal/infra"
	"bora/services/api/internal/modules/catalog/internal/sources"
	"bora/services/api/internal/platform/config"
	"bora/services/api/internal/platform/events"
	"bora/services/api/internal/platform/messaging"
	"bora/services/api/internal/platform/module"
)

// Name é o nome do módulo e do seu schema no PostgreSQL.
const Name = "catalog"

// Module implementa module.Module e module.Subscriber.
type Module struct {
	deps  module.Deps
	cfg   config.Catalog
	store *infra.Store
}

// New cria o módulo com as dependências entregues pela raiz de composição.
func New(deps module.Deps, cfg config.Catalog) *Module {
	return &Module{deps: deps.WithModule(Name), cfg: cfg, store: &infra.Store{DB: deps.DB, Module: Name}}
}

// Name devolve o nome do módulo.
func (m *Module) Name() string { return Name }

// RegisterRoutes liga as rotas do módulo.
func (m *Module) RegisterRoutes(mux *http.ServeMux) {
	h := &httpapi.Handler{Svc: &app.Service{Catalog: m.store, Admin: m.store}, Log: m.deps.Log}
	h.Register(mux)
}

// Subscriptions liga as filas da carga por IA (P-23). São eventos do próprio módulo: a API
// grava o pedido no outbox e o worker o executa.
func (m *Module) Subscriptions() []messaging.Subscription {
	var gen generate.Generator = generate.Sample{}
	if m.cfg.AnthropicAPIKey != "" {
		gen = generate.NewClaude(m.cfg.AnthropicAPIKey, m.cfg.Model, m.cfg.Effort)
	}
	m.deps.Log.Info("gerador do catálogo", "source", gen.Name())
	return append(m.subscriptions(gen, sources.New(m.cfg.UserAgent, m.cfg.UnsplashKey, m.cfg.PexelsKey)), m.ratings())
}

// ratings copia a nota de cada passeio, que é do módulo reviews, para as listas a mostrarem.
func (m *Module) ratings() messaging.Subscription {
	type payload struct {
		PlaceID    string    `json:"place_id"`
		Average    *float64  `json:"average"`
		Count      int       `json:"count"`
		ComputedAt time.Time `json:"computed_at"`
	}
	return messaging.Subscription{
		Queue: "catalog.ratings", Events: []string{"reviews.stats_updated.v1"},
		Handle: messaging.Decoded(func(ctx context.Context, p payload) error {
			return m.store.SaveRating(ctx, p.PlaceID, p.Average, p.Count, p.ComputedAt)
		}),
	}
}

func (m *Module) subscriptions(gen generate.Generator, facts app.Facts) []messaging.Subscription {
	ingest := &app.Ingest{Jobs: m.store, Facts: facts, Generator: gen, Log: m.deps.Log}
	handle := func(ctx context.Context, e events.Envelope) error {
		var p struct {
			TaskID string `json:"task_id"`
		}
		if err := json.Unmarshal(e.Payload, &p); err != nil {
			return err
		}
		return ingest.Run(ctx, p.TaskID)
	}
	return []messaging.Subscription{
		{Queue: "catalog.ingest", Events: []string{infra.EventTaskQueued}, Workers: 4, Prefetch: 1, Handle: handle},
		{Queue: "catalog.photos", Events: []string{infra.EventPhotosQueued}, Workers: 2, Prefetch: 1, Handle: handle},
	}
}

// Place é o que outros módulos podem saber de um passeio. Eles declaram a própria porta e
// cmd/*/wiring a liga a este módulo.
type Place struct {
	ID, DestinationID, Slug string
	Categories              []string
	Popularity              int
	BestTime                string
	// Lat e Lng são 0 se o passeio não tem ponto no mapa.
	Lat, Lng float64
	// Atributos que o Refinar usa (P-21).
	FullDay      bool
	SeasonMonths []int
	// PeriodFit tem as chaves full_day, morning, afternoon e night.
	PeriodFit map[string]Fit
	// Alternatives são slugs do mesmo destino.
	Alternatives []string
	// View é o passeio como a API pública o mostra (esquema Place do OpenAPI).
	View any
}

// Fit diz se um passeio cabe num período (fits, adjust ou no) e, se não cabe bem, por quê.
type Fit struct{ Status, Reason string }

func toPlaces(list []domain.Place, lang string) []Place {
	out := make([]Place, len(list))
	for i, p := range list {
		fits := make(map[string]Fit, len(p.PeriodFit))
		for period, f := range p.PeriodFit {
			fits[period] = Fit{Status: f.Status, Reason: f.Reason.In(lang)}
		}
		out[i] = Place{
			ID: p.ID, DestinationID: p.DestinationID, Slug: p.Slug, Categories: p.Categories, Popularity: p.Popularity,
			BestTime: p.BestTime, FullDay: p.FullDay, SeasonMonths: p.SeasonMonths, PeriodFit: fits,
			Alternatives: p.Alternatives, View: httpapi.PlaceView(p, lang),
		}
		if p.Geo != nil {
			out[i].Lat, out[i].Lng = p.Geo.Lat, p.Geo.Lng
		}
	}
	return out
}

// LivePlaces lista os passeios publicados de uma cidade, do mais para o menos popular.
func (m *Module) LivePlaces(ctx context.Context, destinationID, lang string) ([]Place, error) {
	// P-22: uma cidade tem até 60 passeios; a folga cobre o que entrar pelo painel.
	list, _, err := m.store.Places(ctx, destinationID, 500, 0)
	return toPlaces(list, lang), err
}

// LivePlace busca um passeio publicado; o segundo valor é false se ele não existe ou saiu do ar.
func (m *Module) LivePlace(ctx context.Context, id string) (Place, bool, error) {
	p, err := m.store.Place(ctx, id)
	if errors.Is(err, app.ErrNotFound) {
		return Place{}, false, nil
	}
	if err != nil {
		return Place{}, false, err
	}
	return toPlaces([]domain.Place{p}, "")[0], true, nil
}

// PlacesByID busca passeios em lote, publicados ou não: quem já guardou um passeio continua
// vendo o nome dele depois que sai do ar.
func (m *Module) PlacesByID(ctx context.Context, ids []string, lang string) ([]Place, error) {
	list, err := m.store.PlacesByID(ctx, ids)
	return toPlaces(list, lang), err
}

// DestinationViews busca cidades em lote, por id, como a API pública as mostra (esquema
// Destination do OpenAPI). Vale também para cidade que saiu do ar.
func (m *Module) DestinationViews(ctx context.Context, ids []string, lang string) (map[string]any, error) {
	list, err := m.store.DestinationsByID(ctx, ids)
	out := make(map[string]any, len(list))
	for _, d := range list {
		out[d.ID] = httpapi.DestinationView(d, lang)
	}
	return out, err
}

// CountryCodes devolve o país (ISO de 2 letras) de cada cidade.
func (m *Module) CountryCodes(ctx context.Context, destinationIDs []string) (map[string]string, error) {
	list, err := m.store.DestinationsByID(ctx, destinationIDs)
	out := make(map[string]string, len(list))
	for _, d := range list {
		out[d.ID] = d.CountryCode
	}
	return out, err
}
