package mockprovider

import "testing"

func TestFaultSelectorFollowsTheRates(t *testing.T) {
	rates := FaultRates{Delay: 0.25, Unavailable: 0.125, RateLimited: 0.25, DropAfterAccept: 0.125}
	expectedFaults := []struct {
		random   float64
		expected Fault
	}{
		{0, FaultDelay},
		{0.24, FaultDelay},
		{0.25, FaultUnavailable},
		{0.375, FaultRateLimitedSeconds},
		{0.5, FaultRateLimitedDate},
		{0.625, FaultDropAfterAccept},
		{0.75, faultNone},
		{0.99, faultNone},
	}
	for _, testCase := range expectedFaults {
		selector := NewFaultSelector(rates, func() float64 { return testCase.random })
		if fault := selector.next(false); fault != testCase.expected {
			t.Errorf("fault for %v = %q, want %q", testCase.random, fault, testCase.expected)
		}
	}
	if fault := NewFaultSelector(FaultRates{}, func() float64 { return 0 }).next(false); fault != faultNone {
		t.Errorf("fault without rates = %q", fault)
	}
}

func TestQueuedFaultsComeFirstAndInOrder(t *testing.T) {
	selector := NewFaultSelector(FaultRates{Delay: 1}, func() float64 { return 0 })
	selector.queue(FaultUnavailable)
	selector.queue(FaultDropAfterAccept)
	for _, expected := range []Fault{FaultUnavailable, FaultDropAfterAccept, FaultDelay} {
		if fault := selector.next(false); fault != expected {
			t.Errorf("fault = %q, want %q", fault, expected)
		}
	}
}
