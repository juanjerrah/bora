// Package domain tem as regras do roteiro: dias, períodos e a ordem dos passeios.
package domain

import (
	"errors"
	"fmt"
	"slices"
)

// MaxDays é o maior número de dias de uma viagem (RF-40).
const MaxDays = 14

// Períodos do dia, na ordem em que acontecem (RF-31).
const (
	Morning   = "morning"
	Afternoon = "afternoon"
	Sunset    = "sunset"
	Night     = "night"
)

// Periods são os períodos em ordem.
var Periods = []string{Morning, Afternoon, Sunset, Night}

// FreeTimes são os valores de tempo livre por dia (RF-41).
var FreeTimes = []string{"full_day", "morning", "afternoon", "night"}

// Erros do roteiro.
var (
	ErrInvalid  = errors.New("dados inválidos")
	ErrNotFound = errors.New("não encontrado")
)

// Item é um passeio no roteiro. Day 0 é "Ainda sem dia", e então Period é vazio.
type Item struct {
	PlaceID string
	Day     int
	Period  string
}

// Itinerary é o roteiro de uma pessoa num destino. Items fica sempre na ordem de exibição:
// dentro de um dia, os períodos nunca andam para trás.
type Itinerary struct {
	ID, DestinationID string
	Days              int
	// Month e FreeTime vêm do Refinar; 0 e vazio se a pessoa ainda não refinou.
	Month    int
	FreeTime string
	Items    []Item
}

// Change é uma mudança do Refinar: só Remove tira, só Add adiciona, e os dois trocam um passeio
// por outro.
type Change struct{ Remove, Add string }

// Trip é a viagem como a pessoa a descreveu no Refinar, com as mudanças que ela aceitou. Plan,
// se veio, são os dias montados no mapa; nil deixa os dias como estão.
type Trip struct {
	Month, Days int
	FreeTime    string
	Changes     []Change
	Plan        []Item
}

// Move diz para onde vai um passeio. Period e Index são opcionais.
type Move struct {
	Day    int
	Period string
	// Index é a posição dentro do dia, contando de 0. O período se ajusta aos vizinhos.
	Index *int
}

func (it *Itinerary) find(placeID string) int {
	return slices.IndexFunc(it.Items, func(i Item) bool { return i.PlaceID == placeID })
}

// Has diz se o passeio está no roteiro.
func (it *Itinerary) Has(placeID string) bool { return it.find(placeID) >= 0 }

// Add põe o passeio em "Ainda sem dia". Repetir não muda nada.
func (it *Itinerary) Add(placeID string) {
	if !it.Has(placeID) {
		it.Items = append(it.Items, Item{PlaceID: placeID})
	}
}

// Remove tira o passeio do roteiro. Se ele não está, não faz nada.
func (it *Itinerary) Remove(placeID string) {
	it.Items = slices.DeleteFunc(it.Items, func(i Item) bool { return i.PlaceID == placeID })
}

// swap põe um passeio no lugar de outro, no mesmo dia e período.
func (it *Itinerary) swap(from, to string) {
	if at := it.find(from); at >= 0 && !it.Has(to) {
		it.Items[at].PlaceID = to
		return
	}
	it.Remove(from)
	it.Add(to)
}

// Refine grava a viagem (RF-47). Se ela ficou mais curta, os passeios dos dias que saíram voltam
// para "Ainda sem dia". Repetir não muda nada.
func (it *Itinerary) Refine(t Trip) error {
	switch {
	case t.Month < 1 || t.Month > 12:
		return fmt.Errorf("%w: o mês vai de 1 a 12", ErrInvalid)
	case t.Days < 1 || t.Days > MaxDays:
		return fmt.Errorf("%w: a viagem vai de 1 a %d dias", ErrInvalid, MaxDays)
	case !slices.Contains(FreeTimes, t.FreeTime):
		return fmt.Errorf("%w: tempo livre desconhecido", ErrInvalid)
	}
	for _, c := range t.Changes {
		switch {
		case c.Remove != "" && c.Add != "":
			it.swap(c.Remove, c.Add)
		case c.Remove != "":
			it.Remove(c.Remove)
		case c.Add != "":
			it.Add(c.Add)
		}
	}
	for i := range it.Items {
		if item := &it.Items[i]; item.Day > t.Days {
			item.Day, item.Period = 0, ""
		}
	}
	it.Month, it.Days, it.FreeTime = t.Month, t.Days, t.FreeTime
	if t.Plan != nil {
		return it.Arrange(t.Plan)
	}
	return nil
}

// Arrange põe os passeios nos dias do plano, na ordem dele. Quem fica fora do plano vai para
// "Ainda sem dia". Dentro de um dia, um período que andaria para trás fica com o do anterior.
// Não muda nada se o plano for inválido.
func (it *Itinerary) Arrange(plan []Item) error {
	seen := make(map[string]bool, len(plan))
	for _, p := range plan {
		switch {
		case !it.Has(p.PlaceID):
			return fmt.Errorf("%w: passeio fora do roteiro", ErrInvalid)
		case seen[p.PlaceID]:
			return fmt.Errorf("%w: passeio repetido no plano", ErrInvalid)
		case p.Day < 1 || p.Day > it.Days:
			return fmt.Errorf("%w: dia fora do roteiro", ErrInvalid)
		case !slices.Contains(Periods, p.Period):
			return fmt.Errorf("%w: período desconhecido", ErrInvalid)
		}
		seen[p.PlaceID] = true
	}
	items := make([]Item, 0, len(it.Items))
	for day := 1; day <= it.Days; day++ {
		last := ""
		for _, p := range plan {
			if p.Day != day {
				continue
			}
			if rank(p.Period) < rank(last) {
				p.Period = last
			}
			last = p.Period
			items = append(items, p)
		}
	}
	for _, item := range it.Items {
		if !seen[item.PlaceID] {
			items = append(items, Item{PlaceID: item.PlaceID})
		}
	}
	it.Items = items
	return nil
}

// Move põe o passeio num dia. O dia seguinte ao último é criado na hora. Sem período, vale o
// que ele já tinha naquele dia ou o do melhor horário.
func (it *Itinerary) Move(placeID string, m Move, bestTime string) error {
	at := it.find(placeID)
	if at < 0 {
		return ErrNotFound
	}
	if m.Day < 0 || m.Day > min(it.Days+1, MaxDays) {
		return fmt.Errorf("%w: dia fora do roteiro", ErrInvalid)
	}
	if m.Period != "" && !slices.Contains(Periods, m.Period) {
		return fmt.Errorf("%w: período desconhecido", ErrInvalid)
	}
	item := it.Items[at]
	rest := slices.Delete(slices.Clone(it.Items), at, at+1)
	var day, others []Item
	for _, i := range rest {
		if i.Day == m.Day {
			day = append(day, i)
		} else {
			others = append(others, i)
		}
	}
	if m.Day == 0 {
		item.Period = ""
	} else {
		switch {
		case m.Period != "":
			item.Period = m.Period
		case item.Day != m.Day:
			item.Period = suggest(day, bestTime)
		}
	}
	item.Day = m.Day
	it.Days = max(it.Days, m.Day)

	index := len(day)
	if m.Index != nil {
		index = min(max(*m.Index, 0), len(day))
		if m.Day > 0 {
			item.Period = between(day, index, item.Period)
		}
	} else if m.Day > 0 {
		// Depois do último passeio do mesmo período.
		for index > 0 && rank(day[index-1].Period) > rank(item.Period) {
			index--
		}
	}
	it.Items = slices.Concat(others, slices.Insert(day, index, item))
	return nil
}

// AddDay acrescenta um dia vazio no fim.
func (it *Itinerary) AddDay() error {
	if it.Days >= MaxDays {
		return fmt.Errorf("%w: o roteiro vai até %d dias", ErrInvalid, MaxDays)
	}
	it.Days++
	return nil
}

// RemoveDay tira um dia: os passeios dele voltam para "Ainda sem dia" e os dias seguintes
// recuam um. O roteiro tem sempre ao menos um dia.
func (it *Itinerary) RemoveDay(day int) error {
	if day < 1 || day > it.Days {
		return ErrNotFound
	}
	if it.Days == 1 {
		return fmt.Errorf("%w: o roteiro precisa de ao menos um dia", ErrInvalid)
	}
	for i := range it.Items {
		switch item := &it.Items[i]; {
		case item.Day == day:
			item.Day, item.Period = 0, ""
		case item.Day > day:
			item.Day--
		}
	}
	it.Days--
	return nil
}

func rank(period string) int { return slices.Index(Periods, period) }

// between ajusta o período ao lugar em que o passeio foi solto.
func between(day []Item, index int, period string) string {
	if index > 0 && rank(period) < rank(day[index-1].Period) {
		return day[index-1].Period
	}
	if index < len(day) && rank(period) > rank(day[index].Period) {
		return day[index].Period
	}
	return period
}

// suggest traduz o melhor horário do catálogo em período. "Qualquer hora" vai para a manhã ou
// a tarde, a que tiver menos passeios no dia.
func suggest(day []Item, bestTime string) string {
	switch bestTime {
	case "early_morning", "morning":
		return Morning
	case "midday", "afternoon":
		return Afternoon
	case "sunset":
		return Sunset
	case "night":
		return Night
	}
	count := map[string]int{}
	for _, i := range day {
		count[i.Period]++
	}
	if count[Afternoon] < count[Morning] {
		return Afternoon
	}
	return Morning
}
