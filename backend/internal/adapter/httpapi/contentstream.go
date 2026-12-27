package httpapi

import (
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
)

const (
	eventDelta     streamEvent = "delta"
	eventRestarted streamEvent = "restarted"
	eventCompleted streamEvent = "completed"
	eventFailed    streamEvent = "failed"
)

type deltaEvent struct {
	Field content.Field `json:"field"`
	Text  string        `json:"text"`
}

type restartedEvent struct {
	Attempt int `json:"attempt"`
}

// contentStream sends the content generation (docs/api.md, section 6.1). A lost connection stops the LLM.
type contentStream struct {
	eventStream
}

// AppendText implements composer.ContentListener.
func (s *contentStream) AppendText(field content.Field, text string) {
	s.send(eventDelta, deltaEvent{Field: field, Text: text})
}

// Restart implements composer.ContentListener.
func (s *contentStream) Restart(attempt int) {
	s.send(eventRestarted, restartedEvent{Attempt: attempt})
}
