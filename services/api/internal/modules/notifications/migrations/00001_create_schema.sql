-- +goose Up
CREATE SCHEMA IF NOT EXISTS notifications;

-- Outbox do módulo: o evento é gravado na mesma transação da mudança
-- e o worker publica em bora.events (P-31).
CREATE TABLE notifications.outbox (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name         text        NOT NULL,
    payload      jsonb       NOT NULL,
    occurred_at  timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz
);
CREATE INDEX outbox_pending_idx ON notifications.outbox (occurred_at) WHERE published_at IS NULL;

-- +goose Down
DROP SCHEMA IF EXISTS notifications CASCADE;
