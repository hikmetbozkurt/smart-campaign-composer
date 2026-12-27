package campaign

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"time"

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

// ApprovalBlockedError tells why an approval was rejected.
type ApprovalBlockedError struct {
	Blockers    []ApprovalBlocker
	LimitReport *content.LimitReport
}

func (e *ApprovalBlockedError) Error() string {
	return fmt.Sprintf("campaign approval is blocked: %v", e.Blockers)
}

// CheckApprovable returns an ApprovalBlockedError while there is a blocker.
func (c Campaign) CheckApprovable() error {
	if blockers := c.FindApprovalBlockers(); len(blockers) > 0 {
		return &ApprovalBlockedError{Blockers: blockers, LimitReport: c.CheckLimits()}
	}
	return nil
}

// CheckRepeatedApproval tells whether a campaign that is no draft was approved with this version.
// Repeating such an approval is not an error: the first answer may have been lost.
func (c Campaign) CheckRepeatedApproval(version int) error {
	if c.Status == StatusCancelled {
		return ErrNotEditable
	}
	if c.Version != version {
		return ErrVersionConflict
	}
	return nil
}

// CreateMessages writes the final text for every recipient on every open channel. It needs an approvable campaign.
func (c Campaign) CreateMessages() []delivery.Message {
	var messages []delivery.Message
	for _, recipient := range c.Recipients {
		texts := c.Content.Personalize(recipient)
		for _, channel := range c.FindOpenChannels(recipient) {
			message := delivery.Message{UserID: recipient.UserID, Channel: channel, Body: texts.SMSBody}
			if channel == delivery.ChannelEmail {
				message.Subject, message.Body = texts.EmailSubject, texts.EmailBody
			}
			messages = append(messages, message)
		}
	}
	return messages
}

// FindOpenChannels returns the open channels that reach this person.
func (c Campaign) FindOpenChannels(recipient content.Recipient) []delivery.Channel {
	isClosed := func(channel delivery.Channel) bool { return !slices.Contains(c.Channels, channel) }
	return slices.DeleteFunc(slices.Clone(recipient.Channels), isClosed)
}

// CalculateFingerprint is equal for two campaigns that select people by the same rule and send them the same texts.
// It is empty while the rule or the texts are missing.
func (c Campaign) CalculateFingerprint() (string, error) {
	if c.CheckSegmentReady() != nil || c.Content == nil {
		return "", nil
	}
	ruleKey, err := c.Segment.BuildComparisonKey()
	if err != nil {
		return "", err
	}
	texts := c.Content.Texts()
	if !slices.Contains(c.Channels, delivery.ChannelSMS) {
		texts.SMSBody = ""
	}
	if !slices.Contains(c.Channels, delivery.ChannelEmail) {
		texts.EmailSubject, texts.EmailBody = "", ""
	}
	textsJSON, err := json.Marshal(texts)
	if err != nil {
		return "", fmt.Errorf("calculate fingerprint: %w", err)
	}
	hash := sha256.Sum256([]byte(ruleKey + string(textsJSON)))
	return hex.EncodeToString(hash[:]), nil
}

// WarningRecentSimilarCampaign means that the same campaign was approved a short time ago.
const WarningRecentSimilarCampaign content.WarningCode = "recentSimilarCampaign"

// Warning is a content warning, or names a similar campaign.
type Warning struct {
	content.Warning
	CampaignID string     `json:"campaignId,omitempty"`
	ApprovedAt *time.Time `json:"approvedAt,omitempty"`
}

// FindWarnings returns what the marketer should look at before the approval.
func (c Campaign) FindWarnings() []Warning {
	warnings := []Warning{}
	if similar := c.RecentSimilar; similar != nil {
		warnings = append(warnings, Warning{
			Warning:    content.Warning{Code: WarningRecentSimilarCampaign},
			CampaignID: similar.ID, ApprovedAt: new(similar.ApprovedAt.UTC()),
		})
	}
	if c.Content == nil {
		return warnings
	}
	for _, warning := range c.Content.FindWarnings(c.Brief, c.Channels) {
		warnings = append(warnings, Warning{Warning: warning})
	}
	return warnings
}

// hasReachableAudience needs one open channel with people: the other one may be empty.
func (c Campaign) hasReachableAudience() bool {
	return c.Audience != nil &&
		(c.Audience.SMS > 0 && slices.Contains(c.Channels, delivery.ChannelSMS) ||
			c.Audience.Email > 0 && slices.Contains(c.Channels, delivery.ChannelEmail))
}
