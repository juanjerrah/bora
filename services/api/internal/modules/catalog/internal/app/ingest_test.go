package app

import (
	"testing"

	"bora/services/api/internal/modules/catalog/internal/domain"
	"bora/services/api/internal/modules/catalog/internal/generate"
	"bora/services/api/internal/modules/catalog/internal/sources"
)

func TestCoordenadaDoPasseio(t *testing.T) {
	article := sources.Article{WikidataID: "Q1", Geo: &domain.Point{Lat: 1, Lng: 1}, GeoSource: "wikidata"}
	for _, c := range []struct {
		name     string
		lat      float64
		article  sources.Article
		byItem   bool
		want     float64
		verified bool
	}{
		{"o artigo vence a estimativa", 2, article, false, 1, true},
		{"o item escolhido à mão aceita correção", 2, article, true, 2, false},
		{"sem correção vale a do item", 0, article, true, 1, true},
		{"sem artigo fica a estimativa", 2, sources.Article{}, false, 2, false},
	} {
		s := &Ingest{Generator: generate.Sample{}}
		p := s.toPlace(generate.Place{Slug: "x", Lat: c.lat, Lng: c.lat, Confidence: map[string]string{"geo": "medium"}}, c.article, c.byItem, nil, domain.Destination{})
		if p.Geo == nil || p.Geo.Lat != c.want || (p.Sources["geo"].Source == "wikidata") != c.verified {
			t.Errorf("%s: %+v %+v", c.name, p.Geo, p.Sources["geo"])
		}
	}
}
