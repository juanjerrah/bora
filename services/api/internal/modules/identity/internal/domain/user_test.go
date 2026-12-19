package domain

import (
	"slices"
	"strings"
	"testing"
)

func TestNormalizeEmail(t *testing.T) {
	cases := map[string]string{
		"  Ana@Email.COM ":                      "ana@email.com",
		"a.b+viagem@sub.exemplo.br":             "a.b+viagem@sub.exemplo.br",
		"":                                      "",
		"ana":                                   "",
		"ana@email":                             "",
		"ana@email.c":                           "",
		"ana@.com":                              "",
		"Ana <ana@email.com>":                   "",
		"ana@email.com\r\nBcc: x@y.z":           "",
		strings.Repeat("a", 250) + "@email.com": "",
	}
	for in, want := range cases {
		got, err := NormalizeEmail(in)
		if got != want || (err == nil) != (want != "") {
			t.Errorf("NormalizeEmail(%q) = %q, %v; quero %q", in, got, err, want)
		}
	}
}

func TestNormalizeInterests(t *testing.T) {
	got, err := NormalizeInterests([]string{"food", "beaches", "food", "history"})
	if err != nil || !slices.Equal(got, []string{"food", "beaches", "history"}) {
		t.Errorf("got %v, %v", got, err)
	}
	for _, bad := range [][]string{nil, {"food", "beaches"}, {"food", "food", "food"}, {"food", "beaches", "xadrez"}} {
		if _, err := NormalizeInterests(bad); err == nil {
			t.Errorf("%v deveria falhar", bad)
		}
	}
}

func TestNormalizeName(t *testing.T) {
	if got, err := NormalizeName("  José  "); err != nil || got != "José" {
		t.Errorf("got %q, %v", got, err)
	}
	if _, err := NormalizeName(strings.Repeat("é", 80)); err != nil {
		t.Errorf("80 letras acentuadas deveriam caber: %v", err)
	}
	for _, bad := range []string{"", "   ", strings.Repeat("a", 81), "a\nb"} {
		if _, err := NormalizeName(bad); err == nil {
			t.Errorf("%q deveria falhar", bad)
		}
	}
}

func TestNeedsOnboarding(t *testing.T) {
	three := Interests[:3]
	cases := []struct {
		u    User
		want bool
	}{
		{User{Anonymous: true}, false},
		{User{}, true},
		{User{Name: "Ana"}, true},
		{User{Interests: three}, true},
		{User{Name: "Ana", Interests: three}, false},
	}
	for _, c := range cases {
		if got := c.u.NeedsOnboarding(); got != c.want {
			t.Errorf("%+v: %v, quero %v", c.u, got, c.want)
		}
	}
}
