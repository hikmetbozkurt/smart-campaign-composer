// Package composer turns a brief into a campaign draft that is ready for approval.
package composer

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/campaign"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

// maxPreviews is how many people the marketer sees the personalized texts of.
const maxPreviews = 5

// CampaignStore keeps the campaigns with their briefs, texts and channels.
// A change is stored together with the campaign it returns, or not at all.
type CampaignStore interface {
	Create(ctx context.Context, brief string) (campaign.Campaign, error)
	List(ctx context.Context) ([]campaign.Summary, error)
	Find(ctx context.Context, campaignID string) (campaign.Campaign, error)
	ChangeBrief(ctx context.Context, campaignID string, version int, brief string) (campaign.Campaign, error)
	ChangeName(ctx context.Context, campaignID string, version int, name string) (campaign.Campaign, error)
	SaveContent(ctx context.Context, campaignID string, version int, texts content.Texts) (campaign.Campaign, error)
	ChangeChannels(ctx context.Context, campaignID string, version int, channels []delivery.Channel) (campaign.Campaign, error)
	// Approve queues every message in the same step. Repeating it returns the approved campaign.
	// It reads the clock after it has waited for other changes, so that it sees everything until then.
	Approve(ctx context.Context, campaignID string, version int, readClock func() time.Time) (campaign.Campaign, error)
}

// AudienceStore keeps the segment of a campaign together with the people it selects.
// Its changes work like those of CampaignStore.
type AudienceStore interface {
	ListCities(ctx context.Context) ([]string, error)
	// SaveSegment also gives the campaign the name that the rule suggests, unless it already has one.
	SaveSegment(ctx context.Context, campaignID string, version int, rule segment.Rule, now time.Time) (campaign.Campaign, error)
	RefreshAudience(ctx context.Context, campaignID string, version int, now time.Time) (campaign.Campaign, error)
}

// Service holds the steps of the marketer up to the approval. Every change takes the version the
// marketer has seen, and returns the campaign as it is stored afterwards.
type Service struct {
	campaigns        CampaignStore
	audiences        AudienceStore
	segmentGenerator *SegmentGenerator
	contentGenerator *ContentGenerator
	readClock        func() time.Time
}

// NewService creates a Service. readClock is time.Now in production.
func NewService(campaigns CampaignStore, audiences AudienceStore, segmentGenerator *SegmentGenerator,
	contentGenerator *ContentGenerator, readClock func() time.Time) *Service {
	return &Service{campaigns: campaigns, audiences: audiences, segmentGenerator: segmentGenerator,
		contentGenerator: contentGenerator, readClock: readClock}
}

// CreateCampaign starts a draft from a brief.
func (s *Service) CreateCampaign(ctx context.Context, briefText string) (campaign.Campaign, error) {
	brief, err := campaign.ParseBrief(briefText)
	if err != nil {
		return campaign.Campaign{}, err
	}
	return s.campaigns.Create(ctx, brief)
}

// ListCities returns the only cities that a condition can have.
func (s *Service) ListCities(ctx context.Context) ([]string, error) {
	return s.audiences.ListCities(ctx)
}

// ListCampaigns returns every campaign, the newest first.
func (s *Service) ListCampaigns(ctx context.Context) ([]campaign.Summary, error) {
	return s.campaigns.List(ctx)
}

// FindCampaign returns one campaign.
func (s *Service) FindCampaign(ctx context.Context, campaignID string) (campaign.Campaign, error) {
	return s.campaigns.Find(ctx, campaignID)
}

// ChangeName replaces the name that the LLM has suggested.
func (s *Service) ChangeName(ctx context.Context, campaignID string, version int, nameText string) (campaign.Campaign, error) {
	name, isValid := segment.ParseName(nameText)
	if !isValid {
		return campaign.Campaign{}, campaign.ErrNameInvalid
	}
	return s.campaigns.ChangeName(ctx, campaignID, version, name)
}

// ChangeBrief replaces the brief. The old name, segment and content no longer belong to it and are removed.
func (s *Service) ChangeBrief(ctx context.Context, campaignID string, version int, briefText string) (campaign.Campaign, error) {
	brief, err := campaign.ParseBrief(briefText)
	if err != nil {
		return campaign.Campaign{}, err
	}
	return s.campaigns.ChangeBrief(ctx, campaignID, version, brief)
}

// GenerateSegment asks the LLM for a rule and stores it with its audience.
// A brief that already has a segment gets a new answer. When the LLM fails, the previous segment stays.
func (s *Service) GenerateSegment(ctx context.Context, campaignID string, version int) (campaign.Campaign, error) {
	draft, err := s.findEditable(ctx, campaignID, version)
	if err != nil {
		return campaign.Campaign{}, err
	}
	cities, err := s.audiences.ListCities(ctx)
	if err != nil {
		return campaign.Campaign{}, err
	}
	rule, err := s.segmentGenerator.Generate(ctx, SegmentRequest{Brief: draft.Brief, Cities: cities}, draft.Segment != nil)
	if err != nil {
		return campaign.Campaign{}, fmt.Errorf("generate segment: %w", err)
	}
	return s.audiences.SaveSegment(ctx, campaignID, version, rule, s.readClock())
}

// ChangeSegment changes the values of conditions and removes the conditions that are not given.
func (s *Service) ChangeSegment(ctx context.Context, campaignID string, version int, conditions []segment.Condition) (campaign.Campaign, error) {
	draft, err := s.findEditable(ctx, campaignID, version)
	if err != nil {
		return campaign.Campaign{}, err
	}
	if err := draft.CheckSegmentReady(); err != nil {
		return campaign.Campaign{}, err
	}
	cities, err := s.audiences.ListCities(ctx)
	if err != nil {
		return campaign.Campaign{}, err
	}
	rule, err := draft.Segment.ChangeConditions(conditions, cities)
	if err != nil {
		return campaign.Campaign{}, err
	}
	return s.audiences.SaveSegment(ctx, campaignID, version, rule, s.readClock())
}

// RefreshAudience selects the people again with the stored rule and current data.
func (s *Service) RefreshAudience(ctx context.Context, campaignID string, version int) (campaign.Campaign, error) {
	return s.audiences.RefreshAudience(ctx, campaignID, version, s.readClock())
}

// GenerateContent asks the LLM for the texts and stores them. The listener follows the writing.
// A campaign that already has texts gets a new answer. When the LLM fails or ctx is cancelled, the previous content stays.
func (s *Service) GenerateContent(ctx context.Context, campaignID string, version int, listener ContentListener) (campaign.Campaign, error) {
	draft, err := s.findEditable(ctx, campaignID, version)
	if err != nil {
		return campaign.Campaign{}, err
	}
	if err := draft.CheckSegmentReady(); err != nil {
		return campaign.Campaign{}, err
	}
	request := ContentRequest{Brief: draft.Brief, Segment: *draft.Segment, Variables: content.MeasureVariables(draft.Recipients)}
	generated, err := s.contentGenerator.Generate(ctx, request, draft.Content != nil, listener)
	if err != nil {
		return campaign.Campaign{}, fmt.Errorf("generate content: %w", err)
	}
	return s.campaigns.SaveContent(ctx, campaignID, version, generated.Texts())
}

// ChangeContent stores the texts of the marketer. Texts over a limit are stored too: they block the approval.
func (s *Service) ChangeContent(ctx context.Context, campaignID string, version int, texts content.Texts) (campaign.Campaign, error) {
	changed, err := content.New(texts)
	if err != nil {
		return campaign.Campaign{}, err
	}
	return s.campaigns.SaveContent(ctx, campaignID, version, changed.Texts())
}

// ChangeChannels replaces the open channels.
func (s *Service) ChangeChannels(ctx context.Context, campaignID string, version int, selection []delivery.Channel) (campaign.Campaign, error) {
	channels, err := delivery.ParseChannels(selection)
	if err != nil {
		return campaign.Campaign{}, err
	}
	return s.campaigns.ChangeChannels(ctx, campaignID, version, channels)
}

// ApproveCampaign freezes the recipients and their texts and puts the messages into the queue.
// People who no longer match the rule or withdrew their consent are left out; nobody is added.
func (s *Service) ApproveCampaign(ctx context.Context, campaignID string, version int) (campaign.Campaign, error) {
	return s.campaigns.Approve(ctx, campaignID, version, s.readClock)
}

// Preview is what one person would receive. Channels has only the open channels that reach this person.
type Preview struct {
	Recipient content.Recipient
	Texts     content.Texts
	Channels  []delivery.Channel
}

// ListPreviews personalizes the texts for a few people. It is empty while there is no content or audience.
func (s *Service) ListPreviews(ctx context.Context, campaignID string) ([]Preview, error) {
	found, err := s.campaigns.Find(ctx, campaignID)
	if err != nil || found.Content == nil {
		return nil, err
	}
	var previews []Preview
	for _, recipient := range found.Recipients {
		if channels := found.FindOpenChannels(recipient); len(channels) > 0 {
			previews = append(previews, Preview{Recipient: recipient, Channels: channels})
		}
	}
	// People with every channel come first, so that both texts are visible.
	slices.SortStableFunc(previews, func(a, b Preview) int { return len(b.Channels) - len(a.Channels) })
	previews = previews[:min(len(previews), maxPreviews)]
	for i := range previews {
		previews[i].Texts = found.Content.Personalize(previews[i].Recipient)
	}
	return previews, nil
}

// findEditable fails early, before a slow LLM request. The store checks the version again while saving.
func (s *Service) findEditable(ctx context.Context, campaignID string, version int) (campaign.Campaign, error) {
	draft, err := s.campaigns.Find(ctx, campaignID)
	if err != nil {
		return campaign.Campaign{}, err
	}
	return draft, draft.CheckEditable(version)
}
