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

// CampaignStore keeps the campaigns and their briefs.
type CampaignStore struct {
	pool *pgxpool.Pool
}

// NewCampaignStore creates a CampaignStore.
func NewCampaignStore(pool *pgxpool.Pool) *CampaignStore {
	return &CampaignStore{pool: pool}
}

// Create stores a new draft and returns its id.
func (s *CampaignStore) Create(ctx context.Context, brief string) (string, error) {
	var campaignID string
	err := s.pool.QueryRow(ctx, "INSERT INTO campaigns (brief) VALUES ($1) RETURNING id::text", brief).Scan(&campaignID)
	if err != nil {
		return "", fmt.Errorf("create campaign: %w", err)
	}
	return campaignID, nil
}

// List returns every campaign, the newest first.
func (s *CampaignStore) List(ctx context.Context) ([]campaign.Summary, error) {
	rows, _ := s.pool.Query(ctx, "SELECT id::text, status, brief, created_at FROM campaigns ORDER BY created_at DESC, id DESC")
	summaries, err := pgx.CollectRows(rows, pgx.RowToStructByPos[campaign.Summary])
	if err != nil {
		return nil, fmt.Errorf("list campaigns: %w", err)
	}
	return summaries, nil
}

// Find returns one campaign, or campaign.ErrNotFound.
func (s *CampaignStore) Find(ctx context.Context, campaignID string) (campaign.Campaign, error) {
	var (
		found        campaign.Campaign
		ruleJSON     []byte
		matchedCount *int
		calculatedAt *time.Time
		audience     campaign.Audience
	)
	err := s.pool.QueryRow(ctx, `
		SELECT c.id::text, c.version, c.status, c.brief, c.segment, c.channels, c.created_at,
		       c.audience_matched_count, c.audience_calculated_at,
		       (SELECT count(*) FROM campaign_audience a WHERE a.campaign_id = c.id AND a.channel = $2),
		       (SELECT count(*) FROM campaign_audience a WHERE a.campaign_id = c.id AND a.channel = $3)
		FROM campaigns c WHERE c.id = $1`, campaignID, delivery.ChannelSMS, delivery.ChannelEmail).
		Scan(&found.ID, &found.Version, &found.Status, &found.Brief, &ruleJSON, &found.Channels, &found.CreatedAt,
			&matchedCount, &calculatedAt, &audience.SMS, &audience.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return campaign.Campaign{}, campaign.ErrNotFound
	}
	if err != nil {
		return campaign.Campaign{}, fmt.Errorf("find campaign: %w", err)
	}
	if ruleJSON != nil {
		rule, err := segment.RestoreRule(ruleJSON)
		if err != nil {
			return campaign.Campaign{}, fmt.Errorf("find campaign: %w", err)
		}
		found.Segment = &rule
	}
	// The schema guarantees that both are set or both are missing.
	if matchedCount != nil {
		audience.Matched, audience.CalculatedAt = *matchedCount, *calculatedAt
		found.Audience = &audience
	}
	return found, nil
}

// ChangeBrief replaces the brief of a draft and removes everything that was made from the old one.
// It checks and increases the version like AudienceStore.SaveSegment.
func (s *CampaignStore) ChangeBrief(ctx context.Context, campaignID string, version int, brief string) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := lockDraft(ctx, tx, campaignID, version); err != nil {
			return err
		}
		if err := deleteAudience(ctx, tx, campaignID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE campaigns
			SET brief = $2, segment = NULL, audience_matched_count = NULL, audience_calculated_at = NULL,
			    sms_body = NULL, email_subject = NULL, email_body = NULL, version = version + 1
			WHERE id = $1`, campaignID, brief)
		return err
	})
	if err != nil {
		return fmt.Errorf("change brief: %w", err)
	}
	return nil
}
