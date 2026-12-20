package domain

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	d, err := Draft{Rating: 5, Tags: []string{"worth_it", "worth_it"}, Text: "  Foi\x00 ótimo\nmesmo ", PhotoIDs: []string{"a", "a", "b"}}.Normalize()
	if err != nil || d.Text != "Foi ótimo\nmesmo" || !slices.Equal(d.Tags, []string{"worth_it"}) || len(d.PhotoIDs) != 2 {
		t.Errorf("%+v %v", d, err)
	}
	if _, err := (Draft{Rating: 3, Tags: []string{"crowded"}, Text: strings.Repeat("ã", 500)}).Normalize(); err != nil {
		t.Error(err)
	}
	for name, bad := range map[string]Draft{
		"sem nota":          {},
		"nota 6":            {Rating: 6},
		"tag de nota alta":  {Rating: 3, Tags: []string{"worth_it"}},
		"tag de nota baixa": {Rating: 4, Tags: []string{"crowded"}},
		"texto longo":       {Rating: 4, Text: strings.Repeat("a", 501)},
		"fotos demais":      {Rating: 4, PhotoIDs: []string{"1", "2", "3", "4", "5", "6", "7"}},
	} {
		if _, err := bad.Normalize(); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestSuspicious(t *testing.T) {
	for _, text := range []string{
		"", "Subimos no primeiro trem, às 8h. Custou R$ 120,50 por pessoa em 2026.",
		"Aberto das 9:00 às 18:00, de 10/01 a 20/02.", "Computadores e putativo não contam", "Fomos em 3 adultos e 2 crianças.",
	} {
		if Suspicious(text) {
			t.Errorf("não devia segurar: %q", text)
		}
	}
	for _, text := range []string{
		"Que PORRA é essa", "eres un CABRÓN", "what the fuck", "compre em https://golpe.io", "veja ingressos-baratos.com",
		"me chama: fulano@exemplo.com", "zap (21) 99999-8888",
	} {
		if !Suspicious(text) {
			t.Errorf("devia segurar: %q", text)
		}
	}
}
