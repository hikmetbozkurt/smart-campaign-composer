-- +goose Up

CREATE TABLE campaigns (
    id                     uuid        PRIMARY KEY DEFAULT uuidv7(),
    version                integer     NOT NULL DEFAULT 1 CHECK (version > 0),
    status                 text        NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'approved', 'cancelled')),
    brief                  text        NOT NULL CHECK (brief <> ''),
    segment                jsonb       CHECK (jsonb_typeof(segment) = 'object'),
    -- Everyone who matches the segment, including people without consent. Null until calculated.
    audience_matched_count integer     CHECK (audience_matched_count >= 0),
    audience_calculated_at timestamptz,
    -- People who left the audience between preview and approval.
    audience_removed_count integer     CHECK (audience_removed_count >= 0),
    sms_body               text,
    email_subject          text,
    email_body             text,
    channels               text[]      NOT NULL DEFAULT '{sms,email}'
        CHECK (cardinality(channels) > 0 AND channels <@ '{sms,email}'),
    -- Hash of the approved segment and content, used to warn about a similar campaign.
    fingerprint            text,
    created_at             timestamptz NOT NULL DEFAULT now(),
    approved_at            timestamptz,
    -- Null means "send right after approval".
    scheduled_at           timestamptz,
    CONSTRAINT campaigns_audience_is_complete
        CHECK ((audience_matched_count IS NULL) = (audience_calculated_at IS NULL)),
    CONSTRAINT campaigns_draft_is_not_approved
        CHECK (status <> 'draft' OR (approved_at IS NULL AND scheduled_at IS NULL)),
    CONSTRAINT campaigns_approval_is_complete
        CHECK (status = 'draft' OR (approved_at IS NOT NULL AND segment IS NOT NULL AND fingerprint IS NOT NULL)),
    -- coalesce: a CHECK accepts NULL, so a missing text must become false.
    CONSTRAINT campaigns_approved_content_is_complete
        CHECK (status = 'draft' OR (
            ('sms' <> ALL (channels) OR coalesce(sms_body ~ '\S', false))
            AND ('email' <> ALL (channels) OR coalesce(email_subject ~ '\S' AND email_body ~ '\S', false)))),
    CONSTRAINT campaigns_only_scheduled_is_cancelled
        CHECK (status <> 'cancelled' OR scheduled_at IS NOT NULL)
);

-- The people the marketer saw in the preview. Emptied at approval, when deliveries take over.
CREATE TABLE campaign_audience (
    campaign_id uuid   NOT NULL REFERENCES campaigns (id) ON DELETE CASCADE,
    channel     text   NOT NULL CHECK (channel IN ('sms', 'email')),
    user_id     bigint NOT NULL REFERENCES users (id),
    PRIMARY KEY (campaign_id, channel, user_id)
);
