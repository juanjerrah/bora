// Package generate escreve o conteúdo do catálogo: com o Claude (P-23) ou com a amostra do
// repositório. Os dois devolvem o mesmo formato, descrito em prompts/*.schema.json.
package generate

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"text/template"

	"bora/services/api/internal/modules/catalog/internal/domain"
)

// City é a cidade a carregar.
type City struct {
	Slug, Name, Country string
}

// Outline é o primeiro passo: a cidade e a lista de passeios.
type Outline struct {
	Tagline domain.Text           `json:"tagline"`
	Climate []domain.MonthClimate `json:"climate"`
	Places  []Candidate           `json:"places"`
}

// Candidate é um passeio escolhido, ainda sem textos.
type Candidate struct {
	Name           string `json:"name"`
	WikipediaTitle string `json:"wikipedia_title"` // em inglês, ou o item do Wikidata (Q123); vazio se não houver
}

// Facts é o que a Wikipedia diz do passeio; acompanha o pedido de textos.
type Facts struct {
	Candidate
	Slug    string
	Extract string
}

// Place é um passeio completo.
type Place struct {
	Slug         string                `json:"slug"`
	Name         domain.Text           `json:"name"`
	Kind         domain.Text           `json:"kind"`
	Neighborhood string                `json:"neighborhood"`
	Categories   []string              `json:"categories"`
	Description  domain.Text           `json:"description"`
	About        domain.Text           `json:"about"`
	Tips         domain.TextList       `json:"tips"`
	Lat          float64               `json:"lat"`
	Lng          float64               `json:"lng"`
	DurationMin  int                   `json:"duration_min_minutes"`
	DurationMax  int                   `json:"duration_max_minutes"`
	BestTime     string                `json:"best_time"`
	FullDay      bool                  `json:"full_day"`
	SeasonMonths []int                 `json:"season_months"`
	PeriodFit    map[string]domain.Fit `json:"period_fit"`
	Alternatives []string              `json:"alternatives"`
	Popularity   int                   `json:"popularity"`
	Confidence   map[string]string     `json:"confidence"`
}

// Usage é o consumo de uma chamada.
type Usage struct{ InputTokens, OutputTokens int64 }

// ErrPermanent marca falha que não melhora tentando de novo.
var ErrPermanent = errors.New("falha permanente")

// Generator escreve o conteúdo de uma cidade.
type Generator interface {
	// Name identifica a fonte gravada em cada campo.
	Name() string
	Outline(ctx context.Context, c City, target int) (Outline, Usage, error)
	// Places escreve os passeios de batch. all traz os slugs da cidade toda, para as alternativas.
	Places(ctx context.Context, c City, batch []Facts, all []string) ([]Place, Usage, error)
}

// Verdict é o resultado da conferência de um candidato.
type Verdict struct {
	Name      string `json:"name"`
	Confirmed bool   `json:"confirmed"`
	Reason    string `json:"reason,omitempty"`
}

// Research é o que o curador pode consultar enquanto monta a lista.
type Research interface {
	// Check confere os candidatos nas fontes. Um erro interrompe a curadoria.
	Check(ctx context.Context, list []Candidate) ([]Verdict, error)
	// Review confere a lista entregue. O erro volta ao modelo, que corrige e entrega de novo.
	Review(o Outline) error
}

// Curator monta a lista de passeios de uma cidade pesquisando e conferindo, em vez de escrever de
// uma vez só como o Generator.
type Curator interface {
	Curate(ctx context.Context, c City, target int, r Research) (Outline, Usage, error)
}

//go:embed prompts/system.v1.md
var systemPrompt string

//go:embed prompts/outline.v1.md
var outlinePrompt string

//go:embed prompts/places.v1.md
var placesPrompt string

//go:embed prompts/curator.v1.md
var curatorPrompt string

//go:embed prompts/curate.v1.md
var curatePrompt string

//go:embed prompts/outline.v1.schema.json
var outlineSchema []byte

//go:embed prompts/places.v1.schema.json
var placesSchema []byte

var prompts = func() *template.Template {
	t := template.New("")
	for name, text := range map[string]string{"outline": outlinePrompt, "places": placesPrompt, "curate": curatePrompt} {
		template.Must(t.New(name).Parse(text))
	}
	return t
}()

func render(name string, data any) (string, error) {
	var b strings.Builder
	err := prompts.ExecuteTemplate(&b, name, data)
	return b.String(), err
}

// decode lê a resposta e recusa campo desconhecido: o esquema e as structs andam juntos.
func decode(raw []byte, v any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("resposta fora do esquema: %w", err)
	}
	return nil
}

// Check confere o que o esquema JSON não garante.
func (o Outline) Check() error {
	months := make([]int, 0, 12)
	for _, m := range o.Climate {
		if !slices.Contains(domain.Rains, m.Rain) || m.TempMinC > m.TempMaxC {
			return fmt.Errorf("clima do mês %d inválido", m.Month)
		}
		months = append(months, m.Month)
	}
	slices.Sort(months)
	if !slices.Equal(months, []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12}) {
		return errors.New("o clima precisa dos 12 meses")
	}
	if len(o.Places) == 0 {
		return errors.New("nenhum passeio na lista")
	}
	return nil
}
