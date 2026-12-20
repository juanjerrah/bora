-- +goose Up
-- Uma avaliação por pessoa e passeio. user_id, place_id e media_id são ids de outros módulos, sem
-- chave estrangeira (P-31).
CREATE TABLE reviews.reviews (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    place_id   uuid        NOT NULL,
    user_id    uuid        NOT NULL,
    rating     smallint    NOT NULL CHECK (rating BETWEEN 1 AND 5),
    tags       text[]      NOT NULL DEFAULT '{}',
    body       text        NOT NULL DEFAULT '' CHECK (char_length(body) <= 500),
    -- Só "published" aparece e conta na média. "pending" espera uma pessoa no painel (P-13).
    status     text        NOT NULL CHECK (status IN ('published', 'pending', 'rejected')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, place_id)
);
CREATE INDEX reviews_place_idx ON reviews.reviews (place_id, created_at DESC) WHERE status = 'published';
CREATE INDEX reviews_pending_idx ON reviews.reviews (updated_at) WHERE status = 'pending';

CREATE TABLE reviews.review_photos (
    review_id uuid    NOT NULL REFERENCES reviews.reviews (id) ON DELETE CASCADE,
    media_id  uuid    NOT NULL UNIQUE,
    position  integer NOT NULL,
    PRIMARY KEY (review_id, media_id)
);

CREATE TABLE reviews.review_votes (
    review_id uuid NOT NULL REFERENCES reviews.reviews (id) ON DELETE CASCADE,
    user_id   uuid NOT NULL,
    PRIMARY KEY (review_id, user_id)
);
CREATE INDEX review_votes_user_idx ON reviews.review_votes (user_id);

-- Denúncias em aberto. A decisão no painel as apaga.
CREATE TABLE reviews.review_reports (
    review_id  uuid        NOT NULL REFERENCES reviews.reviews (id) ON DELETE CASCADE,
    user_id    uuid        NOT NULL,
    reason     text        NOT NULL CHECK (reason IN ('offensive', 'spam', 'privacy', 'other')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (review_id, user_id)
);
CREATE INDEX review_reports_user_idx ON reviews.review_reports (user_id);

-- +goose Down
DROP TABLE reviews.review_reports;
DROP TABLE reviews.review_votes;
DROP TABLE reviews.review_photos;
DROP TABLE reviews.reviews;
