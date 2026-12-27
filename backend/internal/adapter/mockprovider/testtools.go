package mockprovider

import (
	"net/http"
	"slices"
	"sync"
)

type faultRequest struct {
	Fault Fault `json:"fault"`
}

type messagesResponse struct {
	Messages []AcceptedMessage `json:"messages"`
}

type requestsResponse struct {
	IdempotencyKeys []string `json:"idempotencyKeys"`
}

// requestLog keeps the key of every request for a message, also of the refused ones.
type requestLog struct {
	mutex sync.Mutex
	keys  []string
}

func (l *requestLog) add(idempotencyKey string) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.keys = append(l.keys, idempotencyKey)
}

func (l *requestLog) list() []string {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	return slices.Clone(l.keys)
}

// RegisterTestRoutes adds the endpoints that tests use to choose the next fault and to read what arrived.
// They show addresses and texts, so they stay closed outside the test environment. Call it before serving.
func (h *Handler) RegisterTestRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /test/faults", h.queueFault)
	mux.HandleFunc("GET /test/messages", h.listMessages)
	h.requests = &requestLog{keys: []string{}}
	mux.HandleFunc("GET /test/requests", h.listRequests)
}

func (h *Handler) queueFault(w http.ResponseWriter, r *http.Request) {
	var request faultRequest
	if !readJSON(w, r, &request) || !request.Fault.isKnown() {
		h.writeError(w, http.StatusUnprocessableEntity, codeFaultUnknown)
		return
	}
	h.faults.queue(request.Fault)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) listMessages(w http.ResponseWriter, r *http.Request) {
	messages, err := h.store.list(r.Context())
	if err != nil {
		h.logger.ErrorContext(r.Context(), "could not list the messages", "error", err)
		h.writeError(w, http.StatusInternalServerError, codeInternalError)
		return
	}
	h.writeJSON(w, http.StatusOK, messagesResponse{Messages: messages})
}

func (h *Handler) listRequests(w http.ResponseWriter, _ *http.Request) {
	h.writeJSON(w, http.StatusOK, requestsResponse{IdempotencyKeys: h.requests.list()})
}
