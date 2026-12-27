package mockprovider

import (
	"slices"
	"sync"
)

// Fault is a failure that the provider imitates. Values match docs/api.md, section 8.
type Fault string

const (
	faultNone Fault = ""
	// FaultDelay accepts the message late.
	FaultDelay Fault = "delay"
	// FaultUnavailable answers 503 and does not accept the message.
	FaultUnavailable Fault = "unavailable"
	// FaultRateLimitedSeconds and FaultRateLimitedDate answer 429 with one of the two forms of Retry-After.
	FaultRateLimitedSeconds Fault = "rateLimitedSeconds"
	FaultRateLimitedDate    Fault = "rateLimitedDate"
	// FaultDropAfterAccept accepts the message and closes the connection without an answer.
	FaultDropAfterAccept Fault = "dropAfterAccept"
)

var allFaults = []Fault{FaultDelay, FaultUnavailable, FaultRateLimitedSeconds, FaultRateLimitedDate, FaultDropAfterAccept}

// FaultRates are the shares of requests, from 0 to 1, that fail at random. Together they are at most 1.
type FaultRates struct {
	Delay           float64
	Unavailable     float64
	RateLimited     float64
	DropAfterAccept float64
}

type faultShare struct {
	fault Fault
	share float64
}

// FaultSelector decides which fault the next request gets.
type FaultSelector struct {
	shares []faultShare
	random func() float64

	mutex  sync.Mutex
	queued []Fault
}

// NewFaultSelector creates a FaultSelector. random returns numbers from 0 up to 1 and must be safe for concurrent use.
func NewFaultSelector(rates FaultRates, random func() float64) *FaultSelector {
	return &FaultSelector{random: random, shares: []faultShare{
		{FaultDelay, rates.Delay},
		{FaultUnavailable, rates.Unavailable},
		{FaultRateLimitedSeconds, rates.RateLimited / 2},
		{FaultRateLimitedDate, rates.RateLimited / 2},
		{FaultDropAfterAccept, rates.DropAfterAccept},
	}}
}

// queue makes a request get this fault, after the faults that are already queued.
func (s *FaultSelector) queue(fault Fault) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.queued = append(s.queued, fault)
}

// next returns a queued fault first. A repeat of an accepted message gets no random fault: it must get its first answer.
func (s *FaultSelector) next(isRepeat bool) Fault {
	if fault, isQueued := s.takeQueued(); isQueued {
		return fault
	}
	if isRepeat {
		return faultNone
	}
	remaining := s.random()
	for _, candidate := range s.shares {
		if remaining < candidate.share {
			return candidate.fault
		}
		remaining -= candidate.share
	}
	return faultNone
}

func (s *FaultSelector) takeQueued() (Fault, bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if len(s.queued) == 0 {
		return faultNone, false
	}
	fault := s.queued[0]
	s.queued = s.queued[1:]
	return fault, true
}

func (f Fault) isKnown() bool { return slices.Contains(allFaults, f) }
