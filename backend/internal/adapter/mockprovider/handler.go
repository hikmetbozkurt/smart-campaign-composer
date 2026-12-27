package mockprovider

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"
)

const (
	idempotencyKeyHeader = "Idempotency-Key"
	maxKeyBytes          = 255
	maxRequestBytes      = 64 << 10
)

// errorCode explains a refusal to a person. A client decides by the HTTP status.
type errorCode string

const (
	codeMessageInvalid errorCode = "messageInvalid"
	codeKeyReused      errorCode = "idempotencyKeyReused"
	codeInProgress     errorCode = "inProgress"
	codeRateLimited    errorCode = "rateLimited"
	codeUnavailable    errorCode = "unavailable"
	codeInternalError  errorCode = "internalError"
	codeFaultUnknown   errorCode = "faultUnknown"
)

type errorResponse struct {
	Code errorCode `json:"code"`
}

type acceptedResponse struct {
	ProviderMessageID string `json:"providerMessageId"`
}

// Timing holds the durations of the handler and the clock behind them.
type Timing struct {
	// FaultDelay is how long FaultDelay holds a message back.
	FaultDelay time.Duration
	// StoreTimeout limits the database work of one request.
	StoreTimeout time.Duration
	Now          func() time.Time
	Sleep        func(time.Duration)
}

// Handler receives messages like a real provider.
type Handler struct {
	store   *MessageStore
	limiter *RateLimiter
	faults  *FaultSelector
	timing  Timing
	logger  *slog.Logger

	// keysInProgress is in memory: there is one mock provider process.
	keysInProgress sync.Map
	rejectedCount  atomic.Int64
	// requests is nil without the test endpoints, so that the list does not grow for nothing.
	requests *requestLog
}

// NewHandler creates a Handler.
func NewHandler(store *MessageStore, limiter *RateLimiter, faults *FaultSelector, timing Timing, logger *slog.Logger) *Handler {
	return &Handler{store: store, limiter: limiter, faults: faults, timing: timing, logger: logger}
}

// RegisterRoutes adds the public endpoint of the provider to mux.
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /messages", h.receiveMessage)
}

func (h *Handler) receiveMessage(w http.ResponseWriter, r *http.Request) {
	idempotencyKey := r.Header.Get(idempotencyKeyHeader)
	if h.requests != nil {
		h.requests.add(idempotencyKey)
	}
	var message Message
	isReadable := readJSON(w, r, &message)
	if !isReadable || !message.isValid() || isBlank(idempotencyKey) || len(idempotencyKey) > maxKeyBytes {
		h.writeError(w, http.StatusUnprocessableEntity, codeMessageInvalid)
		return
	}
	if wait := h.limiter.pass(message.Channel); wait > 0 {
		// Taking turns shows both forms of Retry-After to the client.
		h.writeRateLimited(w, wait, h.rejectedCount.Add(1)%2 == 0)
		return
	}
	if _, isBusy := h.keysInProgress.LoadOrStore(idempotencyKey, true); isBusy {
		h.writeError(w, http.StatusConflict, codeInProgress)
		return
	}
	releaseKey := sync.OnceFunc(func() { h.keysInProgress.Delete(idempotencyKey) })
	defer releaseKey()

	// From here on the work finishes even when the client leaves: a real provider does not take a message back.
	ctx := context.WithoutCancel(r.Context())
	isRepeat, err := h.isRepeat(ctx, idempotencyKey)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "could not look for an earlier message", "error", err)
		h.writeError(w, http.StatusInternalServerError, codeInternalError)
		return
	}
	fault := h.faults.next(isRepeat)
	if fault != faultNone {
		h.logger.InfoContext(r.Context(), "fault imitated", "fault", fault, "channel", message.Channel)
	}
	switch fault {
	case FaultUnavailable:
		h.writeError(w, http.StatusServiceUnavailable, codeUnavailable)
		return
	case FaultRateLimitedSeconds, FaultRateLimitedDate:
		h.writeRateLimited(w, rateWindow, fault == FaultRateLimitedDate)
		return
	case FaultDelay:
		h.timing.Sleep(h.timing.FaultDelay)
	}

	providerMessageID, err := h.accept(ctx, idempotencyKey, message)
	switch {
	case errors.Is(err, errKeyReused):
		h.writeError(w, http.StatusUnprocessableEntity, codeKeyReused)
	case err != nil:
		h.logger.ErrorContext(r.Context(), "could not accept a message", "error", err)
		h.writeError(w, http.StatusInternalServerError, codeInternalError)
	case fault == FaultDropAfterAccept:
		// The client may repeat the request as soon as the connection closes, and must then get its first answer.
		releaseKey()
		h.dropConnection(w)
	default:
		h.writeJSON(w, http.StatusAccepted, acceptedResponse{ProviderMessageID: providerMessageID})
	}
}

func (h *Handler) isRepeat(ctx context.Context, idempotencyKey string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, h.timing.StoreTimeout)
	defer cancel()
	return h.store.hasKey(ctx, idempotencyKey)
}

func (h *Handler) accept(ctx context.Context, idempotencyKey string, message Message) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, h.timing.StoreTimeout)
	defer cancel()
	return h.store.accept(ctx, idempotencyKey, message)
}

func (h *Handler) writeRateLimited(w http.ResponseWriter, wait time.Duration, isDate bool) {
	now := h.timing.Now()
	retryAfter := strconv.Itoa(int(math.Ceil(wait.Seconds())))
	if isDate {
		// An HTTP date has whole seconds. Rounding up never sends the client back too early.
		retryAt := now.Add(wait + time.Second - time.Nanosecond).Truncate(time.Second)
		retryAfter = retryAt.UTC().Format(http.TimeFormat)
	}
	// The client compares the date with this header, so both must come from the same clock.
	w.Header().Set("Date", now.UTC().Format(http.TimeFormat))
	w.Header().Set("Retry-After", retryAfter)
	h.writeError(w, http.StatusTooManyRequests, codeRateLimited)
}

func (h *Handler) dropConnection(w http.ResponseWriter) {
	connection, _, err := http.NewResponseController(w).Hijack()
	if err != nil {
		h.logger.Error("could not take over the connection", "error", err)
		h.writeError(w, http.StatusInternalServerError, codeInternalError)
		return
	}
	if err := connection.Close(); err != nil {
		h.logger.Warn("could not close the connection", "error", err)
	}
}

func (h *Handler) writeError(w http.ResponseWriter, httpStatus int, code errorCode) {
	h.writeJSON(w, httpStatus, errorResponse{Code: code})
}

func (h *Handler) writeJSON(w http.ResponseWriter, httpStatus int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(httpStatus)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		h.logger.Warn("could not write the response", "error", err)
	}
}

// readJSON accepts exactly one JSON object with known fields.
func readJSON(w http.ResponseWriter, r *http.Request, body any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestBytes))
	decoder.DisallowUnknownFields()
	if decoder.Decode(body) != nil {
		return false
	}
	_, err := decoder.Token()
	return err == io.EOF
}
