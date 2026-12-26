package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/campaign"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

// AudienceStore selects the people of a segment and keeps them with the campaign.
type AudienceStore struct {
	pool *pgxpool.Pool
}

// NewAudienceStore creates an AudienceStore.
func NewAudienceStore(pool *pgxpool.Pool) *AudienceStore {
	return &AudienceStore{pool: pool}
}

// SaveSegment stores the rule of a draft together with the people it selects at now.
// version is the campaign version the caller has seen; success increases it by one.
// A rule that needs clarification is stored without an audience.
func (s *AudienceStore) SaveSegment(ctx context.Context, campaignID string, version int, rule segment.Rule, now time.Time) (campaign.Audience, error) {
	var audience campaign.Audience
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := lockDraft(ctx, tx, campaignID, version); err != nil {
			return err
		}
		if rule.Outcome() == segment.OutcomeNeedsClarification {
			return saveClarification(ctx, tx, campaignID, rule)
		}
		var err error
		audience, err = replaceAudience(ctx, tx, campaignID, rule, now)
		return err
	})
	if err != nil {
		return campaign.Audience{}, fmt.Errorf("save segment: %w", err)
	}
	return audience, nil
}

// RefreshAudience selects the people again with the stored rule and the data at now.
// It checks and increases the version like SaveSegment.
func (s *AudienceStore) RefreshAudience(ctx context.Context, campaignID string, version int, now time.Time) (campaign.Audience, error) {
	var audience campaign.Audience
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		ruleJSON, err := lockDraft(ctx, tx, campaignID, version)
		if err != nil {
			return err
		}
		if ruleJSON == nil {
			return campaign.ErrSegmentMissing
		}
		rule, err := segment.RestoreRule(ruleJSON)
		if err != nil {
			return err
		}
		if rule.Outcome() == segment.OutcomeNeedsClarification {
			return campaign.ErrSegmentMissing
		}
		audience, err = replaceAudience(ctx, tx, campaignID, rule, now)
		return err
	})
	if err != nil {
		return campaign.Audience{}, fmt.Errorf("refresh audience: %w", err)
	}
	return audience, nil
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

// ListCities returns every city that has a customer. Only these can be part of a rule.
func (s *AudienceStore) ListCities(ctx context.Context) ([]string, error) {
	rows, _ := s.pool.Query(ctx, "SELECT DISTINCT city FROM users ORDER BY city")
	cities, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, fmt.Errorf("list cities: %w", err)
	}
	return cities, nil
}

func deleteAudience(ctx context.Context, tx pgx.Tx, campaignID string) error {
	if _, err := tx.Exec(ctx, "DELETE FROM campaign_audience WHERE campaign_id = $1", campaignID); err != nil {
		return fmt.Errorf("remove old audience: %w", err)
	}
	return nil
}

func saveClarification(ctx context.Context, tx pgx.Tx, campaignID string, rule segment.Rule) error {
	if err := deleteAudience(ctx, tx, campaignID); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `
		UPDATE campaigns
		SET segment = $2, audience_matched_count = NULL, audience_calculated_at = NULL, version = version + 1
		WHERE id = $1`, campaignID, rule)
	if err != nil {
		return fmt.Errorf("update campaign: %w", err)
	}
	return nil
}

// replaceAudience counts and saves in one statement, so the numbers always match the saved people.
func replaceAudience(ctx context.Context, tx pgx.Tx, campaignID string, rule segment.Rule, now time.Time) (campaign.Audience, error) {
	arguments := queryArguments{campaignID, delivery.ChannelSMS, delivery.ChannelEmail}
	filter, err := buildSegmentFilter(rule, now, &arguments)
	if err != nil {
		return campaign.Audience{}, err
	}
	if err := deleteAudience(ctx, tx, campaignID); err != nil {
		return campaign.Audience{}, err
	}

	audience := campaign.Audience{CalculatedAt: now}
	err = tx.QueryRow(ctx, `
		WITH matched AS MATERIALIZED (
			SELECT u.id FROM users u WHERE `+filter+`
		), saved AS (
			INSERT INTO campaign_audience (campaign_id, channel, user_id)
			SELECT $1, c.channel, c.user_id
			FROM matched JOIN channel_consents c ON c.user_id = matched.id
			WHERE c.is_granted
			RETURNING channel
		)
		SELECT (SELECT count(*) FROM matched),
		       count(*) FILTER (WHERE channel = $2),
		       count(*) FILTER (WHERE channel = $3)
		FROM saved`, arguments...).Scan(&audience.Matched, &audience.SMS, &audience.Email)
	if err != nil {
		return campaign.Audience{}, fmt.Errorf("save audience: %w", err)
	}

	_, err = tx.Exec(ctx, `
		UPDATE campaigns
		SET segment = $2, audience_matched_count = $3, audience_calculated_at = $4, version = version + 1
		WHERE id = $1`, campaignID, rule, audience.Matched, now)
	if err != nil {
		return campaign.Audience{}, fmt.Errorf("update campaign: %w", err)
	}
	return audience, nil
}
