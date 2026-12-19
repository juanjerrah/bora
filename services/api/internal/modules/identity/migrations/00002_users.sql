-- +goose Up
CREATE TABLE identity.users (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    anonymous         boolean     NOT NULL,
    name              text        NOT NULL DEFAULT '',
    email             text,
    interests         text[]      NOT NULL DEFAULT '{}',
    -- Aceite dos Termos e da Política ao criar a conta (RF-06). Vazio na conta anônima.
    terms_accepted_at timestamptz,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT users_email_lower CHECK (email = lower(email)),
    CONSTRAINT users_anonymous_sem_email CHECK (NOT anonymous OR email IS NULL)
);
CREATE UNIQUE INDEX users_email_key ON identity.users (email) WHERE email IS NOT NULL;

-- Cada forma de entrar numa conta. No provedor "email" o subject é o próprio e-mail.
CREATE TABLE identity.auth_identities (
    provider   text        NOT NULL CHECK (provider IN ('email', 'google', 'apple')),
    subject    text        NOT NULL,
    user_id    uuid        NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (provider, subject)
);
CREATE INDEX auth_identities_user_idx ON identity.auth_identities (user_id);

-- +goose Down
DROP TABLE identity.auth_identities;
DROP TABLE identity.users;
