// Package domain tem as regras do baralho do swipe.
package domain

import (
	"cmp"
	"errors"
	"slices"
)

// Decisões do swipe: direita adiciona, esquerda pula (RF-21).
const (
	Add  = "add"
	Skip = "skip"
)

// Erros do baralho.
var (
	ErrInvalid  = errors.New("dados inválidos")
	ErrNotFound = errors.New("não encontrado")
	ErrBusy     = errors.New("o limite de cidades novas por dia foi atingido")
)

// Loading é o preparo dos passeios de um destino que ainda não tem nenhum. Status: idle (pode
// começar), running ou failed. Stage: searching, writing ou photos.
type Loading struct{ Status, Stage string }

// Place é o que o baralho precisa saber de um passeio.
type Place struct {
	ID, DestinationID string
	Categories        []string
	Popularity        int
	// View é o passeio no formato da API pública, repassado como veio.
	View any
}

// Deck é o baralho de uma pessoa num destino.
type Deck struct {
	// Total de passeios publicados e quantos deles já foram decididos.
	Total, Seen int
	// Added conta o roteiro do destino; Skipped, os pulados que "Recomeçar" traz de volta.
	Added, Skipped int
	// Places são os que faltam ver, na ordem.
	Places []Place
	// Loading fica vazio quando não há mais passeios a caminho.
	Loading Loading
}

// NewDeck monta o baralho: pulados não voltam e adicionados somem (P-08). Passeio tirado do
// roteiro conta como pulado.
func NewDeck(live []Place, interests []string, swiped, inItinerary map[string]bool) Deck {
	d := Deck{Total: len(live), Added: len(inItinerary)}
	for _, p := range live {
		switch {
		case inItinerary[p.ID]:
			d.Seen++
		case swiped[p.ID]:
			d.Seen++
			d.Skipped++
		default:
			d.Places = append(d.Places, p)
		}
	}
	rank(d.Places, interests)
	return d
}

// rank ordena por quantos interesses da pessoa o passeio atende e, no empate, por popularidade.
// Sem interesses, como na conta anônima, sobra a popularidade.
func rank(places []Place, interests []string) {
	matches := func(p Place) int {
		n := 0
		for _, c := range p.Categories {
			if slices.Contains(interests, c) {
				n++
			}
		}
		return n
	}
	slices.SortStableFunc(places, func(a, b Place) int {
		return cmp.Or(cmp.Compare(matches(b), matches(a)), cmp.Compare(b.Popularity, a.Popularity))
	})
}
