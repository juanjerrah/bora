package otpmail

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"bora/services/api/internal/platform/events"
	"bora/services/api/internal/platform/mail"
)

type outboxMailer struct {
	sent []mail.Message
	err  error
}

func (m *outboxMailer) Send(_ context.Context, msg mail.Message) error {
	m.sent = append(m.sent, msg)
	return m.err
}

func event(t *testing.T, locale, code string, expires time.Time) events.Envelope {
	t.Helper()
	b, err := json.Marshal(map[string]any{
		"email": "ana@email.com", "locale": locale, "expires_at": expires, "secret": map[string]string{"code": code},
	})
	if err != nil {
		t.Fatal(err)
	}
	return events.Envelope{ID: "1", Name: EventName, Payload: b}
}

func TestHandle(t *testing.T) {
	later := time.Now().Add(time.Minute)
	for locale, subject := range map[string]string{
		"pt-BR": "012345 é o seu código do Bora",
		"es-ES": "012345 es tu código de Bora",
		"en-US": "012345 is your Bora code",
		"fr-FR": "012345 is your Bora code",
	} {
		m := &outboxMailer{}
		h := Handler{Mailer: m, Log: slog.New(slog.DiscardHandler)}
		if err := h.Handle(context.Background(), event(t, locale, "012345", later)); err != nil {
			t.Fatal(err)
		}
		if len(m.sent) != 1 || m.sent[0].Subject != subject || m.sent[0].To != "ana@email.com" {
			t.Fatalf("%s: %+v", locale, m.sent)
		}
		for _, body := range []string{m.sent[0].Text, m.sent[0].HTML} {
			if !strings.Contains(body, "012345") || strings.Contains(body, "%!") {
				t.Errorf("%s: corpo errado: %s", locale, body)
			}
			if sign := byLocale[locale]; sign.team != "" && (!strings.Contains(body, sign.team) || !strings.Contains(body, sign.tagline)) {
				t.Errorf("%s: sem a assinatura da marca: %s", locale, body)
			}
		}
		for _, img := range m.sent[0].Images {
			if len(img.PNG) == 0 || !strings.Contains(m.sent[0].HTML, `src="cid:`+img.ID+`"`) {
				t.Errorf("%s: imagem %s vazia ou fora do HTML", locale, img.ID)
			}
		}
		if n := strings.Count(m.sent[0].HTML, "cid:"); n != 2 || len(m.sent[0].Images) != n {
			t.Errorf("%s: o HTML cita %d imagens e a mensagem leva %d", locale, n, len(m.sent[0].Images))
		}
	}
}

func TestHandleNaoEnvia(t *testing.T) {
	m := &outboxMailer{}
	h := Handler{Mailer: m, Log: slog.New(slog.DiscardHandler)}
	if err := h.Handle(context.Background(), event(t, "pt-BR", "012345", time.Now().Add(-time.Second))); err != nil {
		t.Errorf("código vencido deve ser descartado sem erro: %v", err)
	}
	if err := h.Handle(context.Background(), event(t, "pt-BR", "", time.Now().Add(time.Minute))); err == nil {
		t.Error("evento sem código deveria falhar")
	}
	if len(m.sent) != 0 {
		t.Errorf("enviou %d e-mails", len(m.sent))
	}
	m.err = errors.New("smtp fora")
	if err := h.Handle(context.Background(), event(t, "pt-BR", "012345", time.Now().Add(time.Minute))); err == nil {
		t.Error("falha do SMTP precisa voltar como erro, para a fila tentar de novo")
	}
}
