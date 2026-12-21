package domain

import (
	"fmt"
	"strings"
	"testing"
)

// showPlan escreve os dias como "1:a/morning 2:b/afternoon".
func showPlan(plan []Stop) string {
	out := make([]string, len(plan))
	for i, s := range plan {
		out[i] = fmt.Sprintf("%d:%s/%s", s.Day, s.PlaceID, s.Period)
	}
	return strings.Join(out, " ")
}

// at põe o passeio num ponto e num melhor horário.
func at(p Place, lat, lng float64, bestTime string) Place {
	p.Lat, p.Lng, p.BestTime = lat, lng, bestTime
	return p
}

func TestPlan(t *testing.T) {
	// No centro de Santiago, dois perto um do outro e um terceiro longe deles.
	mercado := at(half("mercado", 50, allYear), -33.4339, -70.6510, "midday")
	santaLucia := at(half("santa-lucia", 50, allYear), -33.4405, -70.6440, "morning")
	pirque := at(half("pirque", 50, allYear), -33.6350, -70.5730, "any")
	cristobal := at(sanCristobal, -33.4250, -70.6330, "sunset")
	bairro := at(lastarria, -33.4370, -70.6390, "night")
	valpo := at(valparaiso, -33.0472, -71.6127, "any")
	nevado := at(valleNevado, -33.3550, -70.2490, "morning")

	judge := func(t Trip, places ...Place) []Item {
		items := make([]Item, len(places))
		for i, p := range places {
			items[i] = Item{Place: p, Verdict: Judge(p, t)}
		}
		return items
	}
	tests := []struct {
		name   string
		trip   Trip
		places []Place
		want   string
	}{
		{"dia inteiro primeiro; os outros, dois por dia e por período", Trip{1, 4, FullDay},
			[]Place{cristobal, valpo, bairro, mercado},
			"1:valparaiso/morning 2:san-cristobal/sunset 3:mercado/afternoon 3:lastarria/night"},
		{"vizinhos ficam no mesmo dia; o mais longe, sozinho", Trip{1, 3, FullDay},
			[]Place{santaLucia, pirque, mercado},
			"1:pirque/morning 2:santa-lucia/morning 2:mercado/afternoon"},
		{"fora da temporada fica sem dia", Trip{1, 3, FullDay},
			[]Place{nevado, mercado},
			"1:mercado/afternoon"},
		{"só manhãs: um por dia, de manhã; dia inteiro não cabe", Trip{1, 3, Morning},
			[]Place{valpo, santaLucia, mercado},
			"1:santa-lucia/morning 2:mercado/morning"},
		{"o que passa dos dias fica sem dia", Trip{1, 1, FullDay},
			[]Place{valpo, mercado, santaLucia},
			"1:valparaiso/morning"},
		{"qualquer hora vai para a parte mais vazia", Trip{1, 1, FullDay},
			[]Place{santaLucia, at(half("museu", 50, allYear), -33.4400, -70.6450, "any")},
			"1:santa-lucia/morning 1:museu/afternoon"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := showPlan(Plan(judge(tt.trip, tt.places...), tt.trip)); got != tt.want {
				t.Errorf("\ntenho %s\nquero %s", got, tt.want)
			}
		})
	}
}

func TestAnalyzeMontaOsDias(t *testing.T) {
	a := Analyze([]Place{valparaiso}, nil, nil, Trip{1, 2, FullDay})
	if got := showPlan(a.Plan); got != "1:valparaiso/morning" {
		t.Errorf("tenho %s", got)
	}
}
