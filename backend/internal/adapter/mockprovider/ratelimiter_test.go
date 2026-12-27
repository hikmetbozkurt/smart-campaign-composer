package mockprovider

import (
	"testing"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
)

func TestRateLimiterCountsAnySecond(t *testing.T) {
	const limit = 100
	start := time.Date(2026, 12, 27, 12, 0, 0, int(900*time.Millisecond), time.UTC)
	now := start
	limiter := NewRateLimiter(limit, func() time.Time { return now })
	expectPasses := func(channel delivery.Channel, count int) {
		t.Helper()
		for i := range count {
			if wait := limiter.pass(channel); wait != 0 {
				t.Fatalf("request %d on %s at %v waits %v", i+1, channel, now.Sub(start), wait)
			}
		}
	}

	expectPasses(delivery.ChannelSMS, 1)
	now = start.Add(200 * time.Millisecond)
	// A new calendar second has begun, but the first request is still inside the same second-long window.
	expectPasses(delivery.ChannelSMS, limit-1)
	if wait := limiter.pass(delivery.ChannelSMS); wait != 800*time.Millisecond {
		t.Errorf("request over the limit waits %v, want 800ms", wait)
	}
	expectPasses(delivery.ChannelEmail, limit)

	now = start.Add(time.Second)
	expectPasses(delivery.ChannelSMS, 1)
	if wait := limiter.pass(delivery.ChannelSMS); wait != 200*time.Millisecond {
		t.Errorf("second request after the window waits %v, want 200ms", wait)
	}
	now = start.Add(1200 * time.Millisecond)
	expectPasses(delivery.ChannelSMS, limit-1)
}
