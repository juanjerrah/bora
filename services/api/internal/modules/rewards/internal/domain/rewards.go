// Package domain tem as regras de pontos, níveis e conquistas.
package domain

// levels são os pontos em que cada nível começa (P-26).
var levels = []int{0, 5, 15, 30, 60, 100}

// Pontos por avaliação no ar (P-11).
const (
	pointsPlain     = 1
	pointsWithPhoto = 2
)

// Metas das conquistas (RF-62).
const (
	readyPlaces   = 3
	countriesGoal = 3
)

// Trip é um roteiro, no que interessa às conquistas.
type Trip struct{ Places, Unscheduled int }

// Activity é o que a pessoa já fez no app.
type Activity struct {
	Reviews, WithPhotos int
	// SunsetReviews conta as avaliações de passeios que são melhores no pôr do sol.
	SunsetReviews int
	// Countries conta os países com passeio avaliado.
	Countries int
	Trips     []Trip
}

// Points soma os pontos.
func (a Activity) Points() int {
	return (a.Reviews-a.WithPhotos)*pointsPlain + a.WithPhotos*pointsWithPhoto
}

// TripPlaces conta os passeios em todos os roteiros.
func (a Activity) TripPlaces() int {
	n := 0
	for _, t := range a.Trips {
		n += t.Places
	}
	return n
}

// Level é um nível: começa em From e o próximo em Next, que é 0 no último.
type Level struct{ Number, From, Next int }

// LevelOf acha o nível de quem tem esses pontos.
func LevelOf(points int) Level {
	l := Level{}
	for i, from := range levels {
		if points < from {
			l.Next = from
			break
		}
		l.Number, l.From = i+1, from
	}
	return l
}

// Badge é uma conquista e quanto falta para ela.
type Badge struct {
	ID               string
	Progress, Target int
}

// Done diz se a meta foi batida.
func (b Badge) Done() bool { return b.Progress >= b.Target }

// Badges calcula as conquistas, na ordem da tela.
func (a Activity) Badges() []Badge {
	ready := 0
	for _, t := range a.Trips {
		if t.Places >= readyPlaces && t.Unscheduled == 0 {
			ready = 1
		}
	}
	list := []Badge{
		{ID: "first_match", Progress: a.TripPlaces(), Target: 1},
		{ID: "ready_itinerary", Progress: ready, Target: 1},
		{ID: "sunset_hunter", Progress: a.SunsetReviews, Target: 1},
		{ID: "backpacker", Progress: a.Countries, Target: countriesGoal},
	}
	for i := range list {
		list[i].Progress = min(list[i].Progress, list[i].Target)
	}
	return list
}
