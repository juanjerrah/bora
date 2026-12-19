package generate

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
)

//go:embed sample/*.json
var sampleFiles embed.FS

// Sample devolve o conteúdo guardado no repositório: deixa a carga inteira rodar sem chave
// da API e cobre poucas cidades. Passa pela mesma validação e revisão.
type Sample struct{}

type sampleFile struct {
	Outline
	Details []Place `json:"details"`
}

// Name identifica a fonte.
func (Sample) Name() string { return "amostra" }

func (Sample) load(city City) (sampleFile, error) {
	var f sampleFile
	raw, err := sampleFiles.ReadFile("sample/" + city.Slug + ".json")
	if err != nil {
		return f, fmt.Errorf("%w: sem amostra para %s; defina ANTHROPIC_API_KEY no worker para gerar com o Claude", ErrPermanent, city.Name)
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		return f, fmt.Errorf("%w: amostra %s: %w", ErrPermanent, city.Slug, err)
	}
	return f, nil
}

// Outline devolve a lista guardada, limitada a target.
func (s Sample) Outline(_ context.Context, city City, target int) (Outline, Usage, error) {
	f, err := s.load(city)
	if err != nil {
		return Outline{}, Usage{}, err
	}
	f.Places = f.Places[:min(target, len(f.Places))]
	return f.Outline, Usage{}, f.Check()
}

// Places devolve os passeios do lote.
func (s Sample) Places(_ context.Context, city City, batch []Facts, _ []string) ([]Place, Usage, error) {
	f, err := s.load(city)
	if err != nil {
		return nil, Usage{}, err
	}
	var out []Place
	for _, b := range batch {
		for _, p := range f.Details {
			if p.Slug == b.Slug {
				out = append(out, p)
			}
		}
	}
	return out, Usage{}, nil
}
