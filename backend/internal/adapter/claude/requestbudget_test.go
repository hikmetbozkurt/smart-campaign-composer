package claude

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/composer"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/fakeclaude"
)

func TestBudgetOpensAgainAfterADay(t *testing.T) {
	now := time.Date(2026, time.December, 28, 12, 0, 0, 0, time.UTC)
	budget := newRequestBudget(2, func() time.Time { return now })
	expectSpend := func(expected error) {
		t.Helper()
		if err := budget.spend(); !errors.Is(err, expected) {
			t.Errorf("spend at %s = %v, want %v", now, err, expected)
		}
	}
	expectSpend(nil)
	now = now.Add(time.Hour)
	expectSpend(nil)
	expectSpend(composer.ErrModelLimitReached)
	now = now.Add(budgetPeriod - time.Hour)
	// Only the first request is a day old.
	expectSpend(nil)
	expectSpend(composer.ErrModelLimitReached)
}

// Both calls share one budget, also when they come at the same time.
func TestParallelRequestsStayInTheBudget(t *testing.T) {
	const limit, callsOfEachKind = 5, 20
	server := fakeclaude.Start(t, fakeclaude.Reply{Text: contentAnswer, StopReason: fakeclaude.StopEndTurn})
	settings := newTestSettings(server.URL)
	settings.DailyRequestLimit = limit
	model := newModelWith(settings)
	contentRequest := newContentRequest(t)
	var refusedCount atomic.Int32
	countRefusal := func(err error) {
		if errors.Is(err, composer.ErrModelLimitReached) {
			refusedCount.Add(1)
		}
	}
	var calls sync.WaitGroup
	for range callsOfEachKind {
		calls.Go(func() {
			_, err := model.ProposeSegment(t.Context(), newSegmentRequest())
			countRefusal(err)
		})
		calls.Go(func() { countRefusal(model.StreamContent(t.Context(), contentRequest, func(string) {})) })
	}
	calls.Wait()
	if sent := len(server.Requests()); sent != limit || refusedCount.Load() != 2*callsOfEachKind-limit {
		t.Errorf("sent %d requests and refused %d, want %d and %d", sent, refusedCount.Load(), limit, 2*callsOfEachKind-limit)
	}
}
