package delivery

import "time"

// Statuses are all states of a delivery.
var Statuses = []Status{StatusQueued, StatusSending, StatusSent, StatusFailed, StatusSkipped, StatusUnknown}

// ChannelProgress sums up the deliveries of one campaign on one channel.
type ChannelProgress struct {
	Queued  int
	Sending int
	Sent    int
	Failed  int
	Skipped int
	Unknown int
	// SentPerSecond is the average of the last seconds.
	SentPerSecond int
	// PausedUntil is nil while the channel may send.
	PausedUntil *time.Time
}

// Record is a delivery as the marketer sees it.
type Record struct {
	ID        string
	UserID    int64
	FirstName string
	LastName  string
	City      string
	Channel   Channel
	Status    Status
	// Reason is empty unless the delivery ended without being sent.
	Reason       Reason
	AttemptCount int
	// HasConsent is the consent of this person for this channel now, not at the approval.
	HasConsent bool
	// SortedAt is the first part of the order of the list, the id is the second.
	SortedAt time.Time
}

// Position returns the place of the delivery in its list.
func (r Record) Position() Position {
	return Position{SortedAt: r.SortedAt, ID: r.ID}
}

// Position is a place in a list of deliveries. The empty one is before the first delivery.
type Position struct {
	SortedAt time.Time
	ID       string
}

// Filter selects deliveries of a campaign. An empty field selects everything.
type Filter struct {
	Status  Status
	Channel Channel
	// After is the place of the last delivery that the marketer has seen.
	After Position
}

// QueueSize sums up the queue of one channel over all campaigns.
type QueueSize struct {
	Channel Channel
	Waiting int
	// OldestWait is how long the oldest due message has waited. A message for a later time is not due.
	OldestWait time.Duration
}
