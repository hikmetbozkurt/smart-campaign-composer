package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/campaign"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

// changeDraft runs change on a draft and returns the campaign as it is stored afterwards.
// version is the campaign version the caller has seen; change must increase it by one.
// The result is read before the commit: a change that cannot be shown is not stored, and
// the result never contains a later change of someone else.
// change gets the stored rule, nil if there is none.
func changeDraft(ctx context.Context, pool *pgxpool.Pool, campaignID string, version int,
	change func(tx pgx.Tx, ruleJSON []byte) error) (campaign.Campaign, error) {
	var changed campaign.Campaign
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		ruleJSON, err := lockDraft(ctx, tx, campaignID, version)
		if err != nil {
			return err
		}
		if err := change(tx, ruleJSON); err != nil {
			return err
		}
		changed, err = readCampaign(ctx, tx, campaignID)
		return err
	})
	if err != nil {
		return campaign.Campaign{}, err
	}
	return changed, nil
}

// lockDraft keeps other changes of the campaign waiting until tx ends. It returns the stored rule, nil if there is none.
func lockDraft(ctx context.Context, tx pgx.Tx, campaignID string, version int) ([]byte, error) {
	var (
		stored   campaign.Campaign
		ruleJSON []byte
	)
	err := tx.QueryRow(ctx, "SELECT status, version, segment FROM campaigns WHERE id = $1 FOR UPDATE", campaignID).
		Scan(&stored.Status, &stored.Version, &ruleJSON)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, campaign.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lock campaign: %w", err)
	}
	return ruleJSON, stored.CheckEditable(version)
}

// readCampaign needs several queries, so tx must keep other changes of the campaign out:
// with the lock of lockDraft or with a snapshot.
func readCampaign(ctx context.Context, tx pgx.Tx, campaignID string) (campaign.Campaign, error) {
	var (
		found        campaign.Campaign
		ruleJSON     []byte
		matchedCount *int
		calculatedAt *time.Time
		audience     campaign.Audience
		smsBody      *string
		emailSubject *string
		emailBody    *string
	)
	err := tx.QueryRow(ctx, `
		SELECT c.id::text, c.version, c.status, c.brief, c.segment, c.channels, c.created_at,
		       c.audience_matched_count, c.audience_calculated_at, c.sms_body, c.email_subject, c.email_body,
		       (SELECT count(*) FROM campaign_audience a WHERE a.campaign_id = c.id AND a.channel = $2),
		       (SELECT count(*) FROM campaign_audience a WHERE a.campaign_id = c.id AND a.channel = $3)
		FROM campaigns c WHERE c.id = $1`, campaignID, delivery.ChannelSMS, delivery.ChannelEmail).
		Scan(&found.ID, &found.Version, &found.Status, &found.Brief, &ruleJSON, &found.Channels, &found.CreatedAt,
			&matchedCount, &calculatedAt, &smsBody, &emailSubject, &emailBody, &audience.SMS, &audience.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return campaign.Campaign{}, campaign.ErrNotFound
	}
	if err != nil {
		return campaign.Campaign{}, fmt.Errorf("read campaign: %w", err)
	}
	if ruleJSON != nil {
		rule, err := segment.RestoreRule(ruleJSON)
		if err != nil {
			return campaign.Campaign{}, fmt.Errorf("read campaign: %w", err)
		}
		found.Segment = &rule
	}
	// The schema guarantees that both are set or both are missing.
	if matchedCount != nil {
		audience.Matched, audience.CalculatedAt = *matchedCount, *calculatedAt
		found.Audience = &audience
	}
	// The texts are only written together, by SaveContent.
	if smsBody != nil && emailSubject != nil && emailBody != nil {
		restored := content.Restore(content.Texts{SMSBody: *smsBody, EmailSubject: *emailSubject, EmailBody: *emailBody})
		found.Content = &restored
	}
	if found.Content != nil && found.Audience != nil {
		if found.Recipients, err = readRecipients(ctx, tx, campaignID); err != nil {
			return campaign.Campaign{}, err
		}
	}
	return found, nil
}

// readRecipients returns everyone in the saved audience once, with the channels that reach them.
func readRecipients(ctx context.Context, tx pgx.Tx, campaignID string) ([]content.Recipient, error) {
	rows, _ := tx.Query(ctx, `
		SELECT u.id, u.first_name, u.last_name, u.city, array_agg(a.channel)
		FROM campaign_audience a JOIN users u ON u.id = a.user_id
		WHERE a.campaign_id = $1
		GROUP BY u.id ORDER BY u.id`, campaignID)
	recipients, err := pgx.CollectRows(rows, pgx.RowToStructByPos[content.Recipient])
	if err != nil {
		return nil, fmt.Errorf("read recipients: %w", err)
	}
	return recipients, nil
}
