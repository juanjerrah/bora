package generate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// Claude gera o conteúdo pela API da Anthropic, com saída presa ao esquema JSON.
type Claude struct {
	client        anthropic.Client
	model, effort string
}

// NewClaude cria o gerador. opts serve aos testes.
func NewClaude(apiKey, model, effort string, opts ...option.RequestOption) *Claude {
	opts = append([]option.RequestOption{option.WithAPIKey(apiKey), option.WithMaxRetries(5)}, opts...)
	return &Claude{client: anthropic.NewClient(opts...), model: model, effort: effort}
}

// Name devolve o modelo.
func (c *Claude) Name() string { return c.model }

// Outline pede a cidade e a lista de passeios.
func (c *Claude) Outline(ctx context.Context, city City, target int) (Outline, Usage, error) {
	var out Outline
	prompt, err := render("outline", map[string]any{"City": city, "Target": target})
	if err != nil {
		return out, Usage{}, err
	}
	u, err := c.ask(ctx, prompt, outlineSchema, &out)
	if err == nil {
		err = out.Check()
	}
	return out, u, err
}

// Places pede os textos e atributos de um lote.
func (c *Claude) Places(ctx context.Context, city City, batch []Facts, all []string) ([]Place, Usage, error) {
	prompt, err := render("places", map[string]any{"City": city, "Batch": batch, "All": all})
	if err != nil {
		return nil, Usage{}, err
	}
	var out struct {
		Places []Place `json:"places"`
	}
	u, err := c.ask(ctx, prompt, placesSchema, &out)
	return out.Places, u, err
}

func (c *Claude) ask(ctx context.Context, prompt string, schema []byte, v any) (Usage, error) {
	stream := c.client.Beta.Messages.NewStreaming(ctx, anthropic.BetaMessageNewParams{
		Model:     c.model,
		MaxTokens: 64000,
		System:    []anthropic.BetaTextBlockParam{{Text: systemPrompt}},
		Messages:  []anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(anthropic.NewBetaTextBlock(prompt))},
		OutputConfig: anthropic.BetaOutputConfigParam{
			Effort: anthropic.BetaOutputConfigEffort(c.effort),
			Format: anthropic.BetaJSONOutputFormatParam{Schema: json.RawMessage(schema)},
		},
		// Se um filtro de segurança recusar por engano, a API refaz o pedido em outro modelo.
		Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
		Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
	})
	defer func() { _ = stream.Close() }()
	var msg anthropic.BetaMessage
	for stream.Next() {
		if err := msg.Accumulate(stream.Current()); err != nil {
			return Usage{}, fmt.Errorf("claude: %w", err)
		}
	}
	u := Usage{InputTokens: msg.Usage.InputTokens, OutputTokens: msg.Usage.OutputTokens}
	if err := stream.Err(); err != nil {
		return u, apiError(err)
	}
	switch msg.StopReason {
	case anthropic.BetaStopReasonEndTurn:
	case anthropic.BetaStopReasonRefusal:
		return u, fmt.Errorf("%w: o modelo recusou o pedido", ErrPermanent)
	default:
		return u, fmt.Errorf("resposta incompleta: %s", msg.StopReason)
	}
	var text string
	for _, b := range msg.Content {
		if t, ok := b.AsAny().(anthropic.BetaTextBlock); ok {
			text += t.Text
		}
	}
	return u, decode([]byte(text), v)
}

// apiError separa a falha que não melhora tentando de novo.
func apiError(err error) error {
	var api *anthropic.Error
	if errors.As(err, &api) {
		switch api.StatusCode {
		case http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound:
			return fmt.Errorf("%w: claude: %w", ErrPermanent, err)
		}
	}
	return fmt.Errorf("claude: %w", err)
}
