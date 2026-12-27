package httpapi

import (
	"log/slog"
	"net/http"
)

// LLMMode tells who writes the answers. Values match the API.
type LLMMode string

const (
	LLMModeMock   LLMMode = "mock"
	LLMModeClaude LLMMode = "claude"
)

type systemResponse struct {
	LLMMode LLMMode `json:"llmMode"`
	// LLMModel is null for the mock.
	LLMModel *string `json:"llmModel"`
}

// SystemHandler shows the marketer whether a real LLM is connected.
type SystemHandler struct {
	response systemResponse
	logger   *slog.Logger
}

// NewSystemHandler creates a SystemHandler. llmModel is empty for the mock.
func NewSystemHandler(llmMode LLMMode, llmModel string, logger *slog.Logger) *SystemHandler {
	response := systemResponse{LLMMode: llmMode}
	if llmModel != "" {
		response.LLMModel = &llmModel
	}
	return &SystemHandler{response: response, logger: logger}
}

// RegisterRoutes adds the system endpoint to mux.
func (h *SystemHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/system", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, h.logger, http.StatusOK, h.response)
	})
}
