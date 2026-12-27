package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/campaign"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

// Approve closes a draft and queues all of its messages, or changes nothing.
// The lock on the campaign makes simultaneous approvals wait: they find the finished one and return it.
func (s *CampaignStore) Approve(ctx context.Context, campaignID string, version int, readClock func() time.Time) (campaign.Campaign, error) {
	var approved campaign.Campaign
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		ruleJSON, err := lockDraft(ctx, tx, campaignID, version)
		if errors.Is(err, campaign.ErrNotEditable) {
			if approved, err = s.readCampaign(ctx, tx, campaignID); err != nil {
				return err
			}
			return approved.CheckRepeatedApproval(version)
		}
		if err != nil {
			return err
		}
		// Not earlier: a purchase made while this approval waited for the lock must count.
		if err := s.approveDraft(ctx, tx, campaignID, ruleJSON, readClock()); err != nil {
			return err
		}
		approved, err = s.readCampaign(ctx, tx, campaignID)
		return err
	})
	if err != nil {
		return campaign.Campaign{}, fmt.Errorf("approve campaign: %w", err)
	}
	return approved, nil
}

// approveDraft checks the blockers after the audience was narrowed, so they describe what would really be sent.
func (s *CampaignStore) approveDraft(ctx context.Context, tx pgx.Tx, campaignID string, ruleJSON []byte, now time.Time) error {
	removedCount, err := narrowAudience(ctx, tx, campaignID, ruleJSON, now)
	if err != nil {
		return err
	}
	draft, err := s.readCampaign(ctx, tx, campaignID)
	if err != nil {
		return err
	}
	if err := draft.CheckApprovable(); err != nil {
		return err
	}
	fingerprint, err := draft.CalculateFingerprint()
	if err != nil {
		return err
	}
	if err := insertDeliveries(ctx, tx, campaignID, draft.CreateMessages()); err != nil {
		return err
	}
	if err := deleteAudience(ctx, tx, campaignID); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		UPDATE campaigns SET status = 'approved', approved_at = now(), fingerprint = $2, audience_removed_count = $3
		WHERE id = $1`, campaignID, fingerprint, removedCount)
	if err != nil {
		return fmt.Errorf("update campaign: %w", err)
	}
	return nil
}

// narrowAudience removes the saved people who no longer match the rule or withdrew their consent. It adds nobody.
// The result counts the people who lost a message on an open channel.
func narrowAudience(ctx context.Context, tx pgx.Tx, campaignID string, ruleJSON []byte, now time.Time) (int, error) {
	if ruleJSON == nil {
		return 0, nil
	}
	rule, err := segment.RestoreRule(ruleJSON)
	if err != nil {
		return 0, err
	}
	if rule.Outcome() == segment.OutcomeNeedsClarification {
		return 0, nil
	}
	arguments := queryArguments{campaignID}
	filter, err := buildSegmentFilter(rule, now, &arguments)
	if err != nil {
		return 0, err
	}
	var removedCount int
	err = tx.QueryRow(ctx, `
		WITH matched AS MATERIALIZED (
			SELECT u.id FROM users u WHERE `+filter+`
		), removed AS (
			DELETE FROM campaign_audience a
			WHERE a.campaign_id = $1 AND NOT EXISTS (
				SELECT FROM matched JOIN channel_consents c ON c.user_id = matched.id
				WHERE matched.id = a.user_id AND c.channel = a.channel AND c.is_granted)
			RETURNING a.user_id, a.channel
		)
		SELECT count(DISTINCT removed.user_id)
		FROM removed JOIN campaigns ON campaigns.id = $1 AND removed.channel = ANY (campaigns.channels)`,
		arguments...).Scan(&removedCount)
	if err != nil {
		return 0, fmt.Errorf("narrow audience: %w", err)
	}
	return removedCount, nil
}

// insertDeliveries queues the messages together with the current address of every person.
func insertDeliveries(ctx context.Context, tx pgx.Tx, campaignID string, messages []delivery.Message) error {
	var (
		userIDs  = make([]int64, len(messages))
		channels = make([]delivery.Channel, len(messages))
		subjects = make([]string, len(messages))
		bodies   = make([]string, len(messages))
	)
	for i, message := range messages {
		userIDs[i], channels[i], subjects[i], bodies[i] = message.UserID, message.Channel, message.Subject, message.Body
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO deliveries (campaign_id, user_id, channel, recipient_address, subject, body)
		SELECT $1, u.id, m.channel, CASE m.channel WHEN 'sms' THEN u.phone WHEN 'email' THEN u.email END,
		       nullif(m.subject, ''), m.body
		FROM unnest($2::bigint[], $3::text[], $4::text[], $5::text[]) AS m (user_id, channel, subject, body)
		JOIN users u ON u.id = m.user_id`, campaignID, userIDs, channels, subjects, bodies)
	if err != nil {
		return fmt.Errorf("insert deliveries: %w", err)
	}
	return nil
}
