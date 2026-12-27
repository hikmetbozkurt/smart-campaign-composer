// Package dispatch carries approved messages from the queue to the provider.
package dispatch

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
)

// Queue holds the deliveries and the rate limit that all workers share.
type Queue interface {
	// Claim returns due deliveries in the order of their slots, none while the channel is paused.
	Claim(ctx context.Context, channel delivery.Channel, limit int) ([]delivery.Assignment, error)
	// BeginAttempt makes the last checks. The message may only leave when the decision is StatusSending.
	BeginAttempt(ctx context.Context, assignment delivery.Assignment) (delivery.Attempt, delivery.Decision, error)
	// IsStillAllowed repeats the checks that others can change after BeginAttempt.
	IsStillAllowed(ctx context.Context, assignment delivery.Assignment) (bool, error)
	FinishAttempt(ctx context.Context, assignment delivery.Assignment, attemptNumber int, result delivery.Result, decision delivery.Decision) error
	// CancelAttempt takes back an attempt whose request never left.
	CancelAttempt(ctx context.Context, assignment delivery.Assignment, attemptNumber int) error
	Release(ctx context.Context, assignment delivery.Assignment) error
	PauseChannel(ctx context.Context, channel delivery.Channel, duration time.Duration) error
}

// Provider sends one request for each call.
type Provider interface {
	// Send calls isStillAllowed as the last step before the message leaves, at the earliest when it has a connection.
	// It returns delivery.ErrHeldBack, and no other error, when the message was kept back.
	Send(ctx context.Context, assignment delivery.Assignment, isStillAllowed func() bool) (delivery.Result, error)
}

// Settings control the pace of a Dispatcher.
type Settings struct {
	Channels []delivery.Channel
	// BatchSize is how many deliveries one claim takes.
	BatchSize int
	// PollInterval is the wait after a claim that found nothing.
	PollInterval time.Duration
	// StoreTimeout limits each call to the queue.
	StoreTimeout time.Duration
	// FinalCheckTimeout limits the last check before a message leaves: a late answer may be outdated.
	FinalCheckTimeout time.Duration
	Retry             delivery.RetryPolicy
}

// Dispatcher sends the messages of one worker process.
type Dispatcher struct {
	queue    Queue
	provider Provider
	settings Settings
	random   func() float64
	logger   *slog.Logger
}

// NewDispatcher creates a Dispatcher. random returns numbers from 0 up to 1 and must be safe for concurrent use.
func NewDispatcher(queue Queue, provider Provider, settings Settings, random func() float64, logger *slog.Logger) *Dispatcher {
	return &Dispatcher{queue: queue, provider: provider, settings: settings, random: random, logger: logger}
}

// Run sends until ctx is cancelled. Then it finishes the requests that have begun and returns the rest to the queue.
func (d *Dispatcher) Run(ctx context.Context) {
	var channels sync.WaitGroup
	for _, channel := range d.settings.Channels {
		channels.Go(func() { d.runChannel(ctx, channel) })
	}
	channels.Wait()
}

func (d *Dispatcher) runChannel(ctx context.Context, channel delivery.Channel) {
	var deliveries sync.WaitGroup
	defer deliveries.Wait()
	for ctx.Err() == nil {
		assignments := d.claim(ctx, channel)
		nextClaimAt := time.Now().Add(d.settings.PollInterval)
		// Each message has its own goroutine, so a slow answer does not hold up the next slot.
		// The rate limit and the provider timeout bound their number.
		for _, assignment := range assignments {
			deliveries.Go(func() { d.deliver(ctx, assignment) })
			nextClaimAt = assignment.Slot.OpensAt
		}
		waitUntil(ctx, nextClaimAt)
	}
}

func (d *Dispatcher) claim(ctx context.Context, channel delivery.Channel) []delivery.Assignment {
	storeCtx, cancel := d.limitStoreCall(ctx)
	defer cancel()
	assignments, err := d.queue.Claim(storeCtx, channel, d.settings.BatchSize)
	if err != nil {
		d.logger.ErrorContext(ctx, "could not claim deliveries", "channel", channel, "error", err)
	}
	return assignments
}

// deliver makes at most one request. When the queue cannot be reached, the lease ends and a worker tries again.
func (d *Dispatcher) deliver(ctx context.Context, assignment delivery.Assignment) {
	logger := d.logger.With("deliveryId", assignment.ID, "channel", assignment.Message.Channel)
	if !waitUntil(ctx, assignment.Slot.OpensAt) {
		d.callQueue(ctx, logger, "release", func(ctx context.Context) error { return d.queue.Release(ctx, assignment) })
		return
	}
	var (
		attempt  delivery.Attempt
		decision delivery.Decision
	)
	hasBegun := d.callQueue(ctx, logger, "begin attempt", func(ctx context.Context) (err error) {
		attempt, decision, err = d.queue.BeginAttempt(ctx, assignment)
		return err
	})
	if !hasBegun {
		return
	}
	if decision.Status != delivery.StatusSending {
		logger.InfoContext(ctx, "delivery not sent", "status", decision.Status, "reason", decision.Reason)
		return
	}
	if time.Now().After(assignment.Slot.ClosesAt) {
		d.cancel(ctx, logger, assignment, attempt, "slot missed")
		return
	}
	d.send(ctx, logger, assignment, attempt)
}

func (d *Dispatcher) send(ctx context.Context, logger *slog.Logger, assignment delivery.Assignment, attempt delivery.Attempt) {
	// A stopping worker still waits for the answer: without it nobody knows whether the message was sent.
	result, err := d.provider.Send(context.WithoutCancel(ctx), assignment, func() bool {
		return d.isStillAllowed(ctx, logger, assignment)
	})
	if err != nil {
		d.cancel(ctx, logger, assignment, attempt, "not allowed any more")
		return
	}
	decision := d.settings.Retry.DecideNext(attempt.Earlier, result, d.random())
	if decision.ChannelPause > 0 {
		// First of all, so that the other workers stop as early as possible.
		logger.WarnContext(ctx, "channel paused by the provider", "pause", decision.ChannelPause.String())
		d.callQueue(ctx, logger, "pause channel", func(ctx context.Context) error {
			return d.queue.PauseChannel(ctx, assignment.Message.Channel, decision.ChannelPause)
		})
	}
	level := slog.LevelDebug
	if result.Outcome != delivery.OutcomeAccepted {
		level = slog.LevelInfo
	}
	logger.Log(ctx, level, "attempt finished", "attempt", attempt.Number, "outcome", result.Outcome, "httpStatus", result.HTTPStatus,
		"status", decision.Status, "reason", decision.Reason, "delay", decision.Delay.String())
	d.callQueue(ctx, logger, "finish attempt", func(ctx context.Context) error {
		return d.queue.FinishAttempt(ctx, assignment, attempt.Number, result, decision)
	})
}

// isStillAllowed says no when the answer does not come in time.
func (d *Dispatcher) isStillAllowed(ctx context.Context, logger *slog.Logger, assignment delivery.Assignment) bool {
	checkCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), d.settings.FinalCheckTimeout)
	defer cancel()
	isAllowed, err := d.queue.IsStillAllowed(checkCtx, assignment)
	if err != nil {
		logger.WarnContext(ctx, "final check failed", "error", err)
	}
	return err == nil && isAllowed
}

// cancel puts a delivery back whose message did not leave. The next BeginAttempt decides what happens to it.
func (d *Dispatcher) cancel(ctx context.Context, logger *slog.Logger, assignment delivery.Assignment, attempt delivery.Attempt, cause string) {
	logger.WarnContext(ctx, "request held back", "cause", cause)
	d.callQueue(ctx, logger, "cancel attempt", func(ctx context.Context) error {
		return d.queue.CancelAttempt(ctx, assignment, attempt.Number)
	})
}

// callQueue reports whether the call succeeded. A lost lease is no failure: another worker has the delivery.
func (d *Dispatcher) callQueue(ctx context.Context, logger *slog.Logger, step string, call func(context.Context) error) bool {
	storeCtx, cancel := d.limitStoreCall(ctx)
	defer cancel()
	err := call(storeCtx)
	switch {
	case errors.Is(err, delivery.ErrLeaseLost):
		logger.WarnContext(ctx, "delivery was taken over", "step", step)
	case err != nil:
		logger.ErrorContext(ctx, "queue call failed", "step", step, "error", err)
	}
	return err == nil
}

// limitStoreCall ignores the stop signal: a half-finished call would leave a delivery to wait for the end of its lease.
func (d *Dispatcher) limitStoreCall(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), d.settings.StoreTimeout)
}

// waitUntil returns false when ctx is cancelled first.
func waitUntil(ctx context.Context, moment time.Time) bool {
	timer := time.NewTimer(time.Until(moment))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return ctx.Err() == nil
	}
}
