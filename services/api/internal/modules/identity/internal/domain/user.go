// Package domain tem as regras de conta que não dependem de banco nem de HTTP.
package domain

import (
	"errors"
	"net/mail"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// MinInterests é o mínimo de interesses do cadastro (RF-05).
const MinInterests = 3

const (
	maxName  = 80
	maxEmail = 254
)

// Interests são os 10 interesses do cadastro (RF-05). O app traduz; a ordem é a da tela.
var Interests = []string{
	"beaches", "nature", "museums", "food", "viewpoints",
	"history", "street_art", "nightlife", "adventure", "shopping",
}

// Locales são os idiomas do produto (P-14); o primeiro é o padrão.
var Locales = []string{"en-US", "pt-BR", "es-ES"}

// Provider é uma forma de entrar na conta.
type Provider string

// Provedores de login.
const (
	ProviderEmail  Provider = "email"
	ProviderGoogle Provider = "google"
	ProviderApple  Provider = "apple"
)

// Erros de validação.
var (
	ErrEmail     = errors.New("e-mail inválido")
	ErrName      = errors.New("o nome deve ter de 1 a 80 caracteres")
	ErrInterests = errors.New("escolha pelo menos 3 interesses da lista")
)

// User é uma conta, anônima ou não.
type User struct {
	ID        string
	Anonymous bool
	Name      string
	Email     string // vazio em conta anônima
	Interests []string
	CreatedAt time.Time
}

// NeedsOnboarding diz se falta o passo "nome e interesses" do cadastro.
func (u User) NeedsOnboarding() bool {
	return !u.Anonymous && (u.Name == "" || len(u.Interests) < MinInterests)
}

// ExternalIdentity é uma identidade já provada (código de e-mail ou ID token).
type ExternalIdentity struct {
	Provider Provider
	Subject  string
	Email    string // vazio se o provedor não deu um e-mail verificado
	Name     string // sugestão, usada só ao criar a conta
}

// NormalizeEmail confere o formato e devolve o e-mail em minúsculas.
func NormalizeEmail(s string) (string, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	a, err := mail.ParseAddress(s)
	if err != nil || a.Address != s || len(s) > maxEmail {
		return "", ErrEmail
	}
	_, host, _ := strings.Cut(s, "@")
	if i := strings.LastIndexByte(host, '.'); i < 1 || len(host)-i-1 < 2 {
		return "", ErrEmail
	}
	return s, nil
}

// NormalizeName tira espaços das pontas e confere o tamanho.
func NormalizeName(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" || utf8.RuneCountInString(s) > maxName || strings.ContainsFunc(s, unicode.IsControl) {
		return "", ErrName
	}
	return s, nil
}

// NormalizeInterests confere a lista, sem repetidos e na ordem escolhida.
func NormalizeInterests(in []string) ([]string, error) {
	out := make([]string, 0, len(Interests))
	for _, v := range in {
		if !slices.Contains(Interests, v) {
			return nil, ErrInterests
		}
		if !slices.Contains(out, v) {
			out = append(out, v)
		}
	}
	if len(out) < MinInterests {
		return nil, ErrInterests
	}
	return out, nil
}

// NormalizeLocale cai para inglês quando o idioma não é do produto (P-14).
func NormalizeLocale(s string) string {
	if slices.Contains(Locales, s) {
		return s
	}
	return Locales[0]
}
