-- +goose Up

-- Both the send queue and the permanent record of every message.
CREATE TABLE deliveries (
    -- Sent to the provider as the Idempotency-Key.
    id                uuid        PRIMARY KEY DEFAULT uuidv7(),
    campaign_id       uuid        NOT NULL REFERENCES campaigns (id),
    user_id           bigint      NOT NULL REFERENCES users (id),
    channel           text        NOT NULL CHECK (channel IN ('sms', 'email')),
    -- Address and text are frozen at approval: exactly what the marketer approved is sent.
    recipient_address text        NOT NULL CHECK (recipient_address <> ''),
    subject           text        CHECK (subject <> ''),
    body              text        NOT NULL CHECK (body <> ''),
    status            text        NOT NULL DEFAULT 'queued'
        CHECK (status IN ('queued', 'sending', 'sent', 'failed', 'skipped', 'unknown')),
    status_reason     text,
    next_attempt_at   timestamptz NOT NULL DEFAULT now(),
    lease_token       uuid,
    lease_expires_at  timestamptz,
    CONSTRAINT deliveries_one_message_per_person UNIQUE (campaign_id, user_id, channel),
    CONSTRAINT deliveries_only_email_has_subject CHECK ((channel = 'email') = (subject IS NOT NULL)),
    CONSTRAINT deliveries_lease_only_while_sending
        CHECK ((status = 'sending') = (lease_token IS NOT NULL)
           AND (lease_token IS NULL) = (lease_expires_at IS NULL))
);

-- Finished rows stay out of these indexes, so the queue stays fast as history grows.
CREATE INDEX deliveries_queued_idx ON deliveries (channel, next_attempt_at) WHERE status = 'queued';
CREATE INDEX deliveries_leased_idx ON deliveries (channel, lease_expires_at) WHERE status = 'sending';

CREATE TABLE delivery_attempts (
    delivery_id    uuid        NOT NULL REFERENCES deliveries (id),
    attempt_number integer     NOT NULL CHECK (attempt_number > 0),
    started_at     timestamptz NOT NULL DEFAULT now(),
    -- Null means the worker never recorded a result: the message may have been sent.
    outcome        text        CHECK (outcome IN
        ('accepted', 'rateLimited', 'inProgress', 'notReached', 'uncertain', 'rejected')),
    http_status    integer,
    retry_after_ms bigint      CHECK (retry_after_ms >= 0),
    duration_ms    bigint      CHECK (duration_ms >= 0),
    PRIMARY KEY (delivery_id, attempt_number)
);

-- One row per channel, shared by all workers. The rows are part of the schema, not seed data.
CREATE TABLE channel_limits (
    channel      text        PRIMARY KEY CHECK (channel IN ('sms', 'email')),
    next_slot_at timestamptz NOT NULL DEFAULT now(),
    paused_until timestamptz
);

INSERT INTO channel_limits (channel) VALUES ('sms'), ('email');
