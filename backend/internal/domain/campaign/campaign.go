// Package campaign holds the rules of a campaign's life, from draft to delivery.
package campaign

import (
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

const maxBriefCharacters = 1000

// Status is the state of a campaign. Values match the API.
type Status string

const (
	// StatusDraft is the only state in which a campaign can change.
	StatusDraft Status = "draft"
	// StatusSending means approved, with messages that wait or are on their way.
	StatusSending Status = "sending"
	// StatusCompleted means approved, with a result for every message.
	StatusCompleted Status = "completed"
	StatusCancelled Status = "cancelled"
)

// IsFinal means that no message of the campaign will change any more.
func (s Status) IsFinal() bool { return s == StatusCompleted || s == StatusCancelled }

// Progress is the live state of a campaign. Channels has only the channels with deliveries.
type Progress struct {
	Status   Status
	Channels map[delivery.Channel]delivery.ChannelProgress
}

var (
	ErrBriefInvalid    = errors.New("campaign brief is empty or too long")
	ErrNameInvalid     = errors.New("campaign name is empty, too long or not one line")
	ErrNotFound        = errors.New("campaign not found")
	ErrNotEditable     = errors.New("campaign is not a draft")
	ErrVersionConflict = errors.New("campaign was changed by someone else")
	// ErrSegmentMissing also covers a segment that still needs clarification.
	ErrSegmentMissing = errors.New("campaign has no segment")
)

// Campaign is a stored campaign. Name, Segment, Audience and Content are nil until they are made.
type Campaign struct {
	ID       string
	Name     *string
	Version  int
	Status   Status
	Brief    string
	Segment  *segment.Rule
	Audience *Audience
	Content  *content.Content
	// Recipients are the people of the audience, after the approval the people who get a message.
	// It is empty while there is no audience.
	Recipients []content.Recipient
	Channels   []delivery.Channel
	CreatedAt  time.Time
	// ApprovedAt is nil for a draft.
	ApprovedAt *time.Time
	// RecentSimilar is set only for a draft that repeats a campaign approved a short time ago.
	RecentSimilar *SimilarCampaign
}

// SimilarCampaign is an approved campaign with the same rule and texts.
type SimilarCampaign struct {
	ID         string
	ApprovedAt time.Time
}

// CheckEditable tells whether someone who has seen version may change the campaign now.
func (c Campaign) CheckEditable(version int) error {
	if c.Status != StatusDraft {
		return ErrNotEditable
	}
	if c.Version != version {
		return ErrVersionConflict
	}
	return nil
}

// CheckSegmentReady returns ErrSegmentMissing while there is no rule that selects people.
func (c Campaign) CheckSegmentReady() error {
	if c.Segment == nil || c.Segment.Outcome() == segment.OutcomeNeedsClarification {
		return ErrSegmentMissing
	}
	return nil
}

// Summary is a campaign as it appears in the list.
type Summary struct {
	ID string
	// Name is nil until the brief has a segment.
	Name      *string
	Status    Status
	Brief     string
	CreatedAt time.Time
}

// ParseBrief returns the brief without surrounding spaces, or ErrBriefInvalid.
func ParseBrief(text string) (string, error) {
	brief := strings.TrimSpace(text)
	// PostgreSQL cannot store the zero character.
	if brief == "" || utf8.RuneCountInString(brief) > maxBriefCharacters || strings.ContainsRune(brief, 0) {
		return "", ErrBriefInvalid
	}
	return brief, nil
}

// Audience counts the people a campaign can reach.
type Audience struct {
	// Matched includes people without any consent.
	Matched int
	// SMS and Email count only the matched people who gave consent for that channel.
	SMS          int
	Email        int
	CalculatedAt time.Time
	// RemovedAtApproval counts the people who lost at least one message between preview and approval, nil for a draft.
	RemovedAtApproval *int
}
