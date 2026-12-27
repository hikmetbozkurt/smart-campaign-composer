package delivery

import (
	"slices"
	"time"
)

// Decision is the next state of a delivery.
type Decision struct {
	Status Status
	// Reason is empty for a delivery that was sent or will be tried again.
	Reason Reason
	// Delay is the wait before the next attempt of a queued delivery.
	Delay time.Duration
	// ChannelPause is how long the whole channel must wait, whatever happens to this delivery.
	ChannelPause time.Duration
}

// RetryPolicy decides how a delivery continues.
type RetryPolicy struct {
	// MaxAttempts counts the first attempt too.
	MaxAttempts int
	BaseDelay   time.Duration
	MaxDelay    time.Duration
	// SendPeriod is how long after its due time a delivery may be tried again.
	SendPeriod time.Duration
}

// DecideStart tells whether the next attempt may start: the status is then StatusSending.
func (p RetryPolicy) DecideStart(earlier History, hasConsent bool) Decision {
	isRepeat := earlier.SpentCount+earlier.RateLimitedCount > 0
	switch {
	case !hasConsent && earlier.MayBeSent:
		return Decision{Status: StatusUnknown, Reason: ReasonConsentWithdrawn}
	case !hasConsent:
		return Decision{Status: StatusSkipped, Reason: ReasonConsentWithdrawn}
	// Only a worker that stopped during the last attempt leaves such a delivery behind.
	case earlier.SpentCount >= p.MaxAttempts:
		return earlier.giveUp(ReasonAttemptsExhausted)
	case isRepeat && earlier.Age > p.SendPeriod:
		return earlier.giveUp(ReasonDeadlineExceeded)
	default:
		return Decision{Status: StatusSending}
	}
}

// DecideNext tells what follows an attempt. random is a number from 0 up to 1.
func (p RetryPolicy) DecideNext(earlier History, result Result, random float64) Decision {
	total := earlier
	total.Age += result.Duration
	total.MayBeSent = total.MayBeSent || slices.Contains(UncertainOutcomes, result.Outcome)

	var delay, channelPause time.Duration
	switch result.Outcome {
	case OutcomeAccepted:
		return Decision{Status: StatusSent}
	case OutcomeRejected:
		return total.giveUp(ReasonRejected)
	case OutcomeRateLimited:
		total.RateLimitedCount++
		delay = result.RetryAfter
		if delay == 0 {
			delay = p.calculateBackoff(total.RateLimitedCount, random)
		}
		channelPause = delay
	default:
		total.SpentCount++
		if total.SpentCount >= p.MaxAttempts {
			return total.giveUp(ReasonAttemptsExhausted)
		}
		delay = max(result.RetryAfter, p.calculateBackoff(total.SpentCount, random))
	}
	if delay > p.SendPeriod-total.Age {
		ending := total.giveUp(ReasonDeadlineExceeded)
		ending.ChannelPause = channelPause
		return ending
	}
	return Decision{Status: StatusQueued, Delay: delay, ChannelPause: channelPause}
}

// giveUp never calls a message failed that may have been sent.
func (h History) giveUp(reason Reason) Decision {
	if h.MayBeSent {
		return Decision{Status: StatusUnknown, Reason: reason}
	}
	return Decision{Status: StatusFailed, Reason: reason}
}

// calculateBackoff doubles the wait with every failure. The random half keeps deliveries that failed together apart.
func (p RetryPolicy) calculateBackoff(failureCount int, random float64) time.Duration {
	delay := p.BaseDelay
	for i := 1; i < failureCount && delay < p.MaxDelay; i++ {
		delay *= 2
	}
	half := min(delay, p.MaxDelay) / 2
	return half + time.Duration(random*float64(half))
}
