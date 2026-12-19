package generate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"bora/services/api/internal/modules/catalog/internal/domain"
)

var rio = City{Slug: "rio-de-janeiro", Name: "Rio de Janeiro", Country: "Brazil"}

// fakeClaude responde como a API em streaming e guarda o pedido.
func fakeClaude(t *testing.T, stop, text string, status int) (*Claude, *map[string]any) {
	t.Helper()
	got := map[string]any{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &got)
		got["beta"] = r.Header.Get("Anthropic-Beta")
		if status != http.StatusOK {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			_, _ = io.WriteString(w, `{"type":"error","error":{"type":"invalid_request_error","message":"não"}}`)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		quoted, _ := json.Marshal(text)
		for _, e := range [][2]string{
			{"message_start", `{"type":"message_start","message":{"id":"m","type":"message","role":"assistant","model":"claude-opus-5-5","content":[],"stop_reason":null,"usage":{"input_tokens":11,"output_tokens":1}}}`},
			{"content_block_start", `{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`},
			{"content_block_delta", `{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":` + string(quoted) + `}}`},
			{"content_block_stop", `{"type":"content_block_stop","index":0}`},
			{"message_delta", `{"type":"message_delta","delta":{"stop_reason":"` + stop + `"},"usage":{"output_tokens":42}}`},
			{"message_stop", `{"type":"message_stop"}`},
		} {
			_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", e[0], e[1])
		}
	}))
	t.Cleanup(srv.Close)
	return NewClaude("chave", "claude-opus-5-5", "medium", option.WithBaseURL(srv.URL), option.WithMaxRetries(0)), &got
}

func TestClaudePlaces(t *testing.T) {
	sample, _, err := Sample{}.Places(context.Background(), rio, []Facts{{Slug: "cristo-redentor"}}, nil)
	if err != nil || len(sample) != 1 {
		t.Fatal(sample, err)
	}
	answer, _ := json.Marshal(map[string]any{"places": sample})
	c, got := fakeClaude(t, "end_turn", string(answer), http.StatusOK)
	places, usage, err := c.Places(context.Background(), rio,
		[]Facts{{Slug: "cristo-redentor", Candidate: Candidate{Name: "Cristo Redentor"}, Extract: "Estátua <art déco>"}}, []string{"cristo-redentor", "pao-de-acucar"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(places, sample) || usage != (Usage{11, 42}) {
		t.Fatalf("resposta lida errada: %+v %+v", places, usage)
	}
	req, _ := json.Marshal(*got)
	for _, want := range []string{`"json_schema"`, `"effort":"medium"`, `"fallbacks":"default"`, `server-side-fallback-2026-07-01`, `pao-de-acucar`, `"stream":true`} {
		if !strings.Contains(string(req), want) {
			t.Errorf("o pedido deveria ter %s", want)
		}
	}
}

func TestClaudeFalhas(t *testing.T) {
	for _, c := range []struct {
		name, stop, text string
		status           int
		permanent        bool
	}{
		{"chave ou pedido recusado", "", "", http.StatusBadRequest, true},
		{"sobrecarga", "", "", http.StatusTooManyRequests, false},
		{"recusa do modelo", "refusal", "", http.StatusOK, true},
		{"cortada no limite", "max_tokens", `{"places":[`, http.StatusOK, false},
		{"campo fora do esquema", "end_turn", `{"places":[],"preco":10}`, http.StatusOK, false},
	} {
		g, _ := fakeClaude(t, c.stop, c.text, c.status)
		_, _, err := g.Places(context.Background(), rio, nil, nil)
		if err == nil || errors.Is(err, ErrPermanent) != c.permanent {
			t.Errorf("%s: permanente=%v, erro %v", c.name, c.permanent, err)
		}
	}
}

// O esquema enviado ao modelo e as structs precisam ter os mesmos campos e valores.
func TestEsquemasBatemComAsStructs(t *testing.T) {
	type node struct {
		Properties map[string]*node `json:"properties"`
		Items      *node            `json:"items"`
		Enum       []any            `json:"enum"`
	}
	var places, outline node
	if json.Unmarshal(placesSchema, &places) != nil || json.Unmarshal(outlineSchema, &outline) != nil {
		t.Fatal("esquema ilegível")
	}
	fields := func(v any) []string {
		var out []string
		for i := range reflect.TypeOf(v).NumField() {
			out = append(out, reflect.TypeOf(v).Field(i).Tag.Get("json"))
		}
		slices.Sort(out)
		return out
	}
	keys := func(n *node) []string {
		var out []string
		for k := range n.Properties {
			out = append(out, k)
		}
		slices.Sort(out)
		return out
	}
	item := places.Properties["places"].Items
	for _, c := range []struct {
		n *node
		v any
	}{{item, Place{}}, {&outline, Outline{}}, {outline.Properties["places"].Items, Candidate{}}, {outline.Properties["climate"].Items, domain.MonthClimate{}}} {
		if !slices.Equal(keys(c.n), fields(c.v)) {
			t.Errorf("%T: esquema %v, struct %v", c.v, keys(c.n), fields(c.v))
		}
	}
	enum := func(n *node) []string {
		var out []string
		for _, v := range n.Enum {
			out = append(out, v.(string))
		}
		return out
	}
	if !slices.Equal(enum(item.Properties["categories"].Items), domain.Categories) || !slices.Equal(enum(item.Properties["best_time"]), domain.BestTimes) {
		t.Error("as listas do esquema e do domínio são diferentes")
	}
	periods := slices.Sorted(slices.Values(domain.Periods))
	if !slices.Equal(keys(item.Properties["period_fit"]), periods) {
		t.Error("períodos diferentes")
	}
}

func TestAmostra(t *testing.T) {
	files, _ := sampleFiles.ReadDir("sample")
	for _, f := range files {
		city := City{Slug: strings.TrimSuffix(f.Name(), ".json"), Name: f.Name()}
		o, _, err := Sample{}.Outline(context.Background(), city, 60)
		if err != nil {
			t.Fatal(f.Name(), err)
		}
		var facts []Facts
		for _, p := range o.Places {
			facts = append(facts, Facts{Slug: domain.Slug(p.Name)})
		}
		places, _, err := Sample{}.Places(context.Background(), city, facts, nil)
		if err != nil || len(places) != len(o.Places) {
			t.Errorf("%s: %d de %d passeios, erro %v", f.Name(), len(places), len(o.Places), err)
		}
	}
	if _, _, err := (Sample{}).Outline(context.Background(), City{Slug: "atlantida", Name: "Atlântida"}, 5); !errors.Is(err, ErrPermanent) {
		t.Error("cidade sem amostra é falha permanente:", err)
	}
}
