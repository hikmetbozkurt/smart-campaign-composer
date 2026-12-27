package mockprovider

import (
	"sync"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
)

const rateWindow = time.Second

// RateLimiter lets at most limit requests per channel through in any second, not only in a calendar second.
type RateLimiter struct {
	limit int
	now   func() time.Time

	mutex sync.Mutex
	// passed holds the times of the last requests that got through, oldest first and never more than limit.
	passed map[delivery.Channel][]time.Time
}

// NewRateLimiter creates a RateLimiter. now is time.Now in production.
func NewRateLimiter(limit int, now func() time.Time) *RateLimiter {
	return &RateLimiter{limit: limit, now: now, passed: map[delivery.Channel][]time.Time{}}
}

// pass returns zero when the request may continue, otherwise how long the client must wait.
func (l *RateLimiter) pass(channel delivery.Channel) time.Duration {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	now, passed := l.now(), l.passed[channel]
	if len(passed) == l.limit {
		if wait := passed[0].Add(rateWindow).Sub(now); wait > 0 {
			return wait
		}
		passed = passed[1:]
	}
	l.passed[channel] = append(passed, now)
	return 0
}
