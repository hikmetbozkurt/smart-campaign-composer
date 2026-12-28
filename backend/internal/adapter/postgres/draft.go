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

// statusExpression calculates the status of "campaigns c". Whether an approved campaign is still being sent
// is not stored, so it can never disagree with the deliveries.
const statusExpression = `
	CASE WHEN c.status <> 'approved' THEN c.status
	     WHEN EXISTS (SELECT FROM deliveries d WHERE d.campaign_id = c.id AND d.status IN ('queued', 'sending')) THEN 'sending'
	     ELSE 'completed' END`

// campaignRecords reads and changes whole campaigns for the stores.
type campaignRecords struct {
	pool *pgxpool.Pool
	// similarPeriod is how long after its approval a campaign causes a warning on the same draft.
	similarPeriod time.Duration
}

// changeDraft runs change on a draft and returns the campaign as it is stored afterwards.
// version is the campaign version the caller has seen; change must increase it by one.
// The result is read before the commit: a change that cannot be shown is not stored, and
// the result never contains a later change of someone else.
// change gets the stored rule, nil if there is none.
func (r campaignRecords) changeDraft(ctx context.Context, campaignID string, version int,
	change func(tx pgx.Tx, ruleJSON []byte) error) (campaign.Campaign, error) {
	var changed campaign.Campaign
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		ruleJSON, err := lockDraft(ctx, tx, campaignID, version)
		if err != nil {
			return err
		}
		if err := change(tx, ruleJSON); err != nil {
			return err
		}
		changed, err = r.readCampaign(ctx, tx, campaignID)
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
func (r campaignRecords) readCampaign(ctx context.Context, tx pgx.Tx, campaignID string) (campaign.Campaign, error) {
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
		WITH reached AS (
			SELECT channel FROM campaign_audience WHERE campaign_id = $1
			UNION ALL SELECT channel FROM deliveries WHERE campaign_id = $1
		)
		SELECT c.id::text, c.name, c.version, `+statusExpression+`, c.brief, c.segment, c.channels, c.created_at, c.approved_at,
		       c.audience_matched_count, c.audience_calculated_at, c.audience_removed_count, c.sms_body, c.email_subject, c.email_body,
		       (SELECT count(*) FROM reached WHERE channel = $2),
		       (SELECT count(*) FROM reached WHERE channel = $3)
		FROM campaigns c WHERE c.id = $1`, campaignID, delivery.ChannelSMS, delivery.ChannelEmail).
		Scan(&found.ID, &found.Name, &found.Version, &found.Status, &found.Brief, &ruleJSON, &found.Channels, &found.CreatedAt, &found.ApprovedAt,
			&matchedCount, &calculatedAt, &audience.RemovedAtApproval, &smsBody, &emailSubject, &emailBody, &audience.SMS, &audience.Email)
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
	if found.Audience != nil {
		readPeople := readRecipients
		if found.Status != campaign.StatusDraft {
			readPeople = readQueuedRecipients
		}
		if found.Recipients, err = readPeople(ctx, tx, campaignID); err != nil {
			return campaign.Campaign{}, err
		}
	}
	if found.Status == campaign.StatusDraft {
		if found.RecentSimilar, err = r.findRecentSimilar(ctx, tx, found); err != nil {
			return campaign.Campaign{}, err
		}
	}
	return found, nil
}

// findRecentSimilar returns the last campaign approved with the same rule and texts, nil if there is none.
func (r campaignRecords) findRecentSimilar(ctx context.Context, tx pgx.Tx, draft campaign.Campaign) (*campaign.SimilarCampaign, error) {
	fingerprint, err := draft.CalculateFingerprint()
	if err != nil || fingerprint == "" {
		return nil, err
	}
	rows, _ := tx.Query(ctx, `
		SELECT id::text, approved_at FROM campaigns
		WHERE fingerprint = $1 AND status = 'approved' AND approved_at > now() - $2::interval
		ORDER BY approved_at DESC LIMIT 1`, fingerprint, r.similarPeriod)
	similar, err := pgx.CollectExactlyOneRow(rows, pgx.RowToAddrOfStructByPos[campaign.SimilarCampaign])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find similar campaign: %w", err)
	}
	return similar, nil
}

// readRecipients returns everyone in the saved audience of a draft once, with the channels that reach them.
func readRecipients(ctx context.Context, tx pgx.Tx, campaignID string) ([]content.Recipient, error) {
	rows, _ := tx.Query(ctx, `
		SELECT u.id, u.first_name, u.last_name, u.city, array_agg(a.channel)
		FROM campaign_audience a JOIN users u ON u.id = a.user_id
		WHERE a.campaign_id = $1
		GROUP BY u.id ORDER BY u.id`, campaignID)
	recipients, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (content.Recipient, error) {
		var recipient content.Recipient
		err := row.Scan(&recipient.UserID, &recipient.FirstName, &recipient.LastName, &recipient.City, &recipient.Channels)
		return recipient, err
	})
	if err != nil {
		return nil, fmt.Errorf("read recipients: %w", err)
	}
	return recipients, nil
}

// readQueuedRecipients returns everyone with a delivery once, with the texts exactly as they are queued.
func readQueuedRecipients(ctx context.Context, tx pgx.Tx, campaignID string) ([]content.Recipient, error) {
	rows, _ := tx.Query(ctx, `
		SELECT u.id, u.first_name, u.last_name, u.city, array_agg(d.channel),
		       coalesce(max(d.body) FILTER (WHERE d.channel = $2), ''),
		       coalesce(max(d.subject) FILTER (WHERE d.channel = $3), ''),
		       coalesce(max(d.body) FILTER (WHERE d.channel = $3), '')
		FROM deliveries d JOIN users u ON u.id = d.user_id
		WHERE d.campaign_id = $1
		GROUP BY u.id ORDER BY u.id`, campaignID, delivery.ChannelSMS, delivery.ChannelEmail)
	recipients, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (content.Recipient, error) {
		recipient := content.Recipient{QueuedTexts: &content.Texts{}}
		texts := recipient.QueuedTexts
		err := row.Scan(&recipient.UserID, &recipient.FirstName, &recipient.LastName, &recipient.City, &recipient.Channels,
			&texts.SMSBody, &texts.EmailSubject, &texts.EmailBody)
		return recipient, err
	})
	if err != nil {
		return nil, fmt.Errorf("read queued recipients: %w", err)
	}
	return recipients, nil
}
