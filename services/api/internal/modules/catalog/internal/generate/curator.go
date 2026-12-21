package generate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/toolrunner"
)

// Limites de uma curadoria: seguram o custo se o modelo não chegar a uma lista.
const (
	curatorTurns = 12
	webSearches  = 4 // por turno
)

const checkTool, submitTool = "check_places", "submit_list"

var checkSchema = []byte(`{"type": "object", "additionalProperties": false, "required": ["places"], "properties": {
	"places": {"type": "array", "items": {"type": "object", "additionalProperties": false,
		"required": ["name", "wikipedia_title"], "properties": {
			"name": {"type": "string", "description": "Nome em português, como vai na lista"},
			"wikipedia_title": {"type": "string", "description": "Título exato na Wikipedia em inglês; vazio se não tiver certeza"}}}}}}`)

// errDelivered interrompe a conversa quando a lista é aceita: não há por que pagar mais um turno.
var errDelivered = errors.New("lista entregue")

// Curate deixa o modelo pesquisar na web, conferir os lugares e só então entregar a lista.
func (c *Claude) Curate(ctx context.Context, city City, target int, r Research) (Outline, Usage, error) {
	prompt, err := render("curate", map[string]any{"City": city, "Target": target})
	if err != nil {
		return Outline{}, Usage{}, err
	}
	run, stop := context.WithCancelCause(ctx)
	defer stop(nil)

	// As ferramentas de um mesmo turno rodam em paralelo.
	var mu sync.Mutex
	var accepted *Outline

	check, err := toolrunner.NewBetaToolFromBytes(checkTool,
		"Confere se cada lugar existe e fica na cidade ou perto dela. Mande todos os candidatos numa chamada só.",
		checkSchema, func(ctx context.Context, in struct {
			Places []Candidate `json:"places"`
		}) (anthropic.BetaToolResultBlockParamContentUnion, error) {
			verdicts, err := r.Check(ctx, in.Places)
			if err != nil {
				stop(err) // a fonte está fora: o modelo não tem o que corrigir
				return anthropic.BetaToolResultBlockParamContentUnion{}, err
			}
			raw, err := json.Marshal(verdicts)
			return textResult(string(raw)), err
		})
	if err != nil {
		return Outline{}, Usage{}, err
	}
	submit, err := toolrunner.NewBetaToolFromBytes(submitTool,
		"Entrega a lista final de passeios, com o resumo e o clima da cidade. Use uma vez, no fim, só com lugares confirmados.",
		outlineSchema, func(_ context.Context, raw json.RawMessage) (anthropic.BetaToolResultBlockParamContentUnion, error) {
			var o Outline
			err := decode(raw, &o)
			if err == nil {
				err = o.Check()
			}
			if err == nil {
				err = r.Review(o)
			}
			if err != nil {
				return anthropic.BetaToolResultBlockParamContentUnion{}, err
			}
			mu.Lock()
			accepted = &o
			mu.Unlock()
			stop(errDelivered)
			return textResult("Lista recebida."), nil
		})
	if err != nil {
		return Outline{}, Usage{}, err
	}

	runner := c.client.Beta.Messages.NewToolRunnerStreaming([]anthropic.BetaTool{check, submit}, anthropic.BetaToolRunnerParams{
		BetaMessageNewParams: anthropic.BetaMessageNewParams{
			Model:     c.model,
			MaxTokens: 64000,
			System:    []anthropic.BetaTextBlockParam{{Text: curatorPrompt}},
			Messages:  []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(prompt))},
			Tools: []anthropic.BetaToolUnionParam{
				{OfWebSearchTool20260318: &anthropic.BetaWebSearchTool20260318Param{MaxUses: anthropic.Int(webSearches)}},
				strict(check), strict(submit),
			},
			// Cada turno reenvia a conversa: o cache faz o que já foi lido custar uma fração.
			CacheControl: anthropic.NewBetaCacheControlEphemeralParam(),
			OutputConfig: anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffort(c.effort)},
			Fallbacks:    anthropic.BetaFallbacksParamOfDefault(),
			Betas:        []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
		},
		MaxIterations: curatorTurns,
		DisableThread: true,
	})
	var usage Usage
	var failure error
	for !runner.IsCompleted() && failure == nil {
		before := runner.LastMessage()
		for _, err := range runner.NextStreaming(run) {
			if err != nil {
				failure = err
				break
			}
		}
		last := runner.LastMessage()
		if last == nil || last == before {
			break
		}
		// O que veio do cache também é entrada, e o painel mostra o total.
		usage.InputTokens += last.Usage.InputTokens + last.Usage.CacheReadInputTokens + last.Usage.CacheCreationInputTokens
		usage.OutputTokens += last.Usage.OutputTokens
	}
	mu.Lock()
	defer mu.Unlock()
	switch cause := context.Cause(run); {
	case accepted != nil:
		return *accepted, usage, nil
	case ctx.Err() != nil:
		return Outline{}, usage, ctx.Err()
	case cause != nil:
		return Outline{}, usage, cause
	case failure != nil:
		return Outline{}, usage, apiError(failure)
	}
	if last := runner.LastMessage(); last != nil && last.StopReason == anthropic.BetaStopReasonRefusal {
		return Outline{}, usage, fmt.Errorf("%w: o modelo recusou o pedido", ErrPermanent)
	}
	return Outline{}, usage, errors.New("o curador terminou sem entregar a lista")
}

func textResult(s string) anthropic.BetaToolResultBlockParamContentUnion {
	return anthropic.BetaToolResultBlockParamContentUnion{OfText: &anthropic.BetaTextBlockParam{Text: s}}
}

// strict descreve a ferramenta com o formato dos argumentos garantido pela API.
func strict(t anthropic.BetaTool) anthropic.BetaToolUnionParam {
	return anthropic.BetaToolUnionParam{OfTool: &anthropic.BetaToolParam{
		Name: t.Name(), Description: anthropic.String(t.Description()), InputSchema: t.InputSchema(), Strict: anthropic.Bool(true),
	}}
}
