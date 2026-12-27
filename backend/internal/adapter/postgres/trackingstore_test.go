package postgres

import (
	"testing"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/campaign"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/testdatabase"
)

func TestProgressCountsOneCampaign(t *testing.T) {
	pool := createMigratedPool(t)
	testdatabase.InsertDeliveries(t, pool, 10, "sms")
	for _, statement := range []string{
		`UPDATE deliveries SET status = CASE WHEN user_id <= 6 THEN 'sent' WHEN user_id = 7 THEN 'failed' WHEN user_id = 8 THEN 'skipped'
		 WHEN user_id = 9 THEN 'unknown' ELSE status END`,
		// Three messages of the last seconds and three old ones. The time of the answer counts, not of the request.
		`INSERT INTO delivery_attempts (delivery_id, attempt_number, outcome, started_at, duration_ms)
		 SELECT id, 1, 'accepted', now() - CASE WHEN user_id <= 3 THEN interval '9 seconds' ELSE interval '1 minute' END, 8500
		 FROM deliveries WHERE status = 'sent'`,
		"UPDATE channel_limits SET paused_until = now() + CASE channel WHEN 'sms' THEN interval '1 minute' ELSE interval '-1 minute' END",
		// Another campaign on the same channel.
		`INSERT INTO campaigns (id, status, brief, segment, fingerprint, sms_body, channels, approved_at)
		 VALUES ('0198c0de-0000-7000-8000-00000000000b', 'approved', 'brief', '{}', 'f', 'Merhaba', '{sms}', now())`,
		`INSERT INTO deliveries (campaign_id, user_id, channel, recipient_address, body, next_attempt_at)
		 VALUES ('0198c0de-0000-7000-8000-00000000000b', 1, 'sms', '1', 'Merhaba', now() + interval '1 hour')`,
	} {
		if _, err := pool.Exec(t.Context(), statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	store := NewTrackingStore(pool)
	progress, err := store.ReadProgress(t.Context(), testdatabase.ApprovedCampaignID)
	if err != nil {
		t.Fatalf("ReadProgress: %v", err)
	}
	sms := progress.Channels[delivery.ChannelSMS]
	if sms.PausedUntil == nil || time.Until(*sms.PausedUntil) < 30*time.Second {
		t.Errorf("paused until %v", sms.PausedUntil)
	}
	sms.PausedUntil = nil
	expected := delivery.ChannelProgress{Queued: 1, Sent: 6, Failed: 1, Skipped: 1, Unknown: 1, SentPerSecond: 1}
	if progress.Status != campaign.StatusSending || len(progress.Channels) != 1 || sms != expected {
		t.Errorf("progress = %+v, want only sms with %+v", progress, expected)
	}

	sizes, err := store.MeasureQueue(t.Context())
	if err != nil || len(sizes) != 2 {
		t.Fatalf("MeasureQueue = %v, %v", sizes, err)
	}
	for _, size := range sizes {
		isEmail := size.Channel == delivery.ChannelEmail
		if isEmail && (size.Waiting != 0 || size.OldestWait != 0) || !isEmail && (size.Waiting != 2 || size.OldestWait <= 0) {
			t.Errorf("queue size = %+v", size)
		}
	}
}
