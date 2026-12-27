package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/campaign"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
)

// rateWindow smooths the sending rate: a single second jumps too much to read.
const rateWindow = 3 * time.Second

// TrackingStore reads what happens to a campaign after its approval, and changes consents.
type TrackingStore struct {
	pool *pgxpool.Pool
}

// NewTrackingStore creates a TrackingStore.
func NewTrackingStore(pool *pgxpool.Pool) *TrackingStore {
	return &TrackingStore{pool: pool}
}

// ReadProgress counts the deliveries of a campaign. One statement sees one moment, so the status fits the counts.
func (s *TrackingStore) ReadProgress(ctx context.Context, campaignID string) (campaign.Progress, error) {
	rows, _ := s.pool.Query(ctx, `
		SELECT `+statusExpression+`, l.channel,
		       CASE WHEN l.paused_until > clock_timestamp() THEN l.paused_until END,
		       count(d.id) FILTER (WHERE d.status = 'queued'), count(d.id) FILTER (WHERE d.status = 'sending'),
		       count(d.id) FILTER (WHERE d.status = 'sent'), count(d.id) FILTER (WHERE d.status = 'failed'),
		       count(d.id) FILTER (WHERE d.status = 'skipped'), count(d.id) FILTER (WHERE d.status = 'unknown'),
		       (SELECT round(count(*) / extract(epoch FROM $2::interval))::integer
		        FROM deliveries r JOIN delivery_attempts a ON a.delivery_id = r.id
		        WHERE r.campaign_id = c.id AND r.channel = l.channel AND r.status = 'sent' AND a.outcome = 'accepted'
		          AND a.started_at + a.duration_ms * interval '1 millisecond' > clock_timestamp() - $2::interval)
		FROM campaigns c CROSS JOIN channel_limits l
		LEFT JOIN deliveries d ON d.campaign_id = c.id AND d.channel = l.channel
		WHERE c.id = $1
		GROUP BY c.id, l.channel`, campaignID, rateWindow)
	progress := campaign.Progress{Channels: map[delivery.Channel]delivery.ChannelProgress{}}
	var (
		channel delivery.Channel
		counts  delivery.ChannelProgress
	)
	tag, err := pgx.ForEachRow(rows, []any{&progress.Status, &channel, &counts.PausedUntil, &counts.Queued, &counts.Sending,
		&counts.Sent, &counts.Failed, &counts.Skipped, &counts.Unknown, &counts.SentPerSecond}, func() error {
		if counts.Queued+counts.Sending+counts.Sent+counts.Failed+counts.Skipped+counts.Unknown > 0 {
			progress.Channels[channel] = counts
		}
		return nil
	})
	if err != nil {
		return campaign.Progress{}, fmt.Errorf("read progress: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return campaign.Progress{}, campaign.ErrNotFound
	}
	return progress, nil
}

// ListDeliveries returns up to limit deliveries of a campaign. The order of all deliveries never changes.
// In a list of one status, a delivery that gets this status comes last: the pages before it miss nobody.
func (s *TrackingStore) ListDeliveries(ctx context.Context, campaignID string, filter delivery.Filter, limit int) ([]delivery.Record, error) {
	rows, _ := s.pool.Query(ctx, `
		SELECT d.id::text, u.id, u.first_name, u.last_name, u.city, d.channel, d.status, coalesce(d.status_reason, ''),
		       (SELECT count(*) FROM delivery_attempts a WHERE a.delivery_id = d.id), `+hasConsentExpression+`, o.sorted_at
		FROM deliveries d JOIN users u ON u.id = d.user_id
		CROSS JOIN LATERAL (SELECT CASE WHEN $2 = '' THEN 'epoch' ELSE d.status_changed_at END AS sorted_at) o
		WHERE d.campaign_id = $1 AND ($2 = '' OR d.status = $2) AND ($3 = '' OR d.channel = $3)
		  AND ($4 = '' OR (o.sorted_at, d.id) > ($5::timestamptz, nullif($4, '')::uuid))
		ORDER BY o.sorted_at, d.id LIMIT $6`, campaignID, filter.Status, filter.Channel, filter.After.ID, filter.After.SortedAt, limit)
	records, err := pgx.CollectRows(rows, pgx.RowToStructByPos[delivery.Record])
	if err != nil {
		return nil, fmt.Errorf("list deliveries: %w", err)
	}
	if len(records) > 0 {
		return records, nil
	}
	var isFound bool
	if err := s.pool.QueryRow(ctx, "SELECT EXISTS (SELECT FROM campaigns WHERE id = $1)", campaignID).Scan(&isFound); err != nil {
		return nil, fmt.Errorf("list deliveries: %w", err)
	}
	if !isFound {
		return nil, campaign.ErrNotFound
	}
	return nil, nil
}

// ChangeConsent stores whether a person accepts messages on a channel. The workers check it before every message.
func (s *TrackingStore) ChangeConsent(ctx context.Context, userID int64, channel delivery.Channel, isGranted bool) error {
	tag, err := s.pool.Exec(ctx, `
		INSERT INTO channel_consents (user_id, channel, is_granted)
		SELECT id, $2, $3 FROM users WHERE id = $1
		ON CONFLICT (user_id, channel) DO UPDATE
		SET is_granted = excluded.is_granted,
		    changed_at = CASE WHEN channel_consents.is_granted = excluded.is_granted
		                      THEN channel_consents.changed_at ELSE excluded.changed_at END`, userID, channel, isGranted)
	if err != nil {
		return fmt.Errorf("change consent: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return delivery.ErrPersonNotFound
	}
	return nil
}

// MeasureQueue returns the queue of every channel, also of an empty one.
func (s *TrackingStore) MeasureQueue(ctx context.Context) ([]delivery.QueueSize, error) {
	rows, _ := s.pool.Query(ctx, `
		SELECT l.channel, count(d.id),
		       coalesce(greatest(clock_timestamp() - min(d.next_attempt_at), interval '0'), interval '0')
		FROM channel_limits l LEFT JOIN deliveries d ON d.channel = l.channel AND d.status = 'queued'
		GROUP BY l.channel`)
	sizes, err := pgx.CollectRows(rows, pgx.RowToStructByPos[delivery.QueueSize])
	if err != nil {
		return nil, fmt.Errorf("measure queue: %w", err)
	}
	return sizes, nil
}
