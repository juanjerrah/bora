// Package domain tem as regras da avaliação que não dependem de banco nem de HTTP.
package domain

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

const (
	maxText   = 500
	maxPhotos = 6
	// DailyLimit é quantas avaliações novas uma pessoa publica em 24 horas (P-26).
	DailyLimit = 20
	// HideAfter é quantas pessoas precisam denunciar para a avaliação sair do ar até a revisão.
	HideAfter = 3
)

// Erros que a camada HTTP traduz.
var (
	ErrNotFound   = errors.New("avaliação ou passeio não encontrado")
	ErrInvalid    = errors.New("avaliação inválida")
	ErrDailyLimit = errors.New("muitas avaliações no mesmo dia")
	ErrNoAccount  = errors.New("a conta não existe mais")
)

// Status de uma avaliação.
const (
	Published = "published"
	Pending   = "pending"
	Rejected  = "rejected"
)

// Reasons são os motivos de denúncia.
var Reasons = []string{"offensive", "spam", "privacy", "other"}

// As tags mudam com a nota (RF-51): de 4 para cima, o que marcou; daí para baixo, o que melhorar.
var (
	goodTags = []string{"great_view", "worth_it", "good_photos", "easy_access", "short_lines", "kid_friendly"}
	badTags  = []string{"long_lines", "crowded", "overpriced", "hard_access", "little_info", "poorly_kept"}
)

// Draft é o que a pessoa escreveu no formulário.
type Draft struct {
	Rating   int
	Tags     []string
	Text     string
	PhotoIDs []string
}

// Review é uma avaliação guardada.
type Review struct {
	ID, PlaceID, UserID string
	Rating              int
	Tags                []string
	Text, Status        string
	CreatedAt           time.Time
	PhotoIDs            []string
	Helpful             int
	// HelpfulByMe diz se quem está lendo marcou "Útil".
	HelpfulByMe bool
}

// Normalize confere o rascunho e o devolve sem espaços sobrando nem repetições.
func (d Draft) Normalize() (Draft, error) {
	if d.Rating < 1 || d.Rating > 5 {
		return d, fmt.Errorf("%w: a nota vai de 1 a 5", ErrInvalid)
	}
	allowed := badTags
	if d.Rating >= 4 {
		allowed = goodTags
	}
	for _, t := range d.Tags {
		if !slices.Contains(allowed, t) {
			return d, fmt.Errorf("%w: a tag %q não combina com a nota", ErrInvalid, t)
		}
	}
	d.Tags, d.PhotoIDs = unique(d.Tags), unique(d.PhotoIDs)
	if len(d.PhotoIDs) > maxPhotos {
		return d, fmt.Errorf("%w: envie até %d fotos", ErrInvalid, maxPhotos)
	}
	d.Text = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' {
			return -1
		}
		return r
	}, d.Text))
	if !utf8.ValidString(d.Text) || utf8.RuneCountInString(d.Text) > maxText {
		return d, fmt.Errorf("%w: o texto vai até %d caracteres", ErrInvalid, maxText)
	}
	return d, nil
}

func unique(in []string) []string {
	out := []string{}
	for _, v := range in {
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	return out
}

var (
	contactRe = regexp.MustCompile(`https?://|www\.|[\w-]+\.(com|net|org|info|app|shop|site)\b|\S+@\S+\.\w{2,}|\d[\d\s().-]{7,}\d`)
	wordRe    = regexp.MustCompile(`\p{L}+`)
	// Palavras que pedem um par de olhos, nos três idiomas do produto, sem acento. Só seguram a
	// avaliação para revisão; ninguém é recusado por máquina.
	badWords = map[string]bool{
		"arrombado": true, "arrombada": true, "buceta": true, "caralho": true, "cuzao": true, "foder": true, "fodase": true,
		"merda": true, "porra": true, "puta": true, "puto": true, "viado": true, "traveco": true, "vagabunda": true,
		"asshole": true, "bitch": true, "cunt": true, "faggot": true, "fuck": true, "fucking": true, "nigger": true,
		"shit": true, "slut": true, "whore": true,
		"cabron": true, "gilipollas": true, "joder": true, "maricon": true, "mierda": true, "pendejo": true, "verga": true,
	}
)

// Suspicious diz se o texto precisa passar por uma pessoa antes de aparecer (P-13): ofensa,
// link, e-mail ou telefone.
func Suspicious(text string) bool {
	plain, _, err := transform.String(transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC), strings.ToLower(text))
	if err != nil {
		return true
	}
	if contactRe.MatchString(plain) {
		return true
	}
	return slices.ContainsFunc(wordRe.FindAllString(plain, -1), func(w string) bool { return badWords[w] })
}
