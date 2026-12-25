// Package httpapi exposes the application over HTTP.
package httpapi

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

type serviceStatus string

const (
	statusAlive               serviceStatus = "alive"
	statusReady               serviceStatus = "ready"
	statusDatabaseUnavailable serviceStatus = "databaseUnavailable"
)

type statusResponse struct {
	Status serviceStatus `json:"status"`
}

// DatabasePinger checks that the database answers.
type DatabasePinger interface {
	Ping(ctx context.Context) error
}

// HealthHandler answers liveness and readiness checks.
type HealthHandler struct {
	database         DatabasePinger
	readinessTimeout time.Duration
	logger           *slog.Logger
}

// NewHealthHandler creates a HealthHandler.
func NewHealthHandler(database DatabasePinger, readinessTimeout time.Duration, logger *slog.Logger) *HealthHandler {
	return &HealthHandler{database: database, readinessTimeout: readinessTimeout, logger: logger}
}

// RegisterRoutes adds the health endpoints to mux.
func (h *HealthHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /healthz", h.reportLiveness)
	mux.HandleFunc("GET /readyz", h.reportReadiness)
}

func (h *HealthHandler) reportLiveness(w http.ResponseWriter, _ *http.Request) {
	h.writeStatus(w, http.StatusOK, statusAlive)
}

func (h *HealthHandler) reportReadiness(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), h.readinessTimeout)
	defer cancel()
	if err := h.database.Ping(ctx); err != nil {
		h.logger.WarnContext(ctx, "database is not reachable", "error", err)
		h.writeStatus(w, http.StatusServiceUnavailable, statusDatabaseUnavailable)
		return
	}
	h.writeStatus(w, http.StatusOK, statusReady)
}

func (h *HealthHandler) writeStatus(w http.ResponseWriter, httpStatus int, status serviceStatus) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(httpStatus)
	if err := json.NewEncoder(w).Encode(statusResponse{Status: status}); err != nil {
		h.logger.Warn("could not write the health response", "error", err)
	}
}
