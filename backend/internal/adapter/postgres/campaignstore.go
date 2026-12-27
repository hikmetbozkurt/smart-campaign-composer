package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/campaign"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
)

// CampaignStore keeps the campaigns with their briefs, texts and channels.
type CampaignStore struct {
	pool *pgxpool.Pool
}

// NewCampaignStore creates a CampaignStore.
func NewCampaignStore(pool *pgxpool.Pool) *CampaignStore {
	return &CampaignStore{pool: pool}
}

// Create stores a new draft and returns it.
func (s *CampaignStore) Create(ctx context.Context, brief string) (campaign.Campaign, error) {
	var created campaign.Campaign
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var campaignID string
		err := tx.QueryRow(ctx, "INSERT INTO campaigns (brief) VALUES ($1) RETURNING id::text", brief).Scan(&campaignID)
		if err != nil {
			return err
		}
		created, err = readCampaign(ctx, tx, campaignID)
		return err
	})
	if err != nil {
		return campaign.Campaign{}, fmt.Errorf("create campaign: %w", err)
	}
	return created, nil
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
	var found campaign.Campaign
	snapshot := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	err := pgx.BeginTxFunc(ctx, s.pool, snapshot, func(tx pgx.Tx) error {
		var err error
		found, err = readCampaign(ctx, tx, campaignID)
		return err
	})
	if err != nil {
		return campaign.Campaign{}, fmt.Errorf("find campaign: %w", err)
	}
	return found, nil
}

// ChangeBrief replaces the brief of a draft and removes everything that was made from the old one.
// See changeDraft for version and result.
func (s *CampaignStore) ChangeBrief(ctx context.Context, campaignID string, version int, brief string) (campaign.Campaign, error) {
	changed, err := changeDraft(ctx, s.pool, campaignID, version, func(tx pgx.Tx, _ []byte) error {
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
		return campaign.Campaign{}, fmt.Errorf("change brief: %w", err)
	}
	return changed, nil
}

// SaveContent replaces the texts of a draft. See changeDraft for version and result.
func (s *CampaignStore) SaveContent(ctx context.Context, campaignID string, version int, texts content.Texts) (campaign.Campaign, error) {
	saved, err := changeDraft(ctx, s.pool, campaignID, version, func(tx pgx.Tx, _ []byte) error {
		_, err := tx.Exec(ctx, `
			UPDATE campaigns SET sms_body = $2, email_subject = $3, email_body = $4, version = version + 1
			WHERE id = $1`, campaignID, texts.SMSBody, texts.EmailSubject, texts.EmailBody)
		return err
	})
	if err != nil {
		return campaign.Campaign{}, fmt.Errorf("save content: %w", err)
	}
	return saved, nil
}

// ChangeChannels replaces the open channels of a draft. See changeDraft for version and result.
func (s *CampaignStore) ChangeChannels(ctx context.Context, campaignID string, version int, channels []delivery.Channel) (campaign.Campaign, error) {
	changed, err := changeDraft(ctx, s.pool, campaignID, version, func(tx pgx.Tx, _ []byte) error {
		_, err := tx.Exec(ctx, "UPDATE campaigns SET channels = $2, version = version + 1 WHERE id = $1", campaignID, channels)
		return err
	})
	if err != nil {
		return campaign.Campaign{}, fmt.Errorf("change channels: %w", err)
	}
	return changed, nil
}
