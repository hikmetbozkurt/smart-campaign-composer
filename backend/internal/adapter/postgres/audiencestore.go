package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/campaign"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

// AudienceStore selects the people of a segment and keeps them with the campaign.
type AudienceStore struct {
	campaignRecords
}

// NewAudienceStore creates an AudienceStore. See campaignRecords for similarPeriod.
func NewAudienceStore(pool *pgxpool.Pool, similarPeriod time.Duration) *AudienceStore {
	return &AudienceStore{campaignRecords{pool: pool, similarPeriod: similarPeriod}}
}

// SaveSegment stores the rule of a draft together with the people it selects at now.
// A rule that needs clarification is stored without an audience and gives no name. See changeDraft for version and result.
func (s *AudienceStore) SaveSegment(ctx context.Context, campaignID string, version int, rule segment.Rule, now time.Time) (campaign.Campaign, error) {
	saved, err := s.changeDraft(ctx, campaignID, version, func(tx pgx.Tx, _ []byte) error {
		if rule.Outcome() == segment.OutcomeNeedsClarification {
			return saveClarification(ctx, tx, campaignID, rule)
		}
		return replaceAudience(ctx, tx, campaignID, rule, now)
	})
	if err != nil {
		return campaign.Campaign{}, fmt.Errorf("save segment: %w", err)
	}
	return saved, nil
}

// RefreshAudience selects the people again with the stored rule and the data at now.
func (s *AudienceStore) RefreshAudience(ctx context.Context, campaignID string, version int, now time.Time) (campaign.Campaign, error) {
	refreshed, err := s.changeDraft(ctx, campaignID, version, func(tx pgx.Tx, ruleJSON []byte) error {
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
		return replaceAudience(ctx, tx, campaignID, rule, now)
	})
	if err != nil {
		return campaign.Campaign{}, fmt.Errorf("refresh audience: %w", err)
	}
	return refreshed, nil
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

// replaceAudience counts and saves in one statement, so the number always matches the saved people.
func replaceAudience(ctx context.Context, tx pgx.Tx, campaignID string, rule segment.Rule, now time.Time) error {
	arguments := queryArguments{campaignID}
	filter, err := buildSegmentFilter(rule, now, &arguments)
	if err != nil {
		return err
	}
	if err := deleteAudience(ctx, tx, campaignID); err != nil {
		return err
	}

	var matchedCount int
	err = tx.QueryRow(ctx, `
		WITH matched AS MATERIALIZED (
			SELECT u.id FROM users u WHERE `+filter+`
		), saved AS (
			INSERT INTO campaign_audience (campaign_id, channel, user_id)
			SELECT $1, c.channel, c.user_id
			FROM matched JOIN channel_consents c ON c.user_id = matched.id
			WHERE c.is_granted
		)
		SELECT count(*) FROM matched`, arguments...).Scan(&matchedCount)
	if err != nil {
		return fmt.Errorf("save audience: %w", err)
	}

	_, err = tx.Exec(ctx, `
		UPDATE campaigns
		SET segment = $2, audience_matched_count = $3, audience_calculated_at = $4,
		    name = coalesce(name, nullif($5, '')), version = version + 1
		WHERE id = $1`, campaignID, rule, matchedCount, now, rule.CampaignName())
	if err != nil {
		return fmt.Errorf("update campaign: %w", err)
	}
	return nil
}
