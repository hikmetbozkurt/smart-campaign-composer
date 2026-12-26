// Package campaign holds the rules of a campaign's life, from draft to delivery.
package campaign

import (
	"errors"
	"time"
)

// Status is the stored state of a campaign. Values match the database.
type Status string

// StatusDraft is the only state in which a campaign can change.
const StatusDraft Status = "draft"

var (
	ErrNotFound        = errors.New("campaign not found")
	ErrNotEditable     = errors.New("campaign is not a draft")
	ErrVersionConflict = errors.New("campaign was changed by someone else")
	ErrSegmentMissing  = errors.New("campaign has no segment")
)

// Audience counts the people a campaign can reach.
type Audience struct {
	// Matched includes people without any consent.
	Matched int
	// SMS and Email count only the matched people who gave consent for that channel.
	SMS          int
	Email        int
	CalculatedAt time.Time
}
