// Package fakeclaude is a local server that speaks the Messages API, for tests without a key and without internet.
package fakeclaude

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
)

const (
	// StopEndTurn is the stop reason of a complete answer.
	StopEndTurn = "end_turn"

	fragmentCharacters = 5
)

// Reply is what the server does with one request.
type Reply struct {
	// HTTPStatus is set for an error. The client may try again without waiting.
	HTTPStatus int
	// ErrorCode names the cause of an error. Most errors have none.
	ErrorCode  string
	Text       string
	StopReason string
	// DropsConnection ends a stream after the text, without the end of the message.
	DropsConnection bool
	// WaitsForClient keeps a stream open after the text until the client leaves.
	WaitsForClient bool
}

// Request is what the client has sent.
type Request struct {
	APIKey string `json:"-"`
	// Body is the raw JSON.
	Body         string `json:"-"`
	Model        string `json:"model"`
	IsStream     bool   `json:"stream"`
	MaxTokens    int    `json:"max_tokens"`
	OutputConfig struct {
		Effort string `json:"effort"`
		Format struct {
			Type   string          `json:"type"`
			Schema json.RawMessage `json:"schema"`
		} `json:"format"`
	} `json:"output_config"`
	Messages []struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	} `json:"messages"`
}

// Server gives its replies in order and repeats the last one.
type Server struct {
	URL string
	// ClientLeft gets a value when the client leaves a reply that waits for it.
	ClientLeft chan struct{}

	mutex    sync.Mutex
	replies  []Reply
	requests []Request
}

// Start runs a server until the test ends.
func Start(t *testing.T, replies ...Reply) *Server {
	t.Helper()
	server := &Server{replies: replies, ClientLeft: make(chan struct{}, 1)}
	httpServer := httptest.NewServer(server)
	t.Cleanup(httpServer.Close)
	server.URL = httpServer.URL
	return server
}

// Requests returns every request so far.
func (s *Server) Requests() []Request {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return slices.Clone(s.requests)
}

// ServeHTTP implements http.Handler.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	request := Request{APIKey: strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), Body: string(body)}
	if err != nil || r.URL.Path != "/v1/messages" || json.Unmarshal(body, &request) != nil {
		http.Error(w, "not a Messages API request", http.StatusBadRequest)
		return
	}
	reply := s.record(request)
	switch {
	case reply.HTTPStatus != 0:
		w.Header().Set("Retry-After-Ms", "1")
		apiError := object{"type": "api_error", "message": "prepared error"}
		if reply.ErrorCode != "" {
			apiError["details"] = object{"error_code": reply.ErrorCode}
		}
		writeJSON(w, reply.HTTPStatus, object{"type": "error", "error": apiError})
	case request.IsStream:
		streamReply(w, request, reply)
	default:
		blocks := []object{thinkingBlock, {"type": "text", "text": reply.Text}}
		writeJSON(w, http.StatusOK, newMessage(request, reply.StopReason, blocks))
	}
	if reply.WaitsForClient {
		<-r.Context().Done()
		s.ClientLeft <- struct{}{}
	}
}

// record remembers the request and returns the reply for it.
func (s *Server) record(request Request) Reply {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	reply := s.replies[min(len(s.requests), len(s.replies)-1)]
	s.requests = append(s.requests, request)
	return reply
}

type object map[string]any

// Like the real model, every answer starts with thinking that has no text.
var thinkingBlock = object{"type": "thinking", "thinking": "", "signature": "signature"}

func newMessage(request Request, stopReason any, blocks []object) object {
	return object{
		"id": "msg_1", "type": "message", "role": "assistant", "model": request.Model, "content": blocks,
		"stop_reason": stopReason, "stop_sequence": nil, "usage": object{"input_tokens": 10, "output_tokens": 5},
	}
}

func streamReply(w http.ResponseWriter, request Request, reply Reply) {
	w.Header().Set("Content-Type", "text/event-stream")
	writeEvent(w, "message_start", object{"message": newMessage(request, nil, []object{})})
	writeEvent(w, "content_block_start", object{"index": 0, "content_block": thinkingBlock})
	writeEvent(w, "content_block_stop", object{"index": 0})
	writeEvent(w, "content_block_start", object{"index": 1, "content_block": object{"type": "text", "text": ""}})
	for part := range slices.Chunk([]rune(reply.Text), fragmentCharacters) {
		writeEvent(w, "content_block_delta", object{"index": 1, "delta": object{"type": "text_delta", "text": string(part)}})
	}
	if reply.DropsConnection || reply.WaitsForClient {
		return
	}
	writeEvent(w, "content_block_stop", object{"index": 1})
	writeEvent(w, "message_delta", object{
		"delta": object{"stop_reason": reply.StopReason, "stop_sequence": nil}, "usage": object{"output_tokens": 5}})
	writeEvent(w, "message_stop", object{})
}

func writeJSON(w http.ResponseWriter, httpStatus int, body object) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(httpStatus)
	// A failed write means that the client has left. The test sees that on its own side.
	_ = json.NewEncoder(w).Encode(body)
}

func writeEvent(w http.ResponseWriter, name string, body object) {
	body["type"] = name
	fmt.Fprintf(w, "event: %s\ndata: ", name)
	// Encode ends the data line, the empty line ends the event.
	_ = json.NewEncoder(w).Encode(body)
	fmt.Fprint(w, "\n")
	_ = http.NewResponseController(w).Flush()
}
