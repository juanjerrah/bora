package domain

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// show escreve o roteiro como "1:a/morning 1:b/night 0:c".
func show(it Itinerary) string {
	var out []string
	for _, i := range it.Items {
		s := fmt.Sprintf("%d:%s", i.Day, i.PlaceID)
		if i.Period != "" {
			s += "/" + i.Period
		}
		out = append(out, s)
	}
	return strings.Join(out, " ")
}

func sample() Itinerary {
	return Itinerary{Days: 2, Items: []Item{
		{"a", 1, Morning}, {"b", 1, Afternoon}, {"c", 1, Night}, {"d", 2, Morning}, {"e", 0, ""}, {"f", 0, ""},
	}}
}

func at(i int) *int { return &i }

func TestMove(t *testing.T) {
	tests := []struct {
		name, place, best string
		move              Move
		want              string
		days              int
	}{
		{"sem dia → dia, pelo melhor horário", "e", "sunset", Move{Day: 1}, "2:d/morning 0:f 1:a/morning 1:b/afternoon 1:e/sunset 1:c/night", 2},
		{"qualquer hora vai para o período mais livre", "e", "any", Move{Day: 2}, "1:a/morning 1:b/afternoon 1:c/night 0:f 2:d/morning 2:e/afternoon", 2},
		{"período escolhido ganha do melhor horário", "e", "sunset", Move{Day: 2, Period: Night}, "1:a/morning 1:b/afternoon 1:c/night 0:f 2:d/morning 2:e/night", 2},
		{"o dia seguinte ao último nasce na hora", "e", "morning", Move{Day: 3}, "1:a/morning 1:b/afternoon 1:c/night 2:d/morning 0:f 3:e/morning", 3},
		{"volta para sem dia", "a", "morning", Move{Day: 0}, "1:b/afternoon 1:c/night 2:d/morning 0:e 0:f 0:a", 2},
		{"arrastar para baixo adia o período", "a", "morning", Move{Day: 1, Index: at(2)}, "2:d/morning 0:e 0:f 1:b/afternoon 1:c/night 1:a/night", 2},
		{"arrastar para cima adianta o período", "c", "night", Move{Day: 1, Index: at(0)}, "2:d/morning 0:e 0:f 1:c/morning 1:a/morning 1:b/afternoon", 2},
		{"entre vizinhos que o comportam, o período fica", "b", "any", Move{Day: 1, Index: at(1)}, "2:d/morning 0:e 0:f 1:a/morning 1:b/afternoon 1:c/night", 2},
		{"posição além do fim vira a última", "a", "morning", Move{Day: 1, Index: at(99)}, "2:d/morning 0:e 0:f 1:b/afternoon 1:c/night 1:a/night", 2},
		{"reordena os sem dia", "f", "any", Move{Day: 0, Index: at(0)}, "1:a/morning 1:b/afternoon 1:c/night 2:d/morning 0:f 0:e", 2},
		{"trocar só o período no mesmo dia", "a", "morning", Move{Day: 1, Period: Sunset}, "2:d/morning 0:e 0:f 1:b/afternoon 1:a/sunset 1:c/night", 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			it := sample()
			if err := it.Move(tt.place, tt.move, tt.best); err != nil {
				t.Fatal(err)
			}
			if got := show(it); got != tt.want || it.Days != tt.days {
				t.Errorf("\ntenho %s (%d dias)\nquero %s (%d dias)", got, it.Days, tt.want, tt.days)
			}
		})
	}
}

func TestMoveRecusa(t *testing.T) {
	it := sample()
	for _, tt := range []struct {
		place string
		move  Move
		want  error
	}{
		{"x", Move{Day: 1}, ErrNotFound},
		{"a", Move{Day: 4}, ErrInvalid},
		{"a", Move{Day: -1}, ErrInvalid},
		{"a", Move{Day: 1, Period: "lunch"}, ErrInvalid},
	} {
		if err := it.Move(tt.place, tt.move, ""); !errors.Is(err, tt.want) {
			t.Errorf("%+v: %v, quero %v", tt.move, err, tt.want)
		}
	}
	it.Days = MaxDays
	if err := it.Move("a", Move{Day: MaxDays + 1}, ""); !errors.Is(err, ErrInvalid) {
		t.Errorf("passou do limite de dias: %v", err)
	}
	if show(it) != show(sample()) {
		t.Errorf("uma recusa mudou o roteiro: %s", show(it))
	}
}

func TestDias(t *testing.T) {
	it := sample()
	if err := it.RemoveDay(1); err != nil {
		t.Fatal(err)
	}
	if got := show(it); got != "0:a 0:b 0:c 1:d/morning 0:e 0:f" || it.Days != 1 {
		t.Errorf("%s (%d dias)", got, it.Days)
	}
	if err := it.RemoveDay(1); !errors.Is(err, ErrInvalid) {
		t.Errorf("tirou o único dia: %v", err)
	}
	if err := it.RemoveDay(2); !errors.Is(err, ErrNotFound) {
		t.Errorf("tirou um dia que não existe: %v", err)
	}
	for it.Days < MaxDays {
		if err := it.AddDay(); err != nil {
			t.Fatal(err)
		}
	}
	if err := it.AddDay(); !errors.Is(err, ErrInvalid) {
		t.Errorf("passou do limite: %v", err)
	}
}

func TestAddRemove(t *testing.T) {
	it := sample()
	it.Add("a")
	it.Add("g")
	it.Remove("e")
	it.Remove("x")
	if got := show(it); got != "1:a/morning 1:b/afternoon 1:c/night 2:d/morning 0:f 0:g" {
		t.Error(got)
	}
}

func TestRefine(t *testing.T) {
	trip := func(days int, changes ...Change) Trip {
		return Trip{Month: 7, Days: days, FreeTime: "morning", Changes: changes}
	}
	const same = "1:a/morning 1:b/afternoon 1:c/night 2:d/morning 0:e 0:f"
	tests := []struct {
		name string
		trip Trip
		want string
	}{
		{"só os dados da viagem", trip(2), same},
		{"mais dias", trip(5), same},
		{"menos dias: os passeios voltam para sem dia", trip(1), "1:a/morning 1:b/afternoon 1:c/night 0:d 0:e 0:f"},
		{"remover", trip(2, Change{Remove: "b"}), "1:a/morning 1:c/night 2:d/morning 0:e 0:f"},
		{"adicionar entra sem dia", trip(2, Change{Add: "x"}), same + " 0:x"},
		{"a troca herda o dia e o período", trip(2, Change{Remove: "b", Add: "x"}), "1:a/morning 1:x/afternoon 1:c/night 2:d/morning 0:e 0:f"},
		{"trocar por um que já está no roteiro", trip(2, Change{Remove: "b", Add: "e"}), "1:a/morning 1:c/night 2:d/morning 0:e 0:f"},
		{"trocar o que já saiu só adiciona", trip(2, Change{Remove: "z", Add: "x"}), same + " 0:x"},
		{"mudanças em sequência", trip(2, Change{Remove: "a", Add: "x"}, Change{Remove: "x"}), "1:b/afternoon 1:c/night 2:d/morning 0:e 0:f"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			it := sample()
			for range 2 { // o app pode repetir o envio
				if err := it.Refine(tt.trip); err != nil {
					t.Fatal(err)
				}
			}
			if got := show(it); got != tt.want || it.Days != tt.trip.Days || it.Month != 7 || it.FreeTime != "morning" {
				t.Errorf("\ntenho %s (%+v)\nquero %s", got, it, tt.want)
			}
		})
	}
	for _, bad := range []Trip{{0, 2, "morning", nil}, {13, 2, "morning", nil}, {1, 0, "morning", nil}, {1, 15, "morning", nil}, {1, 2, "sunset", nil}} {
		it := sample()
		if err := it.Refine(bad); !errors.Is(err, ErrInvalid) || show(it) != same || it.Month != 0 {
			t.Errorf("%+v: %v", bad, err)
		}
	}
}
