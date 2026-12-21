package domain

import "testing"

func TestSameName(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"Praia de Ipanema", "Ipanema", true},
		{"Igreja Matriz de Santo Antônio", "Igreja de Santo Antonio", true},
		{"Gruta do Lago Azul", "Gruta do Lago Azul - Bonito MS", true},
		{"Parque da Cidade", "Parque Municipal", false},
		{"Praia do Forte", "Forte São João", false},
		{"Cristo Redentor", "Hotel Central", false},
		{"", "Hotel", false},
	} {
		if SameName(c.a, c.b) != c.want {
			t.Errorf("%q e %q: quero %v", c.a, c.b, c.want)
		}
	}
}
