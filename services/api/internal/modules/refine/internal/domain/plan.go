package domain

import (
	"cmp"
	"math"
	"slices"
)

// Períodos do dia, na ordem em que acontecem. São os mesmos do roteiro (RF-31).
const (
	PeriodMorning   = "morning"
	PeriodAfternoon = "afternoon"
	PeriodSunset    = "sunset"
	PeriodNight     = "night"
)

var periods = []string{PeriodMorning, PeriodAfternoon, PeriodSunset, PeriodNight}

// Stop é um passeio num dia dos dias montados.
type Stop struct {
	PlaceID string
	Day     int
	Period  string
}

// Plan monta os dias da viagem com o que faz sentido nela (P-06), sem IA e sem rota de verdade:
//   - um passeio de dia inteiro fica com um dia só para ele, e esses dias vêm primeiro;
//   - os outros vão em grupos do tamanho que cabe num dia (dois com o dia todo livre, um com só
//     parte dele), como na conta da capacidade. Os pares mais próximos se juntam primeiro, e os
//     dias seguem um caminho de vizinho mais perto;
//   - dentro do dia, a ordem é a dos períodos.
//
// O que não faz sentido e o que passa dos dias da viagem fica sem dia. Os dias que sobram ficam
// livres, para as sugestões.
func Plan(items []Item, t Trip) []Stop {
	var full, parts []Place
	for _, item := range items {
		switch {
		case item.Status == No:
		case item.FullDay:
			full = append(full, item.Place)
		default:
			parts = append(parts, item.Place)
		}
	}
	perDay := 1
	if t.FreeTime == FullDay {
		perDay = 2
	}
	var groups [][]Place
	for _, p := range full {
		groups = append(groups, []Place{p})
	}
	groups = append(groups, group(parts, perDay)...)

	var out []Stop
	for i, group := range groups[:min(len(groups), t.Days)] {
		day := make([]Stop, 0, len(group))
		for _, p := range group {
			day = append(day, Stop{PlaceID: p.ID, Day: i + 1, Period: period(p, t.FreeTime, day)})
		}
		slices.SortStableFunc(day, func(a, b Stop) int {
			return cmp.Compare(slices.Index(periods, a.Period), slices.Index(periods, b.Period))
		})
		out = append(out, day...)
	}
	return out
}

// period escolhe o período de um passeio no dia. Com só parte do dia livre, é essa parte. Com o
// dia todo, vale o melhor horário do catálogo; "qualquer hora" vai para a manhã ou a tarde, a que
// estiver mais vazia.
func period(p Place, freeTime string, day []Stop) string {
	switch freeTime {
	case Morning:
		return PeriodMorning
	case Afternoon:
		return PeriodAfternoon
	case Night:
		return PeriodNight
	}
	if p.FullDay {
		return PeriodMorning
	}
	switch p.BestTime {
	case "early_morning", "morning":
		return PeriodMorning
	case "midday", "afternoon":
		return PeriodAfternoon
	case "sunset":
		return PeriodSunset
	case "night":
		return PeriodNight
	}
	if slices.ContainsFunc(day, func(s Stop) bool { return s.Period == PeriodMorning }) {
		return PeriodAfternoon
	}
	return PeriodMorning
}

// group junta os passeios em grupos de até size, na ordem do caminho. Com size 2, junta o par mais
// próximo, depois o mais próximo do que sobrou, e assim por diante.
func group(list []Place, size int) [][]Place {
	order := route(list)
	if size < 2 {
		return slices.Collect(slices.Chunk(order, 1))
	}
	rest := slices.Clone(order)
	var out [][]Place
	for len(rest) > 1 {
		a, b := 0, 1
		for i := range rest {
			for j := i + 1; j < len(rest); j++ {
				if distance(rest[i], rest[j]) < distance(rest[a], rest[b]) {
					a, b = i, j
				}
			}
		}
		out = append(out, []Place{rest[a], rest[b]})
		rest = slices.Delete(rest, b, b+1)
		rest = slices.Delete(rest, a, a+1)
	}
	if len(rest) == 1 {
		out = append(out, rest)
	}
	// Os dias na ordem do caminho, pelo passeio que chega primeiro nele.
	first := func(g []Place) int {
		return min(slices.IndexFunc(order, func(p Place) bool { return p.ID == g[0].ID }),
			slices.IndexFunc(order, func(p Place) bool { return p.ID == g[len(g)-1].ID }))
	}
	slices.SortStableFunc(out, func(x, y []Place) int { return cmp.Compare(first(x), first(y)) })
	return out
}

// route ordena os passeios por um caminho de vizinho mais perto. Começa pelo mais longe do
// centro, para o caminho não sair do meio e voltar.
func route(list []Place) []Place {
	if len(list) < 3 {
		return list
	}
	var lat, lng float64
	for _, p := range list {
		lat += p.Lat
		lng += p.Lng
	}
	center := Place{Lat: lat / float64(len(list)), Lng: lng / float64(len(list))}
	rest := slices.Clone(list)
	start := 0
	for i, p := range rest {
		if distance(p, center) > distance(rest[start], center) {
			start = i
		}
	}
	out := []Place{rest[start]}
	rest = slices.Delete(rest, start, start+1)
	for len(rest) > 0 {
		last := out[len(out)-1]
		next := 0
		for i, p := range rest {
			if distance(last, p) < distance(last, rest[next]) {
				next = i
			}
		}
		out = append(out, rest[next])
		rest = slices.Delete(rest, next, next+1)
	}
	return out
}

// distance é a distância aproximada em km. Para comparar passeios de uma cidade, a projeção
// plana basta.
func distance(a, b Place) float64 {
	const km = 111.32
	x := (b.Lng - a.Lng) * km * math.Cos((a.Lat+b.Lat)/2*math.Pi/180)
	y := (b.Lat - a.Lat) * km
	return math.Hypot(x, y)
}
