package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
)

const maxRequestBytes = 64 << 10

var errRequestInvalid = errors.New("request is invalid")

func writeJSON(w http.ResponseWriter, logger *slog.Logger, httpStatus int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(httpStatus)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		logger.Warn("could not write the response", "error", err)
	}
}

// readJSON accepts exactly one JSON object with known fields.
func readJSON(w http.ResponseWriter, r *http.Request, body any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(body); err != nil {
		return errRequestInvalid
	}
	if _, err := decoder.Token(); err != io.EOF {
		return errRequestInvalid
	}
	return nil
}
