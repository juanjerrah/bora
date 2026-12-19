package domain

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// Santiago, como no design: a maioria o ano todo, neve só de junho a setembro.
var (
	allYear = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}
	snow    = []int{6, 7, 8, 9}

	valleNevado = fullDay("valle-nevado", snow, "el-morado", "farellones")
	valparaiso  = fullDay("valparaiso", allYear, "vina-del-mar", "lastarria")
	elMorado    = fullDay("el-morado", []int{1, 2, 3, 11, 12})
	farellones  = fullDay("farellones", snow)
	vinaDelMar  = fullDay("vina-del-mar", allYear)

	conchaYToro = Place{ID: "concha-y-toro", Slug: "concha-y-toro", SeasonMonths: allYear, PeriodFit: map[string]Fit{
		FullDay: {Adjust, "Ocupa meio dia"}, Morning: {Fits, ""}, Afternoon: {Fits, ""}, Night: {No, "Fecha no fim da tarde"},
	}}
	sanCristobal = Place{ID: "san-cristobal", Slug: "san-cristobal", SeasonMonths: allYear, PeriodFit: map[string]Fit{
		FullDay: {Fits, ""}, Morning: {Adjust, "O pôr do sol é o ponto alto"}, Afternoon: {Fits, ""}, Night: {Adjust, "Confira o funicular"},
	}}
	lastarria = Place{ID: "lastarria", Slug: "lastarria", SeasonMonths: allYear, PeriodFit: map[string]Fit{
		FullDay: {Fits, ""}, Morning: {Adjust, "De manhã ainda está calmo"}, Afternoon: {Fits, ""}, Night: {Fits, ""},
	}}

	itinerary = []Place{valleNevado, conchaYToro, sanCristobal, valparaiso, lastarria}
	santiago  = append([]Place{elMorado, farellones, vinaDelMar}, itinerary...)
)

func fullDay(slug string, months []int, alternatives ...string) Place {
	no := Fit{No, "Precisa do dia inteiro"}
	return Place{ID: slug, Slug: slug, FullDay: true, SeasonMonths: months, Alternatives: alternatives,
		PeriodFit: map[string]Fit{FullDay: {Fits, ""}, Morning: no, Afternoon: no, Night: no}}
}

func half(slug string, popularity int, months []int) Place {
	return Place{ID: slug, Slug: slug, Popularity: popularity, SeasonMonths: months, PeriodFit: map[string]Fit{
		FullDay: {Fits, ""}, Morning: {Fits, ""}, Afternoon: {Adjust, "Melhor cedo"}, Night: {No, "Fechado"},
	}}
}

func TestJudge(t *testing.T) {
	const january, july = 1, 7
	tests := []struct {
		name     string
		place    Place
		month    int
		freeTime string
		want     Verdict
	}{
		{"neve em janeiro", valleNevado, january, FullDay, Verdict{No, OutOfSeason, ""}},
		{"neve em julho", valleNevado, july, FullDay, Verdict{Fits, TakesFullDay, ""}},
		{"a temporada começa no primeiro mês dela", valleNevado, 6, FullDay, Verdict{Fits, TakesFullDay, ""}},
		{"e termina depois do último", valleNevado, 10, FullDay, Verdict{No, OutOfSeason, ""}},
		{"temporada que vira o ano: dezembro", elMorado, 12, FullDay, Verdict{Fits, TakesFullDay, ""}},
		{"temporada que vira o ano: abril", elMorado, 4, FullDay, Verdict{No, OutOfSeason, ""}},
		{"a temporada pesa mais que o dia inteiro", valleNevado, january, Morning, Verdict{No, OutOfSeason, ""}},

		{"bate-volta com o dia inteiro", valparaiso, january, FullDay, Verdict{Fits, TakesFullDay, ""}},
		{"bate-volta só de manhã", valparaiso, january, Morning, Verdict{No, NeedsFullDay, ""}},
		{"bate-volta só à tarde", valparaiso, january, Afternoon, Verdict{No, NeedsFullDay, ""}},
		{"bate-volta só à noite", valparaiso, january, Night, Verdict{No, NeedsFullDay, ""}},
		{"dia inteiro não cabe na manhã nem se o catálogo disser que sim", Place{FullDay: true, PeriodFit: map[string]Fit{Morning: {Fits, ""}}},
			january, Morning, Verdict{No, NeedsFullDay, ""}},

		{"vinícola só de manhã", conchaYToro, january, Morning, Verdict{Fits, GoodFit, ""}},
		{"vinícola só à noite", conchaYToro, january, Night, Verdict{No, PoorPeriod, "Fecha no fim da tarde"}},
		{"mirante só de manhã", sanCristobal, january, Morning, Verdict{Adjust, PoorPeriod, "O pôr do sol é o ponto alto"}},
		{"mirante só à tarde", sanCristobal, january, Afternoon, Verdict{Fits, GoodFit, ""}},
		{"bairro de bares só à noite", lastarria, january, Night, Verdict{Fits, GoodFit, ""}},
		{"meio dia com o dia todo livre combina, com o aviso", conchaYToro, january, FullDay, Verdict{Fits, GoodFit, "Ocupa meio dia"}},

		{"sem temporada informada, vale o ano todo", Place{PeriodFit: map[string]Fit{Night: {Fits, ""}}}, january, Night, Verdict{Fits, GoodFit, ""}},
		{"sem encaixe informado, não inventa problema", Place{SeasonMonths: allYear}, january, Night, Verdict{Fits, GoodFit, ""}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Judge(tt.place, Trip{Month: tt.month, Days: 5, FreeTime: tt.freeTime}); got != tt.want {
				t.Errorf("\ntenho %+v\nquero %+v", got, tt.want)
			}
		})
	}
}

func TestCapacity(t *testing.T) {
	a, b, c := half("a", 0, allYear), half("b", 0, allYear), half("c", 0, allYear)
	tests := []struct {
		name         string
		chosen       []Place
		trip         Trip
		needed, free int
	}{
		{"Santiago em julho, 5 dias: 2 inteiros + 3 meios", itinerary, Trip{7, 5, FullDay}, 4, 1},
		{"em janeiro a neve não conta", itinerary, Trip{1, 5, FullDay}, 3, 2},
		{"só manhãs: um por dia, sem os bate-voltas", itinerary, Trip{1, 5, Morning}, 3, 2},
		{"só noites: a vinícola também sai", itinerary, Trip{1, 5, Night}, 2, 3},
		{"na medida", []Place{valparaiso, a, b}, Trip{1, 2, FullDay}, 2, 0},
		{"faltam dias", itinerary, Trip{7, 2, FullDay}, 4, -2},
		{"meio dia sozinho ocupa o dia", []Place{a}, Trip{1, 1, FullDay}, 1, 0},
		{"três meios pedem dois dias", []Place{a, b, c}, Trip{1, 3, FullDay}, 2, 1},
		{"três manhãs pedem três dias", []Place{a, b, c}, Trip{1, 3, Morning}, 3, 0},
		{"roteiro vazio", nil, Trip{1, 4, FullDay}, 0, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Analyze(tt.chosen, nil, nil, tt.trip).Capacity
			if got != (Capacity{tt.needed, tt.free}) {
				t.Errorf("tenho %+v, quero precisar de %d e sobrar %d", got, tt.needed, tt.free)
			}
		})
	}
}

func TestAlternative(t *testing.T) {
	without := func(slug string) []Place {
		var out []Place
		for _, p := range santiago {
			if p.Slug != slug {
				out = append(out, p)
			}
		}
		return out
	}
	tests := []struct {
		name   string
		place  Place
		others []Place
		trip   Trip
		want   string
	}{
		{"neve em janeiro vira trilha", valleNevado, santiago, Trip{1, 5, FullDay}, "el-morado"},
		{"a troca também respeita a temporada", valleNevado, santiago, Trip{4, 5, FullDay}, ""},
		{"a troca também respeita o tempo livre", valparaiso, santiago, Trip{1, 5, Night}, "lastarria"},
		{"sem uma que combine, serve a que pede ajuste", valparaiso, santiago, Trip{1, 5, Morning}, "lastarria"},
		{"fora do ar não é troca", valleNevado, without("el-morado"), Trip{1, 5, FullDay}, ""},
		{"já no roteiro não é troca", valparaiso, []Place{vinaDelMar}, Trip{1, 5, Night}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			item := Analyze([]Place{tt.place}, tt.others, nil, tt.trip).Items[0]
			got := ""
			if item.Alternative != nil {
				got = item.Alternative.Slug
			}
			if item.Status != No || got != tt.want {
				t.Errorf("%s com troca %q, quero %q", item.Status, got, tt.want)
			}
		})
	}
	if item := Analyze([]Place{valleNevado, elMorado}, santiago, nil, Trip{1, 5, FullDay}).Items[0]; item.Alternative != nil {
		t.Errorf("sugeriu %s, que já está no roteiro", item.Alternative.Slug)
	}
	if item := Analyze([]Place{conchaYToro}, santiago, nil, Trip{1, 5, FullDay}).Items[0]; item.Alternative != nil {
		t.Error("o que combina não precisa de troca")
	}
}

func TestSuggestedMonth(t *testing.T) {
	whales := fullDay("baleias", []int{9, 10, 11})
	tests := []struct {
		name   string
		chosen []Place
		month  int
		want   int
	}{
		{"de janeiro para o meio da temporada", itinerary, 1, 7},
		{"depois de julho, agosto chega antes", []Place{fullDay("x", []int{6, 7, 8, 9, 10})}, 11, 8},
		{"o mês que também serve aos outros ganha", []Place{valleNevado, whales}, 1, 9},
		{"temporada que vira o ano", []Place{fullDay("x", []int{11, 12, 1, 2, 3})}, 6, 1},
		{"temporada de um mês", []Place{fullDay("x", []int{4})}, 5, 4},
		{"na temporada, nenhum", []Place{valleNevado}, 7, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Analyze(tt.chosen, nil, nil, Trip{tt.month, 5, FullDay}).Items[0].SuggestedMonth; got != tt.want {
				t.Errorf("tenho %d, quero %d", got, tt.want)
			}
		})
	}
}

func TestSuggestions(t *testing.T) {
	museum, market, bloom := half("museu", 90, allYear), half("mercado", 70, allYear), half("florada", 20, []int{9, 10})
	trip := fullDay("bate-volta", allYear)
	trip.Popularity = 99
	live := []Place{trip, museum, market, bloom}
	tests := []struct {
		name   string
		chosen []Place
		seen   string
		trip   Trip
		want   string
	}{
		{"as mais populares, até três", nil, "", Trip{1, 5, FullDay}, "bate-volta museu mercado"},
		{"a da época vem primeiro", nil, "", Trip{9, 5, FullDay}, "florada bate-volta museu"},
		{"as recusadas vão para o fim", nil, "bate-volta museu", Trip{9, 5, FullDay}, "florada mercado bate-volta"},
		{"sem dias livres, nenhuma", []Place{valparaiso}, "", Trip{1, 1, FullDay}, ""},
		{"sobra meio dia: só o que cabe nele", []Place{conchaYToro}, "", Trip{1, 1, FullDay}, "museu mercado"},
		{"só manhãs: sem bate-volta", nil, "", Trip{1, 5, Morning}, "museu mercado"},
		{"o que pede ajuste não é sugestão", nil, "", Trip{1, 5, Afternoon}, ""},
		{"o que já está no roteiro não volta", []Place{museum}, "", Trip{1, 5, FullDay}, "bate-volta mercado"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seen := map[string]bool{}
			for _, id := range strings.Fields(tt.seen) {
				seen[id] = true
			}
			var got []string
			for _, p := range Analyze(tt.chosen, live, seen, tt.trip).Suggestions {
				got = append(got, p.ID)
			}
			if s := strings.Join(got, " "); s != tt.want {
				t.Errorf("\ntenho %s\nquero %s", s, tt.want)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	for _, ok := range []Trip{{1, 1, FullDay}, {12, 14, Night}} {
		if err := ok.Validate(); err != nil {
			t.Errorf("%+v: %v", ok, err)
		}
	}
	for _, bad := range []Trip{{0, 5, FullDay}, {13, 5, FullDay}, {1, 0, FullDay}, {1, 15, FullDay}, {1, 5, ""}, {1, 5, "sunset"}} {
		t.Run(fmt.Sprintf("%+v", bad), func(t *testing.T) {
			if err := bad.Validate(); !errors.Is(err, ErrInvalid) {
				t.Errorf("aceitou: %v", err)
			}
		})
	}
}
