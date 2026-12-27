package composer

import (
	"context"
	"log/slog"
	"sync"
)

// AnswerStore keeps valid LLM answers for a limited time, so that the same request is not paid twice.
type AnswerStore interface {
	// FindAnswer returns nil when there is no answer, or only one that is too old.
	FindAnswer(ctx context.Context, answerKey string) ([]byte, error)
	// SaveAnswer replaces an older answer with the same key.
	SaveAnswer(ctx context.Context, answerKey string, answer []byte) error
}

// answerCache only saves money: when the store fails, the campaign goes on without it.
// shortcut: requests at the same time share an answer only within one process, move the claim to the
// database when more than one api runs.
type answerCache struct {
	store   AnswerStore
	logger  *slog.Logger
	mutex   sync.Mutex
	pending map[string]*pendingAnswer
}

// pendingAnswer is an answer that one request is getting while others may wait for it.
type pendingAnswer struct {
	done chan struct{}
	// answer stays nil when there is nothing new to share, for example after a failure.
	answer []byte
}

func newAnswerCache(store AnswerStore, logger *slog.Logger) *answerCache {
	return &answerCache{store: store, logger: logger, pending: map[string]*pendingAnswer{}}
}

// claim lets one request at a time work on a key. The others wait and get its new answer. When there is
// none, the next one takes over with a nil answer. The caller must call release after saving.
func (c *answerCache) claim(ctx context.Context, answerKey string) (answer []byte, release func(), err error) {
	if answerKey == "" {
		return nil, func() {}, nil
	}
	for {
		c.mutex.Lock()
		current, isPending := c.pending[answerKey]
		if !isPending {
			claimed := &pendingAnswer{done: make(chan struct{})}
			c.pending[answerKey] = claimed
			c.mutex.Unlock()
			return nil, func() { c.release(answerKey, claimed) }, nil
		}
		c.mutex.Unlock()
		select {
		case <-current.done:
			if current.answer != nil {
				return current.answer, func() {}, nil
			}
		case <-ctx.Done():
			return nil, func() {}, ctx.Err()
		}
	}
}

func (c *answerCache) release(answerKey string, claimed *pendingAnswer) {
	c.mutex.Lock()
	delete(c.pending, answerKey)
	c.mutex.Unlock()
	close(claimed.done)
}

func (c *answerCache) find(ctx context.Context, answerKey string) []byte {
	if answerKey == "" {
		return nil
	}
	answer, err := c.store.FindAnswer(ctx, answerKey)
	if err != nil {
		c.logger.WarnContext(ctx, "could not read a saved llm answer", "error", err)
		return nil
	}
	return answer
}

// save needs a claim on the key.
func (c *answerCache) save(ctx context.Context, answerKey string, answer []byte) {
	if answerKey == "" {
		return
	}
	c.mutex.Lock()
	c.pending[answerKey].answer = answer
	c.mutex.Unlock()
	if err := c.store.SaveAnswer(ctx, answerKey, answer); err != nil {
		c.logger.WarnContext(ctx, "could not save an llm answer", "error", err)
	}
}
