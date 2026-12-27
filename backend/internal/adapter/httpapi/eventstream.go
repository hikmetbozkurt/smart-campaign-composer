package httpapi

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
)

type streamEvent string

// eventStream sends server-sent events.
// The response starts with the first event: until then an error can still be a normal HTTP error.
type eventStream struct {
	writer    http.ResponseWriter
	logger    *slog.Logger
	isStarted bool
}

// send does not report a lost connection: that cancels the request context.
func (s *eventStream) send(event streamEvent, body any) {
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
