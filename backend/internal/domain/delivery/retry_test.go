package delivery

import (
	"testing"
	"time"
)

var testPolicy = RetryPolicy{MaxAttempts: 5, BaseDelay: 2 * time.Second, MaxDelay: 10 * time.Second, SendPeriod: time.Hour}

func TestDecideStart(t *testing.T) {
	testCases := map[string]struct {
		earlier    History
		hasConsent bool
		expected   Decision
	}{
		"first attempt":                    {History{}, true, Decision{Status: StatusSending}},
		"first attempt after a long queue": {History{Age: 2 * time.Hour}, true, Decision{Status: StatusSending}},
		"last attempt":                     {History{SpentCount: 4, RateLimitedCount: 9}, true, Decision{Status: StatusSending}},
		"consent withdrawn":                {History{SpentCount: 1}, false, Decision{Status: StatusSkipped, Reason: ReasonConsentWithdrawn}},
		"consent withdrawn, may be sent":   {History{SpentCount: 1, MayBeSent: true}, false, Decision{Status: StatusUnknown, Reason: ReasonConsentWithdrawn}},
		"worker stopped in last attempt":   {History{SpentCount: 5, MayBeSent: true}, true, Decision{Status: StatusUnknown, Reason: ReasonAttemptsExhausted}},
		"repeat after the deadline":        {History{RateLimitedCount: 1, Age: 2 * time.Hour}, true, Decision{Status: StatusFailed, Reason: ReasonDeadlineExceeded}},
	}
	for name, testCase := range testCases {
		if decision := testPolicy.DecideStart(testCase.earlier, testCase.hasConsent); decision != testCase.expected {
			t.Errorf("%s: DecideStart = %+v, want %+v", name, decision, testCase.expected)
		}
	}
}

func TestDecideNext(t *testing.T) {
	testCases := map[string]struct {
		earlier  History
		result   Result
		random   float64
		expected Decision
	}{
		"accepted":                    {History{SpentCount: 4, MayBeSent: true}, Result{Outcome: OutcomeAccepted}, 0, Decision{Status: StatusSent}},
		"rejected":                    {History{}, Result{Outcome: OutcomeRejected}, 0, Decision{Status: StatusFailed, Reason: ReasonRejected}},
		"rejected, may be sent":       {History{SpentCount: 1, MayBeSent: true}, Result{Outcome: OutcomeRejected}, 0, Decision{Status: StatusUnknown, Reason: ReasonRejected}},
		"first failure":               {History{}, Result{Outcome: OutcomeUncertain}, 0, Decision{Status: StatusQueued, Delay: time.Second}},
		"second failure with jitter":  {History{SpentCount: 1}, Result{Outcome: OutcomeNotReached}, 0.5, Decision{Status: StatusQueued, Delay: 3 * time.Second}},
		"longest wait":                {History{SpentCount: 3}, Result{Outcome: OutcomeInProgress}, 0, Decision{Status: StatusQueued, Delay: 5 * time.Second}},
		"503 with Retry-After":        {History{}, Result{Outcome: OutcomeUncertain, RetryAfter: time.Minute}, 0, Decision{Status: StatusQueued, Delay: time.Minute}},
		"last attempt not reached":    {History{SpentCount: 4}, Result{Outcome: OutcomeNotReached}, 0, Decision{Status: StatusFailed, Reason: ReasonAttemptsExhausted}},
		"last attempt uncertain":      {History{SpentCount: 4}, Result{Outcome: OutcomeUncertain}, 0, Decision{Status: StatusUnknown, Reason: ReasonAttemptsExhausted}},
		"last attempt in progress":    {History{SpentCount: 4}, Result{Outcome: OutcomeInProgress}, 0, Decision{Status: StatusUnknown, Reason: ReasonAttemptsExhausted}},
		"earlier attempt uncertain":   {History{SpentCount: 4, MayBeSent: true}, Result{Outcome: OutcomeNotReached}, 0, Decision{Status: StatusUnknown, Reason: ReasonAttemptsExhausted}},
		"429 costs no attempt":        {History{SpentCount: 4, RateLimitedCount: 50}, Result{Outcome: OutcomeRateLimited, RetryAfter: time.Second}, 0.9, Decision{Status: StatusQueued, Delay: time.Second, ChannelPause: time.Second}},
		"429 without Retry-After":     {History{RateLimitedCount: 1}, Result{Outcome: OutcomeRateLimited}, 0, Decision{Status: StatusQueued, Delay: 2 * time.Second, ChannelPause: 2 * time.Second}},
		"429 longer than the period":  {History{}, Result{Outcome: OutcomeRateLimited, RetryAfter: 2 * time.Hour}, 0, Decision{Status: StatusFailed, Reason: ReasonDeadlineExceeded, ChannelPause: 2 * time.Hour}},
		"429 after the deadline":      {History{Age: 2 * time.Hour}, Result{Outcome: OutcomeRateLimited}, 0, Decision{Status: StatusFailed, Reason: ReasonDeadlineExceeded, ChannelPause: time.Second}},
		"no time left for a new wait": {History{Age: time.Hour}, Result{Outcome: OutcomeUncertain}, 0, Decision{Status: StatusUnknown, Reason: ReasonDeadlineExceeded}},
	}
	for name, testCase := range testCases {
		if decision := testPolicy.DecideNext(testCase.earlier, testCase.result, testCase.random); decision != testCase.expected {
			t.Errorf("%s: DecideNext = %+v, want %+v", name, decision, testCase.expected)
		}
	}
}
