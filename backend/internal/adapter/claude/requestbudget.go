package claude

import (
	"slices"
	"sync"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/composer"
)

const budgetPeriod = 24 * time.Hour

// requestBudget limits how many paid requests leave in any 24 hours. The retries of the client count as one.
// shortcut: it lives in this process, so a restart empties it. Move it to the database when more than one api runs.
type requestBudget struct {
	limit   int
	readNow func() time.Time
	mutex   sync.Mutex
	// spentAt is in order, oldest first.
	spentAt []time.Time
}

func newRequestBudget(limit int, readNow func() time.Time) *requestBudget {
	return &requestBudget{limit: limit, readNow: readNow}
}

// spend must be called before every request. It reports composer.ErrModelLimitReached when none is left.
func (b *requestBudget) spend() error {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	now := b.readNow()
	b.spentAt = slices.DeleteFunc(b.spentAt, func(at time.Time) bool { return now.Sub(at) >= budgetPeriod })
	if len(b.spentAt) >= b.limit {
		return composer.ErrModelLimitReached
	}
	b.spentAt = append(b.spentAt, now)
	return nil
}
