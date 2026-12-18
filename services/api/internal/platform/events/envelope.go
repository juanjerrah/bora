// Package events define o envelope comum dos eventos entre módulos.
// O contrato de cada evento fica em packages/events (JSON Schema), na raiz do repositório.
package events

import (
	"encoding/json"
	"time"
)

// Envelope é o formato publicado na exchange bora.events e gravado no outbox.
type Envelope struct {
	ID         string          `json:"id"`          // UUID do evento
	Name       string          `json:"name"`        // ex.: "itinerary.item_added.v1"
	Source     string          `json:"source"`      // módulo que publicou
	OccurredAt time.Time       `json:"occurred_at"` // UTC
	Payload    json.RawMessage `json:"payload"`
}
