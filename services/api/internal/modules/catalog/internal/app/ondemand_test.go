package app

import (
	"context"
	"errors"
	"strings"
	"testing"

	"bora/services/api/internal/modules/catalog/internal/domain"
	"bora/services/api/internal/modules/catalog/internal/generate"
	"bora/services/api/internal/modules/catalog/internal/sources"
)

type articles map[string]sources.Article

func (a articles) Articles(context.Context, []string) (map[string]sources.Article, error) {
	return a, nil
}
func (articles) Photos(context.Context, sources.PhotoQuery) ([]domain.Photo, error) { return nil, nil }

type mapOf map[string][]domain.GooglePlace

func (m mapOf) Find(_ context.Context, name, _ string, _ domain.Point) ([]domain.GooglePlace, error) {
	return m[name], nil
}

func TestConferencia(t *testing.T) {
	bonito := domain.Destination{Name: domain.Text{domain.PT: "Bonito"}, Geo: &domain.Point{Lat: -21.12, Lng: -56.48}}
	here := domain.Point{Lat: -21.14, Lng: -56.59}
	r := &research{city: bonito, seen: map[string]finding{}, facts: articles{
		"Blue Grotto": {Geo: &here}, "Capri Grotto": {Geo: &domain.Point{Lat: 40.5, Lng: 14.2}},
	}, maps: mapOf{
		"Gruta do Lago Azul": {{ID: "g1", Name: "Gruta Lago Azul", Geo: here}},
		"Lagoa Azul":         {{ID: "g1", Name: "Lagoa Azul", Geo: here}},
		"Gruta Azul":         {{ID: "g2", Name: "Monumento Natural", Geo: here}},
		"Gruta de Capri":     {{ID: "g3", Name: "Monumento Natural", Geo: here}},
		"Balneário":          {{ID: "g4", Name: "Balneário", Geo: domain.Point{Lat: -23.5, Lng: -46.6}}},
		"Bar Fechado":        {{ID: "g5", Name: "Bar Fechado", Geo: here, Closed: true}},
	}}
	list := []generate.Candidate{
		{Name: "Gruta do Lago Azul"}, {Name: "Lagoa Azul"}, {Name: "Gruta Azul", WikipediaTitle: "Blue Grotto"},
		{Name: "Gruta de Capri", WikipediaTitle: "Capri Grotto"}, {Name: "Balneário"}, {Name: "Bar Fechado"}, {Name: "Torre Inventada"},
	}
	got, err := r.Check(context.Background(), list)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"", "mesmo lugar que Gruta do Lago Azul", "", "não encontrado", "longe demais", "fechou", "não encontrado"} {
		if got[i].Confirmed != (want == "") || !strings.Contains(got[i].Reason, want) {
			t.Errorf("%s: %+v, quero %q", list[i].Name, got[i], want)
		}
	}
	// Conferir de novo o que já foi confirmado não gasta outra consulta.
	before := r.checks
	if _, err := r.Check(context.Background(), list[:1]); err != nil || r.checks != before {
		t.Error("conferiu de novo:", r.checks-before, err)
	}
	// A lista com lugar sem confirmação volta uma vez.
	o := generate.Outline{Places: list}
	if err := r.Review(o); err == nil || !strings.Contains(err.Error(), "Torre Inventada") || strings.Contains(err.Error(), "Gruta Azul") {
		t.Error("primeira entrega:", err)
	}
	if err := r.Review(o); err != nil {
		t.Error("segunda entrega:", err)
	}
	if err := r.Review(generate.Outline{Places: list[6:]}); err == nil {
		t.Error("lista sem nenhum confirmado não serve")
	}

	r.checks = maxChecks
	if got, _ := r.Check(context.Background(), []generate.Candidate{{Name: "Outro"}}); !strings.Contains(got[0].Reason, "limite") {
		t.Errorf("limite de consultas: %+v", got)
	}

	// Sem o mapa, quem confirma é a Wikipedia.
	r = &research{city: bonito, seen: map[string]finding{}, facts: r.facts}
	got, _ = r.Check(context.Background(), list)
	if !got[2].Confirmed || got[0].Confirmed || got[3].Confirmed {
		t.Errorf("só com a Wikipedia: %+v", got)
	}
}

func TestCuradoriaSemChave(t *testing.T) {
	if _, err := (&Ingest{}).curate(context.Background(), generate.City{}, Task{}); !errors.Is(err, generate.ErrPermanent) {
		t.Error(err)
	}
}
