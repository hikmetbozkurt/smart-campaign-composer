-- +goose Up

-- The mock provider plays an outside company: it has its own schema and no reference to the application tables.
CREATE SCHEMA mock_provider;

-- Every accepted message. The primary key makes a second message with the same key impossible.
CREATE TABLE mock_provider.messages (
    idempotency_key     text        PRIMARY KEY,
    provider_message_id uuid        NOT NULL UNIQUE DEFAULT uuidv7(),
    channel             text        NOT NULL,
    recipient_address   text        NOT NULL,
    subject             text,
    body                text        NOT NULL,
    accepted_at         timestamptz NOT NULL DEFAULT now()
);
