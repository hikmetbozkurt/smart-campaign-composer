package mockprovider

import "net/http"

type faultRequest struct {
	Fault Fault `json:"fault"`
}

type messagesResponse struct {
	Messages []AcceptedMessage `json:"messages"`
}

// RegisterTestRoutes adds the endpoints that tests use to choose the next fault and to read the accepted messages.
// They show addresses and texts, so they stay closed outside the test environment.
func (h *Handler) RegisterTestRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /test/faults", h.queueFault)
	mux.HandleFunc("GET /test/messages", h.listMessages)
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
