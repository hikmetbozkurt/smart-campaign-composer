package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
)

// DeliverySettings are the limits that all workers must share.
type DeliverySettings struct {
	// LeaseDuration is how long a worker holds a delivery without a sign of life.
	LeaseDuration time.Duration
	// SlotInterval is the time between two requests on one channel.
	SlotInterval time.Duration
	// SlotTolerance is how late a request may use its slot.
	SlotTolerance time.Duration
	Retry         delivery.RetryPolicy
}

// DeliveryStore is the send queue. All waits are measured with the clock of the database, which the workers share.
type DeliveryStore struct {
	pool     *pgxpool.Pool
	settings DeliverySettings
}

// NewDeliveryStore creates a DeliveryStore.
func NewDeliveryStore(pool *pgxpool.Pool, settings DeliverySettings) *DeliveryStore {
	return &DeliveryStore{pool: pool, settings: settings}
}

// Claim gives the caller up to limit due deliveries of a channel, each with its own slot.
// Deliveries of a worker that stopped without a word are due when their lease ends. A paused channel has nothing due.
func (s *DeliveryStore) Claim(ctx context.Context, channel delivery.Channel, limit int) ([]delivery.Assignment, error) {
	var assignments []delivery.Assignment
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		if assignments, err = s.leaseDue(ctx, tx, channel, limit); err != nil || len(assignments) == 0 {
			return err
		}
		return s.reserveSlots(ctx, tx, channel, assignments)
	})
	if err != nil {
		return nil, fmt.Errorf("claim deliveries: %w", err)
	}
	return assignments, nil
}

func (s *DeliveryStore) leaseDue(ctx context.Context, tx pgx.Tx, channel delivery.Channel, limit int) ([]delivery.Assignment, error) {
	rows, _ := tx.Query(ctx, `
		WITH abandoned AS (
			SELECT id FROM deliveries
			WHERE channel = $1 AND status = 'sending' AND lease_expires_at <= now()
			ORDER BY lease_expires_at LIMIT $2 FOR UPDATE SKIP LOCKED
		), waiting AS (
			SELECT id FROM deliveries
			WHERE channel = $1 AND status = 'queued' AND next_attempt_at <= now()
			ORDER BY next_attempt_at LIMIT $2 FOR UPDATE SKIP LOCKED
		), due AS (
			SELECT id FROM abandoned UNION ALL SELECT id FROM waiting LIMIT $2
		)
		UPDATE deliveries d
		SET status = 'sending', lease_token = uuidv7(), lease_expires_at = clock_timestamp() + $3::interval
		FROM due
		WHERE d.id = due.id AND NOT EXISTS (SELECT FROM channel_limits WHERE channel = $1 AND paused_until > now())
		RETURNING d.id::text, d.lease_token::text, d.recipient_address, d.user_id, d.channel, coalesce(d.subject, ''), d.body`,
		channel, limit, s.settings.LeaseDuration)
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (delivery.Assignment, error) {
		var assignment delivery.Assignment
		message := &assignment.Message
		err := row.Scan(&assignment.ID, &assignment.LeaseToken, &assignment.RecipientAddress,
			&message.UserID, &message.Channel, &message.Subject, &message.Body)
		return assignment, err
	})
}

// reserveSlots takes the next free slots of the channel. The row of the channel makes all workers wait in one line.
func (s *DeliveryStore) reserveSlots(ctx context.Context, tx pgx.Tx, channel delivery.Channel, assignments []delivery.Assignment) error {
	var firstSlotIn time.Duration
	askedAt := time.Now()
	err := tx.QueryRow(ctx, `
		UPDATE channel_limits
		SET next_slot_at = greatest(next_slot_at, paused_until, clock_timestamp()) + $2::interval * $3::integer
		WHERE channel = $1
		RETURNING next_slot_at - $2::interval * $3::integer - clock_timestamp()`,
		channel, s.settings.SlotInterval, len(assignments)).Scan(&firstSlotIn)
	if err != nil {
		return fmt.Errorf("reserve slots: %w", err)
	}
	answeredAt := time.Now()
	for i := range assignments {
		slotIn := firstSlotIn + time.Duration(i)*s.settings.SlotInterval
		// The database read its clock somewhere between these two times. A slot therefore never opens
		// too early and never closes too late, however slow the answer was.
		assignments[i].Slot = delivery.Slot{OpensAt: answeredAt.Add(slotIn), ClosesAt: askedAt.Add(slotIn + s.settings.SlotTolerance)}
	}
	return nil
}

// BeginAttempt makes the last checks and records that a request is about to leave.
// The request may only be sent when the decision is StatusSending. Any other decision is already stored.
func (s *DeliveryStore) BeginAttempt(ctx context.Context, assignment delivery.Assignment) (delivery.Attempt, delivery.Decision, error) {
	var (
		attempt  delivery.Attempt
		decision delivery.Decision
	)
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := s.renewLease(ctx, tx, assignment); err != nil {
			return err
		}
		var (
			isPaused, hasConsent bool
			err                  error
		)
		if attempt, isPaused, hasConsent, err = readAttemptState(ctx, tx, assignment); err != nil {
			return err
		}
		if isPaused {
			decision = delivery.Decision{Status: delivery.StatusQueued}
		} else {
			decision = s.settings.Retry.DecideStart(attempt.Earlier, hasConsent)
		}
		if decision.Status != delivery.StatusSending {
			return storeDecision(ctx, tx, assignment, decision)
		}
		_, err = tx.Exec(ctx, "INSERT INTO delivery_attempts (delivery_id, attempt_number, started_at) VALUES ($1, $2, clock_timestamp())",
			assignment.ID, attempt.Number)
		return err
	})
	if err != nil {
		return delivery.Attempt{}, delivery.Decision{}, fmt.Errorf("begin attempt: %w", err)
	}
	return attempt, decision, nil
}

// renewLease also locks the delivery until tx ends.
func (s *DeliveryStore) renewLease(ctx context.Context, tx pgx.Tx, assignment delivery.Assignment) error {
	tag, err := tx.Exec(ctx, `
		UPDATE deliveries SET lease_expires_at = clock_timestamp() + $3::interval
		WHERE id = $1 AND lease_token = $2 AND lease_expires_at > clock_timestamp()`,
		assignment.ID, assignment.LeaseToken, s.settings.LeaseDuration)
	if err != nil {
		return fmt.Errorf("renew lease: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return delivery.ErrLeaseLost
	}
	return nil
}

// These expressions belong to "deliveries d".
const (
	isPausedExpression   = "EXISTS (SELECT FROM channel_limits l WHERE l.channel = d.channel AND l.paused_until > clock_timestamp())"
	hasConsentExpression = "EXISTS (SELECT FROM channel_consents s WHERE s.user_id = d.user_id AND s.channel = d.channel AND s.is_granted)"
)

func readAttemptState(ctx context.Context, tx pgx.Tx, assignment delivery.Assignment) (attempt delivery.Attempt, isPaused, hasConsent bool, err error) {
	earlier := &attempt.Earlier
	// An attempt without an outcome belongs to a worker that stopped: its message may have been sent.
	err = tx.QueryRow(ctx, `
		SELECT `+isPausedExpression+`, `+hasConsentExpression+`,
		       clock_timestamp() - coalesce(c.scheduled_at, c.approved_at),
		       a.last_number + 1, a.spent_count, a.rate_limited_count, a.may_be_sent
		FROM deliveries d JOIN campaigns c ON c.id = d.campaign_id
		CROSS JOIN LATERAL (
			SELECT coalesce(max(attempt_number), 0) AS last_number,
			       count(*) FILTER (WHERE outcome IS DISTINCT FROM $2) AS spent_count,
			       count(*) FILTER (WHERE outcome = $2) AS rate_limited_count,
			       coalesce(bool_or(outcome IS NULL OR outcome = ANY ($3)), false) AS may_be_sent
			FROM delivery_attempts WHERE delivery_id = d.id
		) a
		WHERE d.id = $1`, assignment.ID, delivery.OutcomeRateLimited, delivery.UncertainOutcomes).
		Scan(&isPaused, &hasConsent, &earlier.Age, &attempt.Number, &earlier.SpentCount, &earlier.RateLimitedCount, &earlier.MayBeSent)
	if err != nil {
		return delivery.Attempt{}, false, false, fmt.Errorf("read attempt state: %w", err)
	}
	return attempt, isPaused, hasConsent, nil
}

// IsStillAllowed tells whether the person still consents, the channel is still open and the lease still belongs to the caller.
func (s *DeliveryStore) IsStillAllowed(ctx context.Context, assignment delivery.Assignment) (bool, error) {
	var isAllowed bool
	err := s.pool.QueryRow(ctx, `
		SELECT `+hasConsentExpression+` AND NOT `+isPausedExpression+`
		       AND d.lease_token IS NOT DISTINCT FROM $2 AND d.lease_expires_at > clock_timestamp()
		FROM deliveries d WHERE d.id = $1`,
		assignment.ID, assignment.LeaseToken).Scan(&isAllowed)
	if err != nil {
		return false, fmt.Errorf("check consent and pause: %w", err)
	}
	return isAllowed, nil
}

// FinishAttempt stores the answer of the provider and what follows from it.
func (s *DeliveryStore) FinishAttempt(ctx context.Context, assignment delivery.Assignment, attemptNumber int,
	result delivery.Result, decision delivery.Decision) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := storeDecision(ctx, tx, assignment, decision); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			UPDATE delivery_attempts
			SET outcome = $3, http_status = nullif($4::integer, 0), retry_after_ms = nullif($5::bigint, 0), duration_ms = $6
			WHERE delivery_id = $1 AND attempt_number = $2`,
			assignment.ID, attemptNumber, result.Outcome, result.HTTPStatus, result.RetryAfter.Milliseconds(), result.Duration.Milliseconds())
		return err
	})
	if err != nil {
		return fmt.Errorf("finish attempt: %w", err)
	}
	return nil
}

// CancelAttempt returns a delivery to the queue and forgets its attempt. Only for a request that never left.
func (s *DeliveryStore) CancelAttempt(ctx context.Context, assignment delivery.Assignment, attemptNumber int) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := storeDecision(ctx, tx, assignment, delivery.Decision{Status: delivery.StatusQueued}); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "DELETE FROM delivery_attempts WHERE delivery_id = $1 AND attempt_number = $2", assignment.ID, attemptNumber)
		return err
	})
	if err != nil {
		return fmt.Errorf("cancel attempt: %w", err)
	}
	return nil
}

// Release returns a delivery without an attempt to the queue.
func (s *DeliveryStore) Release(ctx context.Context, assignment delivery.Assignment) error {
	if err := storeDecision(ctx, s.pool, assignment, delivery.Decision{Status: delivery.StatusQueued}); err != nil {
		return fmt.Errorf("release delivery: %w", err)
	}
	return nil
}

// PauseChannel stops all workers of a channel. A shorter pause never ends a longer one.
func (s *DeliveryStore) PauseChannel(ctx context.Context, channel delivery.Channel, duration time.Duration) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE channel_limits SET paused_until = greatest(paused_until, clock_timestamp() + $2::interval)
		WHERE channel = $1`, channel, duration)
	if err != nil {
		return fmt.Errorf("pause channel: %w", err)
	}
	return nil
}

// execer is a pool or a transaction.
type execer interface {
	Exec(ctx context.Context, statement string, arguments ...any) (pgconn.CommandTag, error)
}

// storeDecision ends the lease. The token keeps out a worker whose delivery was taken over.
func storeDecision(ctx context.Context, database execer, assignment delivery.Assignment, decision delivery.Decision) error {
	// Without a delay the delivery keeps its place in the queue.
	tag, err := database.Exec(ctx, `
		UPDATE deliveries
		SET status = $3, status_reason = nullif($4, ''), lease_token = NULL, lease_expires_at = NULL,
		    next_attempt_at = CASE WHEN $5::interval > interval '0' THEN clock_timestamp() + $5::interval ELSE next_attempt_at END
		WHERE id = $1 AND lease_token = $2`,
		assignment.ID, assignment.LeaseToken, decision.Status, decision.Reason, decision.Delay)
	if err != nil {
		return fmt.Errorf("store decision: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return delivery.ErrLeaseLost
	}
	return nil
}
