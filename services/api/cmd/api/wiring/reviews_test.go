package wiring

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"slices"
	"strings"
	"testing"

	"bora/services/api/internal/platform/events"
	"bora/services/api/internal/platform/module"
)

// Avaliações, pontos, moderação e exclusão de conta, com os eventos entregues na mão.

type photoBody struct {
	ID    string
	URL   string
	Thumb string `json:"thumb_url"`
}

type reviewBody struct {
	ID, Author, Text, Status string
	Mine, Helpful            bool
	Rating                   int
	HelpfulCount             int `json:"helpful_count"`
	Tags                     []string
	Photos                   []photoBody
	Reports                  map[string]int
	Place                    struct{ Name string }
}

type pageBody struct {
	Summary struct {
		Average *float64
		Count   int
		Stars   []int
	}
	Total   int
	Reviews []reviewBody
}

// account cria uma conta com nome e e-mail.
func (e *env) account(name string) string {
	return e.scan(`INSERT INTO identity.users (anonymous, name, email)
		VALUES (false, $1, lower(split_part($1, ' ', 1)) || '@example.com') RETURNING id::text`, name)
}

// deliver entrega os eventos gravados no outbox a quem os ouve, duas vezes cada: a entrega é "pelo menos uma".
func (e *env) deliver() {
	e.t.Helper()
	ctx := context.Background()
	for _, schema := range []string{"identity", "reviews"} {
		for {
			var id, name string
			var payload json.RawMessage
			err := e.db.QueryRow(ctx, `UPDATE `+schema+`.outbox SET published_at = now()
				WHERE id = (SELECT id FROM `+schema+`.outbox WHERE published_at IS NULL ORDER BY id LIMIT 1)
				RETURNING id::text, name, payload`).Scan(&id, &name, &payload)
			if err != nil {
				break
			}
			for _, m := range e.mods {
				sub, ok := m.(module.Subscriber)
				if !ok {
					continue
				}
				for _, s := range sub.Subscriptions() {
					for range 2 {
						if !slices.Contains(s.Events, name) {
							break
						}
						if err := s.Handle(ctx, events.Envelope{Payload: payload}); err != nil {
							e.t.Fatalf("%s em %s: %v", name, s.Queue, err)
						}
					}
				}
			}
		}
	}
}

func (e *env) reviews(place, token, filter string) pageBody {
	e.t.Helper()
	var p pageBody
	e.do("GET", "/reviews/places/"+place+"?filter="+filter, token, nil, 200, &p)
	return p
}

// page resume a tela: "média/total [estrelas] filtradas: autor★nota".
func (e *env) page(place, token, filter string) string {
	e.t.Helper()
	p := e.reviews(place, token, filter)
	avg := "-"
	if p.Summary.Average != nil {
		avg = fmt.Sprintf("%.1f", *p.Summary.Average)
	}
	out := fmt.Sprintf("%s/%d %v %d:", avg, p.Summary.Count, p.Summary.Stars, p.Total)
	for _, r := range p.Reviews {
		out += fmt.Sprintf(" %s%d", r.Author, r.Rating)
	}
	return out
}

// rewards resume o perfil: "pontos nível avaliações/no roteiro/países: conquistas".
func (e *env) rewards(token string) string {
	e.t.Helper()
	var v struct {
		Points int
		Level  struct{ Number int }
		Stats  struct {
			Reviews, Countries int
			Places             int `json:"itinerary_places"`
		}
		Badges []struct {
			ID       string
			EarnedAt *string `json:"earned_at"`
		}
	}
	e.do("GET", "/rewards/me", token, nil, 200, &v)
	out := fmt.Sprintf("%d n%d %d/%d/%d:", v.Points, v.Level.Number, v.Stats.Reviews, v.Stats.Places, v.Stats.Countries)
	for _, b := range v.Badges {
		if b.EarnedAt != nil {
			out += " " + b.ID
		}
	}
	return out
}

func jpegOf(t *testing.T, w, h int) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, w, h)), nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestAvaliacoes(t *testing.T) {
	e := setup(t)
	city := e.scan(`UPDATE catalog.cities SET status = 'approved' WHERE slug = 'rio-de-janeiro' RETURNING id::text`)
	cristo := e.place(city, "cristo", 98, "early_morning", "viewpoints")
	ipanema := e.place(city, "ipanema", 92, "sunset", "beaches")
	ana, bia, caio, davi := e.account("Ana Maria Souza"), e.account("Bia Lima"), e.account("Caio"), e.account("Davi")
	rate := func(place, token string, rating int, text string, photos ...string) reviewBody {
		e.t.Helper()
		var r reviewBody
		e.do("PUT", "/reviews/places/"+place+"/mine", token, map[string]any{
			"rating": rating, "tags": []string{}, "text": text, "photo_ids": append([]string{}, photos...),
		}, 200, &r)
		return r
	}
	upload := func(token string) photoBody {
		e.t.Helper()
		var p photoBody
		e.do("POST", "/media/photos", token, jpegOf(t, 900, 600), 201, &p)
		return p
	}

	t.Run("avaliar com foto, editar e apagar", func(t *testing.T) {
		e.t = t
		e.want(e.page(cristo, ana, "all"), "-/0 [0 0 0 0 0] 0:")
		e.want(e.rewards(ana), "0 n1 0/0/0:")
		photo := upload(ana)
		r := rate(cristo, ana, 5, "  Vá cedo  ", photo.ID)
		if r.Author != "Ana" || !r.Mine || r.Text != "Vá cedo" || r.Status != "published" || len(r.Photos) != 1 {
			t.Errorf("avaliação: %+v", r)
		}
		e.do("GET", strings.TrimPrefix(r.Photos[0].URL, "/v1"), "", nil, 200, nil)
		e.do("GET", strings.TrimPrefix(r.Photos[0].Thumb, "/v1"), "", nil, 200, nil)
		e.want(e.rewards(ana), "2 n1 1/0/1:")

		second := upload(ana)
		rate(cristo, ana, 4, "", second.ID)
		e.do("GET", "/media/photos/"+photo.ID, "", nil, 404, nil) // a foto trocada foi apagada
		e.want(e.page(cristo, bia, "all"), "4.0/1 [0 0 0 1 0] 1: Ana4")
		rate(cristo, ana, 4, "")
		e.want(e.rewards(ana), "1 n1 1/0/1:")

		e.do("DELETE", "/reviews/places/"+cristo+"/mine", ana, nil, 204, nil)
		e.do("DELETE", "/reviews/places/"+cristo+"/mine", ana, nil, 204, nil)
		e.do("GET", "/media/photos/"+second.ID, "", nil, 404, nil)
		e.want(e.rewards(ana), "0 n1 0/0/0:")
	})

	t.Run("o que não pode", func(t *testing.T) {
		e.t = t
		ok := map[string]any{"rating": 5, "tags": []string{}, "text": "", "photo_ids": []string{}}
		e.do("PUT", "/reviews/places/"+cristo+"/mine", "", ok, 401, nil)
		e.do("PUT", "/reviews/places/"+cristo+"/mine", "anon:"+e.user(), ok, 403, nil)
		e.do("PUT", "/reviews/places/"+ana+"/mine", ana, ok, 404, nil)
		e.do("PUT", "/reviews/places/"+cristo+"/mine", ana, map[string]any{"rating": 6}, 400, nil)
		e.do("GET", "/reviews/places/"+cristo+"?filter=nada", ana, nil, 400, nil)
		e.do("GET", "/reviews/admin/queue", ana, nil, 403, nil)
		e.do("POST", "/media/photos", ana, []byte("não é foto"), 422, nil)
		photo := upload(bia)
		e.do("PUT", "/reviews/places/"+cristo+"/mine", ana, map[string]any{"rating": 5, "photo_ids": []string{photo.ID}}, 400, nil)
	})

	t.Run("filtros, útil e nota no catálogo", func(t *testing.T) {
		e.t = t
		a := rate(cristo, ana, 5, "", upload(ana).ID)
		rate(cristo, bia, 4, "")
		rate(cristo, caio, 2, "")
		e.want(e.page(cristo, davi, "all"), "3.7/3 [0 1 0 1 1] 3: Caio2 Bia4 Ana5")
		e.want(e.page(cristo, "anon:"+e.user(), "photos"), "3.7/3 [0 1 0 1 1] 1: Ana5")
		e.want(e.page(cristo, davi, "five"), "3.7/3 [0 1 0 1 1] 1: Ana5")
		e.want(e.page(cristo, davi, "critical"), "3.7/3 [0 1 0 1 1] 1: Caio2")

		e.do("PUT", "/reviews/"+a.ID+"/helpful", bia, nil, 204, nil)
		e.do("PUT", "/reviews/"+a.ID+"/helpful", bia, nil, 204, nil)
		e.do("PUT", "/reviews/"+a.ID+"/helpful", ana, nil, 400, nil) // na própria, não
		if r := e.reviews(cristo, bia, "five").Reviews[0]; r.HelpfulCount != 1 || !r.Helpful || r.Mine {
			t.Errorf("voto: %+v", r)
		}
		e.do("DELETE", "/reviews/"+a.ID+"/helpful", bia, nil, 204, nil)
		if r := e.reviews(cristo, bia, "five").Reviews[0]; r.HelpfulCount != 0 || r.Helpful {
			t.Errorf("voto desfeito: %+v", r)
		}

		e.deliver()
		const rating = `SELECT rating_avg::float8 || '/' || rating_count FROM catalog.place_rows WHERE id = $1`
		e.want(e.scan(rating, cristo), "3.7/3")
		// Um aviso velho que chega depois não desfaz o novo.
		for _, m := range e.mods {
			if sub, ok := m.(module.Subscriber); ok && m.Name() == "catalog" {
				for _, s := range sub.Subscriptions() {
					if s.Queue == "catalog.ratings" {
						old := fmt.Sprintf(`{"place_id":%q,"average":1,"count":1,"computed_at":"2020-01-01T00:00:00Z"}`, cristo)
						if err := s.Handle(context.Background(), events.Envelope{Payload: []byte(old)}); err != nil {
							t.Fatal(err)
						}
					}
				}
			}
		}
		e.want(e.scan(rating, cristo), "3.7/3")
	})

	t.Run("moderação", func(t *testing.T) {
		e.t = t
		queue := func() string {
			e.t.Helper()
			var q pageBody
			e.do("GET", "/reviews/admin/queue?lang=pt-BR", "admin:"+ana, nil, 200, &q)
			out := fmt.Sprint(q.Total)
			for _, r := range q.Reviews {
				out += fmt.Sprintf(" %s:%s:%s:%v", r.Author, r.Place.Name, r.Status, r.Reports)
			}
			return out
		}
		e.want(queue(), "0")
		held := rate(ipanema, davi, 5, "promoção em www.exemplo.com")
		if held.Status != "pending" {
			t.Errorf("texto com link: %s", held.Status)
		}
		e.want(e.page(ipanema, ana, "all"), "-/0 [0 0 0 0 0] 0:")
		e.want(e.rewards(davi), "0 n1 0/0/0:")
		e.want(queue(), "1 Davi:ipanema:pending:map[]")
		if r := rate(ipanema, davi, 5, "agora sem link"); r.Status != "pending" {
			t.Errorf("editar não pode furar a fila: %s", r.Status)
		}
		e.do("PUT", "/reviews/admin/"+held.ID+"/status", "admin:"+ana, map[string]string{"status": "published"}, 204, nil)
		e.want(e.rewards(davi), "1 n1 1/0/1: sunset_hunter")
		e.want(queue(), "0")

		for _, who := range []string{ana, ana, bia} {
			e.do("PUT", "/reviews/"+held.ID+"/report", who, map[string]string{"reason": "spam"}, 204, nil)
		}
		e.want(e.page(ipanema, ana, "all"), "5.0/1 [0 0 0 0 1] 1: Davi5")
		e.want(queue(), "1 Davi:ipanema:published:map[spam:2]")
		e.do("PUT", "/reviews/"+held.ID+"/report", caio, map[string]string{"reason": "offensive"}, 204, nil)
		e.want(e.page(ipanema, ana, "all"), "-/0 [0 0 0 0 0] 0:")
		e.do("PUT", "/reviews/admin/"+held.ID+"/status", "admin:"+ana, map[string]string{"status": "rejected"}, 204, nil)
		e.want(queue(), "0")
		e.want(e.rewards(davi), "0 n1 0/0/0: sunset_hunter") // os pontos saem, a conquista fica
	})

	t.Run("excluir a conta apaga tudo", func(t *testing.T) {
		e.t = t
		e.do("PUT", "/discover/swipes/"+ipanema, ana, map[string]string{"decision": "add"}, 204, nil)
		e.want(e.rewards(ana), "2 n1 1/1/1: first_match")
		photo := e.reviews(cristo, ana, "five").Reviews[0].Photos[0]
		e.do("DELETE", "/identity/me", "anon:"+e.user(), nil, 403, nil)
		e.do("DELETE", "/identity/me", ana, nil, 204, nil)
		e.do("PUT", "/reviews/places/"+ipanema+"/mine", ana, map[string]any{"rating": 5}, 401, nil)
		e.deliver()
		e.deliver() // a saída das avaliações muda a nota, num evento novo
		e.want(e.page(cristo, bia, "all"), "3.0/2 [0 1 0 1 0] 2: Caio2 Bia4")
		e.want(e.scan(`SELECT rating_avg::float8 || '/' || rating_count FROM catalog.place_rows WHERE id = $1`, cristo), "3/2")
		e.do("GET", "/media/photos/"+photo.ID, "", nil, 404, nil)
		for _, table := range []string{
			"discover.swipes", "itinerary.itineraries", "reviews.reviews", "reviews.review_votes", "reviews.review_reports",
			"rewards.user_badges", "media.media_files",
		} {
			if n := e.scan(`SELECT count(*)::text FROM `+table+` WHERE user_id = $1`, ana); n != "0" {
				t.Errorf("%s ainda tem %s linhas da conta", table, n)
			}
		}
		if n := e.scan(`SELECT count(*)::text FROM identity.users WHERE id = $1`, ana); n != "0" {
			t.Error("a conta ainda existe")
		}
	})
}
