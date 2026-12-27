package campaign

import (
	"slices"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

// ApprovalBlocker is a reason why a draft cannot be approved yet. Values match the API.
type ApprovalBlocker string

const (
	BlockerSegmentMissing      ApprovalBlocker = "segmentMissing"
	BlockerClarificationNeeded ApprovalBlocker = "clarificationNeeded"
	BlockerAudienceEmpty       ApprovalBlocker = "audienceEmpty"
	BlockerContentMissing      ApprovalBlocker = "contentMissing"
	BlockerLimitExceeded       ApprovalBlocker = "limitExceeded"
)

// FindApprovalBlockers returns every reason at once. The approval is open when there is none.
func (c Campaign) FindApprovalBlockers() []ApprovalBlocker {
	blockers := []ApprovalBlocker{}
	switch {
	case c.Segment == nil:
		blockers = append(blockers, BlockerSegmentMissing)
	case c.Segment.Outcome() == segment.OutcomeNeedsClarification:
		blockers = append(blockers, BlockerClarificationNeeded)
	case !c.hasReachableAudience():
		blockers = append(blockers, BlockerAudienceEmpty)
	}
	if c.Content == nil {
		blockers = append(blockers, BlockerContentMissing)
	}
	if report := c.CheckLimits(); report != nil && report.IsExceeded() {
		blockers = append(blockers, BlockerLimitExceeded)
	}
	return blockers
}

// CheckLimits returns nil until there is both a content and an audience.
func (c Campaign) CheckLimits() *content.LimitReport {
	if c.Content == nil || c.Audience == nil {
		return nil
	}
	report := c.Content.CheckLimits(c.Channels, c.Recipients)
	return &report
}

// FindWarnings returns what the marketer should look at before the approval.
func (c Campaign) FindWarnings() []content.Warning {
	if c.Content == nil {
		return []content.Warning{}
	}
	return c.Content.FindWarnings(c.Brief, c.Channels)
}

// hasReachableAudience needs one open channel with people: the other one may be empty.
func (c Campaign) hasReachableAudience() bool {
	return c.Audience != nil &&
		(c.Audience.SMS > 0 && slices.Contains(c.Channels, delivery.ChannelSMS) ||
			c.Audience.Email > 0 && slices.Contains(c.Channels, delivery.ChannelEmail))
}
