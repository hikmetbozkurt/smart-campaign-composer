-- +goose Up

-- Ids come from the imported customer data, so the database does not generate them.
CREATE TABLE users (
    id            bigint      PRIMARY KEY,
    first_name    text        NOT NULL CHECK (first_name <> ''),
    last_name     text        NOT NULL CHECK (last_name <> ''),
    email         text        NOT NULL UNIQUE,
    phone         text        NOT NULL UNIQUE,
    city          text        NOT NULL,
    registered_at timestamptz NOT NULL
);

CREATE INDEX users_city_idx ON users (city);

-- A missing row means no consent.
CREATE TABLE channel_consents (
    user_id    bigint      NOT NULL REFERENCES users (id),
    channel    text        NOT NULL CHECK (channel IN ('sms', 'email')),
    is_granted boolean     NOT NULL,
    changed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, channel)
);

CREATE TABLE user_events (
    -- Breaks the tie between two events of the same instant: the higher id happened later.
    id          bigint         GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     bigint         NOT NULL REFERENCES users (id),
    event_type  text           NOT NULL CHECK (event_type IN ('cartAdded', 'purchase')),
    amount      numeric(12, 2) CHECK (amount > 0),
    occurred_at timestamptz    NOT NULL,
    CONSTRAINT user_events_only_purchase_has_amount CHECK ((event_type = 'purchase') = (amount IS NOT NULL))
);

-- Answers "latest event of this type for this user" without reading the table.
CREATE INDEX user_events_latest_idx ON user_events (user_id, event_type, occurred_at DESC, id DESC);
