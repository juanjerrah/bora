package domain

import (
	"errors"
	"slices"
	"testing"
)

func validPlace() Place {
	text := Text{PT: "a", EN: "b", ES: "c"}
	fit := map[string]Fit{}
	for _, p := range Periods {
		fit[p] = Fit{Status: "fits"}
	}
	return Place{
		Slug: "x", Name: text, Kind: text, Description: text, About: text, Categories: []string{"museums"},
		Geo: &Point{Lat: -22.95, Lng: -43.21}, DurationMin: 60, DurationMax: 90, BestTime: "morning",
		SeasonMonths: []int{1, 2}, PeriodFit: fit, Photos: []Photo{{}},
		Sources: Sources{"geo": {Source: "wikipedia", Confidence: "high"}},
	}
}

func TestValidate(t *testing.T) {
	if err := validPlace().ValidateApproval(); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*Place){
		"categoria desconhecida": func(p *Place) { p.Categories = []string{"parques"} },
		"categoria repetida":     func(p *Place) { p.Categories = []string{"museums", "museums"} },
		"duração invertida":      func(p *Place) { p.DurationMax = 30 },
		"sem temporada":          func(p *Place) { p.SeasonMonths = nil },
		"mês 13":                 func(p *Place) { p.SeasonMonths = []int{13} },
		"falta um período":       func(p *Place) { delete(p.PeriodFit, "night") },
		"coordenada zerada":      func(p *Place) { p.Geo = &Point{} },
	} {
		p := validPlace()
		change(&p)
		if err := p.Validate(); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: quero ErrInvalid, veio %v", name, err)
		}
	}
	for name, change := range map[string]func(*Place){
		"sem mapa":   func(p *Place) { p.Geo = nil },
		"sem inglês": func(p *Place) { p.About = Text{PT: "a"} },
	} {
		p := validPlace()
		change(&p)
		if p.Validate() != nil || p.ValidateApproval() == nil {
			t.Errorf("%s: serve de rascunho, mas não pode publicar", name)
		}
	}
}

func TestWarnings(t *testing.T) {
	p := validPlace()
	if w := p.Warnings(); len(w) != 0 {
		t.Fatalf("sem motivo para avisos: %v", w)
	}
	p.Sources = Sources{"geo": {Source: "claude-opus-5-5"}, "season": {Confidence: "low"}}
	p.Photos, p.DestinationDistanceKm, p.Name = nil, 90, Text{PT: "a", EN: "b"}
	want := []string{"geo_unverified", "far_from_city", "no_photos", "low_confidence_season", "missing_translation"}
	if w := p.Warnings(); !slices.Equal(w, want) {
		t.Fatalf("quero %v, veio %v", want, w)
	}
}

func TestTextos(t *testing.T) {
	if got := (Text{PT: "Roma", EN: "Rome"}).In(ES); got != "Rome" {
		t.Errorf("sem tradução cai para inglês (P-25): %q", got)
	}
	if got := Normalize("  São  JOÃO d'El-Rei "); got != "sao joao d'el-rei" {
		t.Errorf("Normalize: %q", got)
	}
	if got := Slug("Museu d’Orsay (7º)"); got != "museu-d-orsay-7" {
		t.Errorf("Slug: %q", got)
	}
	if got := SearchText(Text{PT: "Londres", EN: "London", ES: "Londres"}); got != "londres london" {
		t.Errorf("SearchText: %q", got)
	}
}

// Os valores esperados são os do design ("650 m · 8 min a pé", "2,4 km · 10 min de carro").
func TestTravel(t *testing.T) {
	for _, c := range []struct {
		m    float64
		mode string
		min  int
	}{{300, "walk", 4}, {650, "walk", 8}, {2400, "car", 10}, {3100, "car", 12}, {5, "walk", 1}} {
		if mode, minutes := Travel(c.m); mode != c.mode || minutes != c.min {
			t.Errorf("%v m: %s %d, quero %s %d", c.m, mode, minutes, c.mode, c.min)
		}
	}
}
