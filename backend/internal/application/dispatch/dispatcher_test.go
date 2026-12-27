package dispatch

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
)

const testTimeout = 10 * time.Second

// lateQueue has one delivery, and its answer to BeginAttempt comes after the slot has closed.
type lateQueue struct {
	Queue
	assignments chan delivery.Assignment
	cancelled   chan int
}

func (q *lateQueue) Claim(context.Context, delivery.Channel, int) ([]delivery.Assignment, error) {
	select {
	case assignment := <-q.assignments:
		return []delivery.Assignment{assignment}, nil
	default:
		return nil, nil
	}
}

func (q *lateQueue) BeginAttempt(_ context.Context, assignment delivery.Assignment) (delivery.Attempt, delivery.Decision, error) {
	time.Sleep(time.Until(assignment.Slot.ClosesAt.Add(time.Millisecond)))
	return delivery.Attempt{Number: 3}, delivery.Decision{Status: delivery.StatusSending}, nil
}

func (q *lateQueue) CancelAttempt(_ context.Context, _ delivery.Assignment, attemptNumber int) error {
	q.cancelled <- attemptNumber
	return nil
}

type forbiddenProvider struct{ t *testing.T }

func (p forbiddenProvider) Send(context.Context, delivery.Assignment, func() bool) (delivery.Result, error) {
	p.t.Error("a request left after its slot had closed")
	return delivery.Result{Outcome: delivery.OutcomeAccepted}, nil
}

func TestMissedSlotIsNotUsed(t *testing.T) {
	now := time.Now()
	queue := &lateQueue{assignments: make(chan delivery.Assignment, 1), cancelled: make(chan int, 1)}
	queue.assignments <- delivery.Assignment{ID: "a", Slot: delivery.Slot{OpensAt: now, ClosesAt: now.Add(20 * time.Millisecond)}}
	dispatcher := NewDispatcher(queue, forbiddenProvider{t},
		Settings{Channels: []delivery.Channel{delivery.ChannelSMS}, BatchSize: 1, PollInterval: time.Millisecond, StoreTimeout: testTimeout},
		func() float64 { return 0 }, slog.New(slog.DiscardHandler))
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	go dispatcher.Run(ctx)
	select {
	case attemptNumber := <-queue.cancelled:
		if attemptNumber != 3 {
			t.Errorf("cancelled attempt = %d, want 3", attemptNumber)
		}
	case <-time.After(testTimeout):
		t.Fatal("the attempt was not cancelled")
	}
}
