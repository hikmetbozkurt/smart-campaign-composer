package delivery

import (
	"errors"
	"time"
)

// ErrLeaseLost means that the delivery now belongs to another worker, so its state must not be touched.
var ErrLeaseLost = errors.New("delivery lease is lost")

// ErrHeldBack means that a request was stopped before its message left.
var ErrHeldBack = errors.New("request was held back")

// Status is the state of one delivery. Values match the database and the API.
type Status string

const (
	StatusQueued  Status = "queued"
	StatusSending Status = "sending"
	StatusSent    Status = "sent"
	StatusFailed  Status = "failed"
	StatusSkipped Status = "skipped"
	// StatusUnknown means that the message may have been sent.
	StatusUnknown Status = "unknown"
)

// Reason explains a final status other than sent. Values match the database and the API.
type Reason string

const (
	ReasonConsentWithdrawn  Reason = "consentWithdrawn"
	ReasonAttemptsExhausted Reason = "attemptsExhausted"
	ReasonDeadlineExceeded  Reason = "deadlineExceeded"
	ReasonRejected          Reason = "rejected"
)

// Outcome is what one request to the provider achieved. Values match the database.
type Outcome string

const (
	OutcomeAccepted    Outcome = "accepted"
	OutcomeRateLimited Outcome = "rateLimited"
	// OutcomeInProgress means that the provider still works on an earlier request for the same delivery.
	OutcomeInProgress Outcome = "inProgress"
	// OutcomeNotReached means that no connection to the provider existed.
	OutcomeNotReached Outcome = "notReached"
	// OutcomeUncertain means that the provider may have accepted the message.
	OutcomeUncertain Outcome = "uncertain"
	OutcomeRejected  Outcome = "rejected"
)

// UncertainOutcomes are the outcomes after which the message may have been sent.
var UncertainOutcomes = []Outcome{OutcomeUncertain, OutcomeInProgress}

// Assignment is a delivery that one worker holds for a limited time.
type Assignment struct {
	// ID is also the idempotency key, so it is the same in every attempt.
	ID string
	// LeaseToken proves that the worker still holds the delivery.
	LeaseToken       string
	RecipientAddress string
	Message          Message
	Slot             Slot
}

// Slot is the turn of one request under the shared rate limit.
type Slot struct {
	OpensAt time.Time
	// ClosesAt is the last moment to send. Later requests would gather with the next ones and break the limit.
	ClosesAt time.Time
}

// Result is the provider's answer to one attempt.
type Result struct {
	Outcome Outcome
	// HTTPStatus is zero without an answer.
	HTTPStatus int
	// RetryAfter is zero when the provider did not ask for a valid wait.
	RetryAfter time.Duration
	Duration   time.Duration
}

// History sums up the attempts of one delivery.
type History struct {
	// SpentCount leaves out the rate limited attempts: they do not use up the right to try again.
	SpentCount       int
	RateLimitedCount int
	// MayBeSent means that at least one attempt has an uncertain end.
	MayBeSent bool
	// Age is the time since the delivery was due for the first time.
	Age time.Duration
}

// Attempt is one request that a worker is about to send.
type Attempt struct {
	Number  int
	Earlier History
}
