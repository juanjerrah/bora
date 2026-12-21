package generate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// scriptedClaude responde um turno por vez, cada um chamando uma ferramenta, e guarda os pedidos.
func scriptedClaude(t *testing.T, turns ...[2]string) (*Claude, *[]string) {
	t.Helper()
	var asked []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		asked = append(asked, string(body))
		if len(asked) > len(turns) {
			t.Errorf("pedido %d não esperado", len(asked))
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		tool, input := turns[len(asked)-1][0], turns[len(asked)-1][1]
		w.Header().Set("Content-Type", "text/event-stream")
		block, delta, stop := `{"type":"text","text":""}`, map[string]any{"type": "text_delta", "text": input}, "end_turn"
		if tool != "" {
			block = fmt.Sprintf(`{"type":"tool_use","id":"t%d","name":%q,"input":{}}`, len(asked), tool)
			delta, stop = map[string]any{"type": "input_json_delta", "partial_json": input}, "tool_use"
		}
		raw, _ := json.Marshal(delta)
		for _, e := range [][2]string{
			{"message_start", `{"type":"message_start","message":{"id":"m","type":"message","role":"assistant","model":"claude-opus-5-5","content":[],"stop_reason":null,"usage":{"input_tokens":10,"output_tokens":1}}}`},
			{"content_block_start", `{"type":"content_block_start","index":0,"content_block":` + block + `}`},
			{"content_block_delta", `{"type":"content_block_delta","index":0,"delta":` + string(raw) + `}`},
			{"content_block_stop", `{"type":"content_block_stop","index":0}`},
			{"message_delta", `{"type":"message_delta","delta":{"stop_reason":"` + stop + `"},"usage":{"output_tokens":5}}`},
			{"message_stop", `{"type":"message_stop"}`},
		} {
			_, _ = fmt.Fprintf(w, "event: %s\ndata: %s\n\n", e[0], e[1])
		}
	}))
	t.Cleanup(srv.Close)
	return NewClaude("chave", "claude-opus-5-5", "medium", option.WithBaseURL(srv.URL), option.WithMaxRetries(0)), &asked
}

type fakeResearch struct {
	checked  []Candidate
	checkErr error
	refusals int
}

func (f *fakeResearch) Check(_ context.Context, list []Candidate) ([]Verdict, error) {
	f.checked = append(f.checked, list...)
	return []Verdict{{Name: "Cristo Redentor", Confirmed: true}}, f.checkErr
}

func (f *fakeResearch) Review(Outline) error {
	if f.refusals > 0 {
		f.refusals--
		return errors.New("troque a Torre Inventada")
	}
	return nil
}

func TestCuradoria(t *testing.T) {
	o, _, err := Sample{}.Outline(context.Background(), rio, 5)
	if err != nil {
		t.Fatal(err)
	}
	list, _ := json.Marshal(o)
	check := [2]string{checkTool, `{"places":[{"name":"Cristo Redentor","wikipedia_title":"Christ the Redeemer (statue)"}]}`}
	submit := [2]string{submitTool, string(list)}

	// Confere, entrega, corrige o que a revisão apontou e para na lista aceita, sem outro turno.
	c, asked := scriptedClaude(t, check, submit, submit)
	r := &fakeResearch{refusals: 1}
	got, usage, err := c.Curate(context.Background(), rio, 20, r)
	if err != nil || len(got.Places) != len(o.Places) || len(got.Climate) != 12 {
		t.Fatalf("lista: %+v, erro %v", got, err)
	}
	if usage != (Usage{30, 15}) || len(r.checked) != 1 || r.checked[0].WikipediaTitle == "" {
		t.Errorf("uso %+v, conferidos %+v", usage, r.checked)
	}
	for i, want := range [][]string{
		{`"web_search_20260318"`, `"strict":true`, `"$defs"`, `"fallbacks":"default"`, `Rio de Janeiro`, `20 itens`},
		{`\"confirmed\":true`},
		{`troque a Torre Inventada`, `"is_error":true`},
	} {
		for _, w := range want {
			if !strings.Contains((*asked)[i], w) {
				t.Errorf("o pedido %d deveria ter %s", i+1, w)
			}
		}
	}

	// Lista fora do formato volta para o modelo; terminar sem entregar é falha.
	c, asked = scriptedClaude(t, [2]string{submitTool, `{"tagline":{},"climate":[],"places":[]}`}, [2]string{"", "Desisto."})
	if _, _, err := c.Curate(context.Background(), rio, 20, &fakeResearch{}); err == nil || errors.Is(err, ErrPermanent) || len(*asked) != 2 {
		t.Errorf("sem lista: %v em %d pedidos", err, len(*asked))
	}
	// O mapa fora do ar interrompe na hora, com o erro dele.
	down := errors.New("mapa fora do ar")
	c, asked = scriptedClaude(t, check)
	if _, _, err := c.Curate(context.Background(), rio, 20, &fakeResearch{checkErr: down}); !errors.Is(err, down) || len(*asked) != 1 {
		t.Errorf("mapa fora: %v em %d pedidos", err, len(*asked))
	}
	// Um modelo que só confere não gira para sempre.
	turns := make([][2]string, curatorTurns)
	for i := range turns {
		turns[i] = check
	}
	c, asked = scriptedClaude(t, turns...)
	if _, _, err := c.Curate(context.Background(), rio, 20, &fakeResearch{}); err == nil || len(*asked) != curatorTurns {
		t.Errorf("limite de turnos: %v em %d pedidos", err, len(*asked))
	}
	// Chave recusada não vale outra tentativa.
	bad, _ := fakeClaude(t, "", "", http.StatusUnauthorized)
	if _, _, err := bad.Curate(context.Background(), rio, 20, &fakeResearch{}); !errors.Is(err, ErrPermanent) {
		t.Error("chave recusada:", err)
	}
}
