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

// Status is the stored state of a campaign. Values match the database.
type Status string

// StatusDraft is the only state in which a campaign can change.
const StatusDraft Status = "draft"

var (
	ErrBriefInvalid    = errors.New("campaign brief is empty or too long")
	ErrNotFound        = errors.New("campaign not found")
	ErrNotEditable     = errors.New("campaign is not a draft")
	ErrVersionConflict = errors.New("campaign was changed by someone else")
	// ErrSegmentMissing also covers a segment that still needs clarification.
	ErrSegmentMissing = errors.New("campaign has no segment")
)

// Campaign is a stored campaign. Segment, Audience and Content are nil until they are made.
type Campaign struct {
	ID       string
	Version  int
	Status   Status
	Brief    string
	Segment  *segment.Rule
	Audience *Audience
	Content  *content.Content
	// Recipients are the people of the audience, read only when there is a content to personalize.
	Recipients []content.Recipient
	Channels   []delivery.Channel
	CreatedAt  time.Time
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
	ID        string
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
}
