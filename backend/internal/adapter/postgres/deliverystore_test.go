package postgres

import (
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/testdatabase"
)

var testDeliverySettings = DeliverySettings{
	LeaseDuration: time.Minute,
	SlotInterval:  10 * time.Millisecond,
	SlotTolerance: 100 * time.Millisecond,
	Retry:         delivery.RetryPolicy{MaxAttempts: 5, BaseDelay: time.Second, MaxDelay: time.Minute, SendPeriod: time.Hour},
}

func createQueue(t *testing.T, peopleCount int, settings DeliverySettings) (*pgxpool.Pool, *DeliveryStore) {
	t.Helper()
	pool := createMigratedPool(t)
	testdatabase.InsertDeliveries(t, pool, peopleCount, "sms")
	return pool, NewDeliveryStore(pool, settings)
}

func claimOne(t *testing.T, store *DeliveryStore) delivery.Assignment {
	t.Helper()
	assignments, err := store.Claim(t.Context(), delivery.ChannelSMS, 1)
	if err != nil || len(assignments) != 1 {
		t.Fatalf("Claim = %v, %v, want one delivery", assignments, err)
	}
	return assignments[0]
}

func mustBegin(t *testing.T, store *DeliveryStore, assignment delivery.Assignment, expected delivery.Decision) delivery.Attempt {
	t.Helper()
	attempt, decision, err := store.BeginAttempt(t.Context(), assignment)
	if err != nil || decision != expected {
		t.Fatalf("BeginAttempt = %+v, %v, want %+v", decision, err, expected)
	}
	return attempt
}

func expectDeliveryStates(t *testing.T, pool *pgxpool.Pool, expected ...string) {
	t.Helper()
	states := readColumn[string](t, pool, `
		SELECT status || coalesce(' ' || status_reason, '') || ' ' ||
		       (SELECT count(*) FROM delivery_attempts WHERE delivery_id = d.id) FROM deliveries d ORDER BY user_id`)
	if !slices.Equal(states, expected) {
		t.Errorf("deliveries = %q, want %q", states, expected)
	}
}

func TestSimultaneousClaimsShareNothing(t *testing.T) {
	const workerCount, batchSize = 8, 10
	pool, store := createQueue(t, workerCount*batchSize+5, testDeliverySettings)
	var (
		group  sync.WaitGroup
		claims [workerCount][]delivery.Assignment
		errs   [workerCount]error
	)
	for i := range workerCount {
		group.Go(func() { claims[i], errs[i] = store.Claim(t.Context(), delivery.ChannelSMS, batchSize) })
	}
	group.Wait()
	if err := errors.Join(errs[:]...); err != nil {
		t.Fatalf("Claim: %v", err)
	}
	owners := map[string]bool{}
	for _, claim := range claims {
		for i, assignment := range claim {
			if owners[assignment.ID] {
				t.Errorf("delivery %s has two owners", assignment.ID)
			}
			owners[assignment.ID] = true
			if i > 0 && assignment.Slot.OpensAt.Sub(claim[i-1].Slot.OpensAt) != testDeliverySettings.SlotInterval {
				t.Errorf("slots %d and %d are not one interval apart", i-1, i)
			}
		}
	}
	if len(owners) != workerCount*batchSize {
		t.Errorf("claimed deliveries = %d, want %d", len(owners), workerCount*batchSize)
	}
	// All reserved slots stand in one line, although the workers asked at the same moment.
	reserved := readColumn[time.Duration](t, pool, "SELECT next_slot_at - now() FROM channel_limits WHERE channel = 'sms'")[0]
	if expected := workerCount * batchSize * testDeliverySettings.SlotInterval; reserved > expected || reserved < expected/2 {
		t.Errorf("reserved time = %v, want a little less than %v", reserved, expected)
	}
}

func TestLateWorkerCannotTouchATakenOverDelivery(t *testing.T) {
	settings := testDeliverySettings
	settings.LeaseDuration = 200 * time.Millisecond
	pool, slowStore := createQueue(t, 1, settings)
	late := claimOne(t, slowStore)
	sending := delivery.Decision{Status: delivery.StatusSending}
	first := mustBegin(t, slowStore, late, sending)
	time.Sleep(settings.LeaseDuration)

	store := NewDeliveryStore(pool, testDeliverySettings)
	owner := claimOne(t, store)
	if owner.ID != late.ID || owner.LeaseToken == late.LeaseToken {
		t.Fatalf("second claim = %+v, want the same delivery with a new token", owner)
	}
	second := mustBegin(t, store, owner, sending)
	if expected := (delivery.History{SpentCount: 1, MayBeSent: true, Age: second.Earlier.Age}); second.Number != 2 || second.Earlier != expected {
		t.Errorf("attempt after the takeover = %+v, want the first one counted as uncertain", second)
	}

	for assignment, expected := range map[delivery.Assignment]bool{late: false, owner: true} {
		if isAllowed, err := store.IsStillAllowed(t.Context(), assignment); err != nil || isAllowed != expected {
			t.Errorf("IsStillAllowed with token %s = %v, %v, want %v", assignment.LeaseToken, isAllowed, err, expected)
		}
	}
	_, _, beginErr := store.BeginAttempt(t.Context(), late)
	failed := delivery.Decision{Status: delivery.StatusFailed, Reason: delivery.ReasonRejected}
	lateErrors := map[string]error{
		"BeginAttempt":  beginErr,
		"FinishAttempt": store.FinishAttempt(t.Context(), late, first.Number, delivery.Result{Outcome: delivery.OutcomeRejected}, failed),
		"CancelAttempt": store.CancelAttempt(t.Context(), late, first.Number),
		"Release":       store.Release(t.Context(), late),
	}
	for name, err := range lateErrors {
		if !errors.Is(err, delivery.ErrLeaseLost) {
			t.Errorf("%s with the old token = %v, want ErrLeaseLost", name, err)
		}
	}
	expectDeliveryStates(t, pool, "sending 2")

	accepted := delivery.Result{Outcome: delivery.OutcomeAccepted, HTTPStatus: 202, Duration: 5 * time.Millisecond}
	if err := store.FinishAttempt(t.Context(), owner, second.Number, accepted, delivery.Decision{Status: delivery.StatusSent}); err != nil {
		t.Fatalf("FinishAttempt: %v", err)
	}
	expectDeliveryStates(t, pool, "sent 2")
	outcomes := readColumn[string](t, pool, `
		SELECT concat_ws(' ', attempt_number, outcome, http_status, retry_after_ms, duration_ms) FROM delivery_attempts ORDER BY attempt_number`)
	if !slices.Equal(outcomes, []string{"1", "2 accepted 202 5"}) {
		t.Errorf("attempts = %q", outcomes)
	}
}

func TestPauseStopsReservedSlotsAndNewClaims(t *testing.T) {
	const pause = 300 * time.Millisecond
	pool, store := createQueue(t, 2, testDeliverySettings)
	reserved := claimOne(t, store)
	pausedAt := time.Now()
	for _, duration := range []time.Duration{pause, time.Millisecond} {
		if err := store.PauseChannel(t.Context(), delivery.ChannelSMS, duration); err != nil {
			t.Fatalf("PauseChannel: %v", err)
		}
	}
	mustBegin(t, store, reserved, delivery.Decision{Status: delivery.StatusQueued})
	if assignments, err := store.Claim(t.Context(), delivery.ChannelSMS, 1); err != nil || len(assignments) != 0 {
		t.Errorf("Claim during the pause = %v, %v", assignments, err)
	}
	expectDeliveryStates(t, pool, "queued 0", "queued 0")

	time.Sleep(time.Until(pausedAt.Add(2 * pause)))
	mustBegin(t, store, claimOne(t, store), delivery.Decision{Status: delivery.StatusSending})
}

func TestConsentIsCheckedAtTheLastMoment(t *testing.T) {
	pool, store := createQueue(t, 2, testDeliverySettings)
	// The first person has an attempt that may have reached the provider.
	if _, err := pool.Exec(t.Context(), `
		INSERT INTO delivery_attempts (delivery_id, attempt_number, outcome) SELECT id, 1, 'uncertain' FROM deliveries WHERE user_id = 1`); err != nil {
		t.Fatalf("insert attempt: %v", err)
	}
	assignments, err := store.Claim(t.Context(), delivery.ChannelSMS, 2)
	if err != nil || len(assignments) != 2 {
		t.Fatalf("Claim = %v, %v", assignments, err)
	}
	if _, err := pool.Exec(t.Context(), "UPDATE channel_consents SET is_granted = false WHERE channel = 'sms'"); err != nil {
		t.Fatalf("withdraw consent: %v", err)
	}
	for _, assignment := range assignments {
		if _, decision, err := store.BeginAttempt(t.Context(), assignment); err != nil || decision.Status == delivery.StatusSending {
			t.Errorf("BeginAttempt = %+v, %v, want no sending", decision, err)
		}
	}
	expectDeliveryStates(t, pool, "unknown consentWithdrawn 1", "skipped consentWithdrawn 0")
}

func TestCancelledAttemptLeavesNoTrace(t *testing.T) {
	pool, store := createQueue(t, 1, testDeliverySettings)
	assignment := claimOne(t, store)
	attempt := mustBegin(t, store, assignment, delivery.Decision{Status: delivery.StatusSending})
	if err := store.CancelAttempt(t.Context(), assignment, attempt.Number); err != nil {
		t.Fatalf("CancelAttempt: %v", err)
	}
	expectDeliveryStates(t, pool, "queued 0")
	if again := mustBegin(t, store, claimOne(t, store), delivery.Decision{Status: delivery.StatusSending}); again.Number != 1 || again.Earlier.SpentCount != 0 {
		t.Errorf("next attempt = %+v, want the first one", again)
	}
}
