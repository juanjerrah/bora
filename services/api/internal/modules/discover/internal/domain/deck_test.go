package domain

import (
	"strings"
	"testing"
)

func set(ids string) map[string]bool {
	out := map[string]bool{}
	for _, id := range strings.Fields(ids) {
		out[id] = true
	}
	return out
}

func TestNewDeck(t *testing.T) {
	live := []Place{
		{ID: "cristo", Popularity: 98, Categories: []string{"viewpoints", "history"}},
		{ID: "ipanema", Popularity: 92, Categories: []string{"beaches"}},
		{ID: "museu", Popularity: 70, Categories: []string{"museums", "history"}},
		{ID: "lapa", Popularity: 70, Categories: []string{"nightlife"}},
		{ID: "trilha", Popularity: 40, Categories: []string{"nature", "viewpoints", "adventure"}},
	}
	tests := []struct {
		name, interests, swiped, itinerary, want string
		seen, skipped                            int
	}{
		{"sem interesses, vale a popularidade", "", "", "", "cristo ipanema museu lapa trilha", 0, 0},
		{"mais interesses em comum vêm antes", "nature adventure history", "", "", "trilha cristo museu ipanema lapa", 0, 0},
		{"empate de interesses vai para o mais popular", "viewpoints", "", "", "cristo trilha ipanema museu lapa", 0, 0},
		{"pulados e adicionados não voltam", "", "cristo museu", "cristo", "ipanema lapa trilha", 2, 1},
		{"no roteiro sem swipe também some", "", "", "ipanema", "cristo museu lapa trilha", 1, 0},
		{"passeio que saiu do ar não conta", "", "antigo", "", "cristo ipanema museu lapa trilha", 0, 0},
		{"tudo visto", "", "cristo ipanema museu lapa trilha", "", "", 5, 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := NewDeck(live, strings.Fields(tt.interests), set(tt.swiped), set(tt.itinerary))
			var ids []string
			for _, p := range d.Places {
				ids = append(ids, p.ID)
			}
			if got := strings.Join(ids, " "); got != tt.want {
				t.Errorf("ordem %q, quero %q", got, tt.want)
			}
			if d.Total != 5 || d.Seen != tt.seen || d.Skipped != tt.skipped || d.Added != len(set(tt.itinerary)) {
				t.Errorf("contagem: %+v", d)
			}
		})
	}
}
