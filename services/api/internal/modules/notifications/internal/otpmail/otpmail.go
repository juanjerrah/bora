// Package otpmail monta e envia o e-mail com o código de login (fila email.otp).
package otpmail

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"bora/services/api/internal/platform/events"
	"bora/services/api/internal/platform/mail"
)

// EventName é o evento que pede o envio. Contrato em packages/events/schemas/identity.
const EventName = "identity.otp_requested.v1"

// Mailer entrega um e-mail.
type Mailer interface {
	Send(ctx context.Context, m mail.Message) error
}

// Handler consome EventName.
type Handler struct {
	Mailer Mailer
	Log    *slog.Logger
}

type payload struct {
	Email     string    `json:"email"`
	Locale    string    `json:"locale"`
	ExpiresAt time.Time `json:"expires_at"`
	Secret    struct {
		Code string `json:"code"`
	} `json:"secret"`
}

// Handle envia o código. Se já venceu, descarta: um código morto só confunde.
func (h *Handler) Handle(ctx context.Context, e events.Envelope) error {
	var p payload
	if err := json.Unmarshal(e.Payload, &p); err != nil {
		return err
	}
	if p.Email == "" || p.Secret.Code == "" {
		return errors.New("evento sem e-mail ou sem código")
	}
	if time.Now().After(p.ExpiresAt) {
		h.Log.InfoContext(ctx, "código vencido antes do envio, descartado", "event_id", e.ID)
		return nil
	}
	return h.Mailer.Send(ctx, message(p.Email, p.Locale, p.Secret.Code))
}

type texts struct{ subject, title, body, ignore, team, tagline string }

var byLocale = map[string]texts{
	"pt-BR": {
		subject: "%s é o seu código do Bora",
		title:   "Seu código para entrar",
		body:    "Digite este código no app. Ele vale por 10 minutos.",
		ignore:  "Não pediu este código? Ignore este e-mail. Ninguém entra na sua conta sem ele.",
		team:    "Equipe Bora",
		tagline: "Roteiros de viagem, um passeio por vez.",
	},
	"en-US": {
		subject: "%s is your Bora code",
		title:   "Your sign-in code",
		body:    "Enter this code in the app. It is valid for 10 minutes.",
		ignore:  "Didn't ask for this code? Ignore this email. No one can access your account without it.",
		team:    "The Bora team",
		tagline: "Travel itineraries, one stop at a time.",
	},
	"es-ES": {
		subject: "%s es tu código de Bora",
		title:   "Tu código para entrar",
		body:    "Introduce este código en la app. Es válido durante 10 minutos.",
		ignore:  "¿No pediste este código? Ignora este correo. Nadie puede entrar en tu cuenta sin él.",
		team:    "Equipo de Bora",
		tagline: "Itinerarios de viaje, un paseo a la vez.",
	},
}

func message(to, locale, code string) mail.Message {
	t, ok := byLocale[locale]
	if !ok {
		locale = "en-US"
		t = byLocale[locale]
	}
	return mail.Message{
		To:      to,
		Subject: fmt.Sprintf(t.subject, code),
		Text:    fmt.Sprintf("%s\n\n%s\n\n%s\n\n%s\n\n-- \n%s\n%s\n", t.title, code, t.body, t.ignore, t.team, t.tagline),
		// Os textos são fixos e o código só tem dígitos: nada aqui vem do usuário.
		HTML: fmt.Sprintf(`<!doctype html><html lang="%s"><body style="margin:0;padding:32px 16px;background:#F4F7F6;font-family:system-ui,-apple-system,'Segoe UI',sans-serif;color:#15201F">
<div style="max-width:440px;margin:0 auto;padding:32px;background:#FFFFFF;border-radius:18px">
<img src="cid:bora-logo" width="80" height="28" alt="Bora" style="display:block;border:0;width:80px;height:28px">
<h1 style="margin:24px 0 0;font-size:22px">%s</h1>
<p style="margin:20px 0;padding:16px;border-radius:14px;background:#E3F3F0;text-align:center;font-size:32px;font-weight:800;letter-spacing:8px">%s</p>
<p style="margin:0;font-size:15px;line-height:1.5">%s</p>
<p style="margin:20px 0 0;font-size:13px;line-height:1.5;color:#5E6B69">%s</p>
<div style="margin:28px 0 0;padding:24px 0 0;border-top:1px solid #E7ECEB">
%s
</div>
</div></body></html>`, locale, t.title, code, t.body, t.ignore, signature(t)),
		Images: []mail.Image{{ID: "bora-logo", PNG: logoPNG}, {ID: "bora-icone", PNG: iconPNG}},
	}
}
