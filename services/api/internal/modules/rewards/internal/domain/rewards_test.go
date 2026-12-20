package domain

import "testing"

func TestLevelOf(t *testing.T) {
	for points, want := range map[int]Level{
		0: {1, 0, 5}, 4: {1, 0, 5}, 5: {2, 5, 15}, 23: {3, 15, 30}, 30: {4, 30, 60}, 99: {5, 60, 100}, 100: {6, 100, 0}, 500: {6, 100, 0},
	} {
		if got := LevelOf(points); got != want {
			t.Errorf("%d pontos: %+v, quero %+v", points, got, want)
		}
	}
}

func TestPoints(t *testing.T) {
	if got := (Activity{Reviews: 5, WithPhotos: 2}).Points(); got != 7 {
		t.Errorf("%d pontos", got)
	}
}

func TestBadges(t *testing.T) {
	done := func(a Activity) (out string) {
		for _, b := range a.Badges() {
			if b.Done() {
				out += b.ID + " "
			}
		}
		return out
	}
	for _, c := range []struct {
		a    Activity
		want string
	}{
		{Activity{}, ""},
		{Activity{Trips: []Trip{{Places: 1}}}, "first_match "},
		{Activity{Trips: []Trip{{Places: 3, Unscheduled: 1}, {Places: 2}}}, "first_match "},
		{Activity{Trips: []Trip{{Places: 3}}}, "first_match ready_itinerary "},
		{Activity{SunsetReviews: 2, Countries: 2}, "sunset_hunter "},
		{Activity{Countries: 4}, "backpacker "},
	} {
		if got := done(c.a); got != c.want {
			t.Errorf("%+v: %q, quero %q", c.a, got, c.want)
		}
	}
	if b := (Activity{Countries: 9}).Badges()[3]; b.Progress != b.Target {
		t.Errorf("passou da meta: %+v", b)
	}
}
