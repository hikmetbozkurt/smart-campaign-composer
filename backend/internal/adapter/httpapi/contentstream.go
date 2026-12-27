package httpapi

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
)

type streamEvent string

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

// contentStream sends the content generation as server-sent events (docs/api.md, section 6.1).
// The response starts with the first event: until then an error can still be a normal HTTP error.
type contentStream struct {
	writer    http.ResponseWriter
	logger    *slog.Logger
	isStarted bool
}

// AppendText implements composer.ContentListener.
func (s *contentStream) AppendText(field content.Field, text string) {
	s.send(eventDelta, deltaEvent{Field: field, Text: text})
}

// Restart implements composer.ContentListener.
func (s *contentStream) Restart(attempt int) {
	s.send(eventRestarted, restartedEvent{Attempt: attempt})
}

// send does not report a lost connection: that cancels the request context, which stops the LLM.
func (s *contentStream) send(event streamEvent, body any) {
	if !s.isStarted {
		s.isStarted = true
		header := s.writer.Header()
		header.Set("Content-Type", "text/event-stream")
		header.Set("Cache-Control", "no-store")
		// nginx would otherwise hold the events back until its buffer is full.
		header.Set("X-Accel-Buffering", "no")
	}
	eventJSON, err := json.Marshal(body)
	if err == nil {
		_, err = fmt.Fprintf(s.writer, "event: %s\ndata: %s\n\n", event, eventJSON)
	}
	if err == nil {
		err = http.NewResponseController(s.writer).Flush()
	}
	if err != nil {
		s.logger.Debug("could not send an event", "event", event, "error", err)
	}
}
