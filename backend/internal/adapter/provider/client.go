// Package provider sends messages to the SMS and email company over HTTP.
package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
)

const (
	// maxResponseBytes is far above a normal answer. A body that is read to its end lets the connection be used again.
	maxResponseBytes = 64 << 10
	maxIdleConns     = 100
)

type messageRequest struct {
	Channel delivery.Channel `json:"channel"`
	To      string           `json:"to"`
	Subject *string          `json:"subject"`
	Body    string           `json:"body"`
}

// Client sends one request for each call and never repeats it by itself: every repeat must go through the queue
// and its rate limit.
type Client struct {
	messagesURL string
	timeout     time.Duration
	httpClient  *http.Client
	logger      *slog.Logger
}

// NewClient creates a Client. timeout covers one whole request.
func NewClient(baseURL string, timeout time.Duration, logger *slog.Logger) *Client {
	return &Client{
		messagesURL: baseURL + "/messages",
		timeout:     timeout,
		logger:      logger,
		httpClient: &http.Client{
			// No proxy: the zero value ignores the proxy variables that Docker may add.
			Transport: &http.Transport{MaxIdleConns: maxIdleConns, MaxIdleConnsPerHost: maxIdleConns},
			// A followed redirect would be a second request, and its 200 would look like an accepted message.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// Send asks the provider once to deliver the message. It calls isStillAllowed when the connection is ready, so that
// a slow connection does not make the answer old. The error is delivery.ErrHeldBack when the message did not leave
// because of that answer.
func (c *Client) Send(ctx context.Context, assignment delivery.Assignment, isStillAllowed func() bool) (delivery.Result, error) {
	// Before the timeout, so that a request that timed out never looks shorter than it.
	startedAt := time.Now()
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	result, err := c.request(ctx, assignment, isStillAllowed)
	result.Duration = time.Since(startedAt)
	if errors.Is(err, delivery.ErrHeldBack) {
		return delivery.Result{}, err
	}
	if err != nil {
		c.logger.WarnContext(ctx, "no answer from the provider", "deliveryId", assignment.ID, "outcome", result.Outcome, "error", err)
	}
	return result, nil
}

func (c *Client) request(ctx context.Context, assignment delivery.Assignment, isStillAllowed func() bool) (delivery.Result, error) {
	message := messageRequest{Channel: assignment.Message.Channel, To: assignment.RecipientAddress, Body: assignment.Message.Body}
	if assignment.Message.Subject != "" {
		message.Subject = &assignment.Message.Subject
	}
	body, err := json.Marshal(message)
	if err != nil {
		return delivery.Result{Outcome: delivery.OutcomeNotReached}, fmt.Errorf("encode message: %w", err)
	}
	guarded := &guardedBody{content: bytes.NewReader(body), isStillAllowed: func() bool {
		return isStillAllowed() && ctx.Err() == nil
	}}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.messagesURL, guarded)
	if err != nil {
		return delivery.Result{Outcome: delivery.OutcomeNotReached}, fmt.Errorf("create request: %w", err)
	}
	request.ContentLength = int64(len(body))
	// Go repeats a request with an Idempotency-Key when the connection drops, unless it cannot read the body again.
	request.GetBody = nil
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", assignment.ID)

	response, err := c.httpClient.Do(request)
	if err != nil {
		switch guarded.seal() {
		case guardUnasked:
			return delivery.Result{Outcome: delivery.OutcomeNotReached}, err
		case guardAsked:
			return delivery.Result{}, delivery.ErrHeldBack
		default:
			// The provider may have received the message, whatever went wrong.
			return delivery.Result{Outcome: delivery.OutcomeUncertain}, err
		}
	}
	defer response.Body.Close()
	// The status decides alone, so a body that breaks off changes nothing.
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, maxResponseBytes))
	return delivery.Result{
		Outcome:    classifyStatus(response.StatusCode),
		HTTPStatus: response.StatusCode,
		RetryAfter: parseRetryAfter(response.Header, time.Now()),
	}, nil
}

func classifyStatus(httpStatus int) delivery.Outcome {
	switch {
	case httpStatus >= 200 && httpStatus < 300:
		return delivery.OutcomeAccepted
	case httpStatus == http.StatusTooManyRequests:
		return delivery.OutcomeRateLimited
	case httpStatus == http.StatusConflict:
		return delivery.OutcomeInProgress
	case httpStatus >= 500:
		return delivery.OutcomeUncertain
	default:
		return delivery.OutcomeRejected
	}
}

// parseRetryAfter returns zero when the header is missing, invalid or in the past.
// A date is compared with the clock of the provider, so a clock difference does not change the wait.
func parseRetryAfter(header http.Header, now time.Time) time.Duration {
	value := header.Get("Retry-After")
	if seconds, err := strconv.ParseUint(value, 10, 64); err == nil {
		return time.Duration(min(seconds, uint64(math.MaxInt64/time.Second))) * time.Second
	}
	retryAt, err := http.ParseTime(value)
	if err != nil {
		return 0
	}
	if providerNow, err := http.ParseTime(header.Get("Date")); err == nil {
		now = providerNow
	}
	return max(retryAt.Sub(now), 0)
}
