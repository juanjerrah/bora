// Package domain é o motor do Refinar (P-21): diz se cada passeio faz sentido na viagem, quantos
// dias o roteiro pede e o que cabe no que sobra. São contas puras, sem banco, rede nem relógio.
package domain

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
)

// MaxDays é o maior número de dias de uma viagem (RF-40).
const MaxDays = 14

// MaxSuggestions limita as sugestões para os dias livres (RF-46).
const MaxSuggestions = 3

// Tempo livre por dia (RF-41). São as chaves do encaixe por período do catálogo.
const (
	FullDay   = "full_day"
	Morning   = "morning"
	Afternoon = "afternoon"
	Night     = "night"
)

// FreeTimes são os valores aceitos de tempo livre.
var FreeTimes = []string{FullDay, Morning, Afternoon, Night}

// Resultado de um passeio na viagem (RF-42): Combina, Ajustar ou Não faz sentido.
const (
	Fits   = "fits"
	Adjust = "adjust"
	No     = "no"
)

// Motivos do resultado. O app os traduz quando o catálogo não traz um texto próprio.
const (
	// OutOfSeason: o mês da viagem está fora da temporada.
	OutOfSeason = "out_of_season"
	// NeedsFullDay: ocupa o dia inteiro e a pessoa só tem parte dele.
	NeedsFullDay = "needs_full_day"
	// TakesFullDay: cabe, e fica com um dia só para ele.
	TakesFullDay = "takes_full_day"
	// PoorPeriod: o período livre não é o melhor para ele, ou não serve.
	PoorPeriod = "poor_period"
	// GoodFit: cabe bem no tempo livre.
	GoodFit = "good_fit"
)

// Erros do Refinar.
var (
	ErrInvalid  = errors.New("dados inválidos")
	ErrNotFound = errors.New("não encontrado")
)

// Trip é a viagem como a pessoa a descreveu.
type Trip struct {
	Month, Days int
	FreeTime    string
}

// Validate confere os limites de RF-40 e RF-41.
func (t Trip) Validate() error {
	switch {
	case t.Month < 1 || t.Month > 12:
		return fmt.Errorf("%w: o mês vai de 1 a 12", ErrInvalid)
	case t.Days < 1 || t.Days > MaxDays:
		return fmt.Errorf("%w: a viagem vai de 1 a %d dias", ErrInvalid, MaxDays)
	case !slices.Contains(FreeTimes, t.FreeTime):
		return fmt.Errorf("%w: tempo livre desconhecido", ErrInvalid)
	}
	return nil
}

// Fit é o encaixe de um passeio num período, como está no catálogo.
type Fit struct{ Status, Reason string }

// Place é o que as regras precisam saber de um passeio.
type Place struct {
	ID, Slug     string
	FullDay      bool
	SeasonMonths []int
	// PeriodFit tem uma entrada por tempo livre.
	PeriodFit map[string]Fit
	// Alternatives são slugs do mesmo destino, da melhor troca para a pior.
	Alternatives []string
	Popularity   int
	// BestTime é o melhor horário do catálogo; Lat e Lng, o ponto no mapa. Servem para montar os dias.
	BestTime string
	Lat, Lng float64
	// View é o passeio no formato da API pública, repassado como veio.
	View any
}

// inSeason diz se o passeio funciona no mês. Sem meses informados, funciona o ano todo.
func (p Place) inSeason(month int) bool {
	return len(p.SeasonMonths) == 0 || slices.Contains(p.SeasonMonths, month)
}

// seasonal diz se o passeio só funciona em parte do ano.
func (p Place) seasonal() bool { return len(p.SeasonMonths) > 0 && len(p.SeasonMonths) < 12 }

// Verdict é o resultado de um passeio. Text é o motivo escrito no catálogo, vazio se não há.
type Verdict struct{ Status, Reason, Text string }

// Judge aplica as regras de RF-43, da que mais pesa para a que menos pesa: temporada, dia
// inteiro e, por fim, o encaixe no período.
func Judge(p Place, t Trip) Verdict {
	if !p.inSeason(t.Month) {
		return Verdict{Status: No, Reason: OutOfSeason}
	}
	if p.FullDay && t.FreeTime != FullDay {
		return Verdict{Status: No, Reason: NeedsFullDay}
	}
	fit := p.PeriodFit[t.FreeTime]
	switch {
	case fit.Status == No:
		return Verdict{Status: No, Reason: PoorPeriod, Text: fit.Reason}
	case p.FullDay:
		return Verdict{Status: Fits, Reason: TakesFullDay}
	case fit.Status == Adjust && t.FreeTime != FullDay:
		return Verdict{Status: Adjust, Reason: PoorPeriod, Text: fit.Reason}
	}
	// Com o dia todo livre não há o que ajustar: o "adjust" do catálogo só avisa que o passeio
	// ocupa parte do dia, e o aviso segue como motivo.
	return Verdict{Status: Fits, Reason: GoodFit, Text: fit.Reason}
}

// Capacity compara os dias que o roteiro pede com os da viagem (RF-44).
type Capacity struct {
	DaysNeeded int
	// FreeDays são os dias que sobram; negativo, os que faltam.
	FreeDays int
}

// load conta os passeios que cabem na viagem, em dias inteiros e em partes de um dia.
type load struct{ full, parts int }

func (l *load) add(p Place) {
	if p.FullDay {
		l.full++
	} else {
		l.parts++
	}
}

// days é quantos dias a carga ocupa. Dia inteiro conta um dia. Os demais contam meio, se o dia
// todo está livre, ou um, se só parte dele está.
func (l load) days(freeTime string) int {
	if freeTime == FullDay {
		return l.full + (l.parts+1)/2
	}
	return l.full + l.parts
}

// Item é um passeio do roteiro já julgado.
type Item struct {
	Place
	Verdict
	// SuggestedMonth é o mês para onde mudar a viagem; 0 se o problema não é a temporada.
	SuggestedMonth int
	// Alternative é a troca sugerida para o que não faz sentido; nil se não há.
	Alternative *Place
}

// Analysis é a resposta do Refinar.
type Analysis struct {
	Items       []Item
	Capacity    Capacity
	Suggestions []Place
	// Plan são os dias montados com o que faz sentido (ver Plan).
	Plan []Stop
}

// Analyze julga os passeios do roteiro. live são os publicados no destino, de onde saem trocas e
// sugestões, e seen, os que a pessoa já decidiu no baralho.
func Analyze(chosen, live []Place, seen map[string]bool, t Trip) Analysis {
	var used load
	inItinerary := make(map[string]bool, len(chosen))
	a := Analysis{Items: make([]Item, len(chosen))}
	for i, p := range chosen {
		inItinerary[p.ID] = true
		a.Items[i] = Item{Place: p, Verdict: Judge(p, t)}
		if a.Items[i].Status != No {
			used.add(p)
		}
	}
	var others []Place
	for _, p := range live {
		if !inItinerary[p.ID] {
			others = append(others, p)
		}
	}
	for i := range a.Items {
		item := &a.Items[i]
		if item.Status != No {
			continue
		}
		item.Alternative = alternative(item.Place, others, t)
		if item.Reason == OutOfSeason {
			item.SuggestedMonth = suggestMonth(item.Place, chosen, t.Month)
		}
	}
	needed := used.days(t.FreeTime)
	a.Capacity = Capacity{DaysNeeded: needed, FreeDays: t.Days - needed}
	a.Suggestions = suggest(others, seen, used, t)
	a.Plan = Plan(a.Items, t)
	return a
}

// alternative escolhe a troca entre as alternativas do catálogo: a primeira que combina com a
// viagem ou, se nenhuma combina, a primeira que cabe com ajuste.
func alternative(p Place, others []Place, t Trip) *Place {
	var fallback *Place
	for _, slug := range p.Alternatives {
		i := slices.IndexFunc(others, func(o Place) bool { return o.Slug == slug })
		if i < 0 {
			continue
		}
		switch Judge(others[i], t).Status {
		case Fits:
			return &others[i]
		case Adjust:
			if fallback == nil {
				fallback = &others[i]
			}
		}
	}
	return fallback
}

// suggestMonth escolhe, na temporada de p, o mês que serve a mais passeios do roteiro. No empate,
// o mais longe das pontas da temporada e, depois, o que chega primeiro.
func suggestMonth(p Place, chosen []Place, from int) int {
	ahead := func(m int) int { return (m - from + 12) % 12 }
	served := func(m int) int {
		n := 0
		for _, c := range chosen {
			if c.inSeason(m) {
				n++
			}
		}
		return n
	}
	// margin é quantos meses de temporada há, no mínimo, de cada lado.
	margin := func(m int) int {
		n := 0
		for n < 6 && p.inSeason((m+n)%12+1) && p.inSeason((m-n+10)%12+1) {
			n++
		}
		return n
	}
	return slices.MinFunc(p.SeasonMonths, func(a, b int) int {
		return cmp.Or(cmp.Compare(served(b), served(a)), cmp.Compare(margin(b), margin(a)), cmp.Compare(ahead(a), ahead(b)))
	})
}

// suggest lista o que combina com a viagem e ainda cabe nela. Vêm antes os que a pessoa não
// recusou no baralho; depois, os que só existem nessa época; por fim, os mais populares.
func suggest(others []Place, seen map[string]bool, used load, t Trip) []Place {
	var out []Place
	for _, p := range others {
		with := used
		with.add(p)
		if with.days(t.FreeTime) <= t.Days && Judge(p, t).Status == Fits {
			out = append(out, p)
		}
	}
	first := func(a, b bool) int {
		switch {
		case a == b:
			return 0
		case a:
			return -1
		}
		return 1
	}
	slices.SortStableFunc(out, func(a, b Place) int {
		return cmp.Or(first(!seen[a.ID], !seen[b.ID]), first(a.seasonal(), b.seasonal()), cmp.Compare(b.Popularity, a.Popularity))
	})
	return out[:min(len(out), MaxSuggestions)]
}
