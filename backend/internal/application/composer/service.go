// Package composer turns a brief into a campaign draft that is ready for approval.
package composer

import (
	"context"
	"fmt"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/campaign"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

// CampaignStore keeps the campaigns and their briefs.
type CampaignStore interface {
	Create(ctx context.Context, brief string) (string, error)
	List(ctx context.Context) ([]campaign.Summary, error)
	Find(ctx context.Context, campaignID string) (campaign.Campaign, error)
	ChangeBrief(ctx context.Context, campaignID string, version int, brief string) error
}

// AudienceStore keeps the segment of a campaign together with the people it selects.
type AudienceStore interface {
	ListCities(ctx context.Context) ([]string, error)
	SaveSegment(ctx context.Context, campaignID string, version int, rule segment.Rule, now time.Time) (campaign.Audience, error)
	RefreshAudience(ctx context.Context, campaignID string, version int, now time.Time) (campaign.Audience, error)
}

// Service holds the steps of the marketer before approval. Every change takes the version the
// marketer has seen, and returns the campaign as it is stored afterwards.
type Service struct {
	campaigns CampaignStore
	audiences AudienceStore
	generator *SegmentGenerator
	readClock func() time.Time
}

// NewService creates a Service. readClock is time.Now in production.
func NewService(campaigns CampaignStore, audiences AudienceStore, generator *SegmentGenerator, readClock func() time.Time) *Service {
	return &Service{campaigns: campaigns, audiences: audiences, generator: generator, readClock: readClock}
}

// CreateCampaign starts a draft from a brief.
func (s *Service) CreateCampaign(ctx context.Context, briefText string) (campaign.Campaign, error) {
	brief, err := campaign.ParseBrief(briefText)
	if err != nil {
		return campaign.Campaign{}, err
	}
	campaignID, err := s.campaigns.Create(ctx, brief)
	if err != nil {
		return campaign.Campaign{}, err
	}
	return s.campaigns.Find(ctx, campaignID)
}

// ListCampaigns returns every campaign, the newest first.
func (s *Service) ListCampaigns(ctx context.Context) ([]campaign.Summary, error) {
	return s.campaigns.List(ctx)
}

// FindCampaign returns one campaign.
func (s *Service) FindCampaign(ctx context.Context, campaignID string) (campaign.Campaign, error) {
	return s.campaigns.Find(ctx, campaignID)
}

// ChangeBrief replaces the brief. The old segment no longer belongs to it and is removed.
func (s *Service) ChangeBrief(ctx context.Context, campaignID string, version int, briefText string) (campaign.Campaign, error) {
	brief, err := campaign.ParseBrief(briefText)
	if err != nil {
		return campaign.Campaign{}, err
	}
	if err := s.campaigns.ChangeBrief(ctx, campaignID, version, brief); err != nil {
		return campaign.Campaign{}, err
	}
	return s.campaigns.Find(ctx, campaignID)
}

// GenerateSegment asks the LLM for a rule and stores it with its audience.
// When the LLM fails, the previous segment stays.
func (s *Service) GenerateSegment(ctx context.Context, campaignID string, version int) (campaign.Campaign, error) {
	draft, err := s.findEditable(ctx, campaignID, version)
	if err != nil {
		return campaign.Campaign{}, err
	}
	cities, err := s.audiences.ListCities(ctx)
	if err != nil {
		return campaign.Campaign{}, err
	}
	rule, err := s.generator.Generate(ctx, draft.Brief, cities)
	if err != nil {
		return campaign.Campaign{}, fmt.Errorf("generate segment: %w", err)
	}
	return s.saveSegment(ctx, campaignID, version, rule)
}

// ChangeSegment changes the values of conditions and removes the conditions that are not given.
func (s *Service) ChangeSegment(ctx context.Context, campaignID string, version int, conditions []segment.Condition) (campaign.Campaign, error) {
	draft, err := s.findEditable(ctx, campaignID, version)
	if err != nil {
		return campaign.Campaign{}, err
	}
	if draft.Segment == nil || draft.Segment.Outcome() == segment.OutcomeNeedsClarification {
		return campaign.Campaign{}, campaign.ErrSegmentMissing
	}
	cities, err := s.audiences.ListCities(ctx)
	if err != nil {
		return campaign.Campaign{}, err
	}
	rule, err := draft.Segment.ChangeConditions(conditions, cities)
	if err != nil {
		return campaign.Campaign{}, err
	}
	return s.saveSegment(ctx, campaignID, version, rule)
}

// RefreshAudience selects the people again with the stored rule and current data.
func (s *Service) RefreshAudience(ctx context.Context, campaignID string, version int) (campaign.Campaign, error) {
	if _, err := s.audiences.RefreshAudience(ctx, campaignID, version, s.readClock()); err != nil {
		return campaign.Campaign{}, err
	}
	return s.campaigns.Find(ctx, campaignID)
}

// findEditable fails early, before a slow LLM request. The store checks the version again while saving.
func (s *Service) findEditable(ctx context.Context, campaignID string, version int) (campaign.Campaign, error) {
	draft, err := s.campaigns.Find(ctx, campaignID)
	if err != nil {
		return campaign.Campaign{}, err
	}
	return draft, draft.CheckEditable(version)
}

func (s *Service) saveSegment(ctx context.Context, campaignID string, version int, rule segment.Rule) (campaign.Campaign, error) {
	if _, err := s.audiences.SaveSegment(ctx, campaignID, version, rule, s.readClock()); err != nil {
		return campaign.Campaign{}, err
	}
	return s.campaigns.Find(ctx, campaignID)
}
