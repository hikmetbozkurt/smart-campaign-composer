package provider

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
)

const (
	testTimeout = 10 * time.Second
	shortWait   = 100 * time.Millisecond
)

var testAssignment = delivery.Assignment{
	ID: "delivery-1", RecipientAddress: "ayse@example.com",
	Message: delivery.Message{Channel: delivery.ChannelEmail, Subject: "Konu", Body: "Merhaba"},
}

// startServer records every request that arrives in full. A request without its whole body is no message.
func startServer(t *testing.T, answer http.HandlerFunc) (address string, listReceived func() []string) {
	t.Helper()
	var (
		mutex    sync.Mutex
		received []string
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return
		}
		mutex.Lock()
		received = append(received, r.Method+" "+r.URL.Path+" "+r.Header.Get("Idempotency-Key")+" "+string(body))
		mutex.Unlock()
		answer(w, r)
	}))
	t.Cleanup(server.Close)
	return server.URL, func() []string {
		mutex.Lock()
		defer mutex.Unlock()
		return received
	}
}

func send(t *testing.T, address string, timeout time.Duration, assignment delivery.Assignment) delivery.Result {
	t.Helper()
	return mustSend(t, NewClient(address, timeout, slog.New(slog.DiscardHandler)), assignment)
}

func mustSend(t *testing.T, client *Client, assignment delivery.Assignment) delivery.Result {
	t.Helper()
	result, err := client.Send(t.Context(), assignment, func() bool { return true })
	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	return result
}

func TestSendWritesTheMessage(t *testing.T) {
	address, listReceived := startServer(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusAccepted) })
	sms := testAssignment
	sms.RecipientAddress, sms.Message = "+905000000001", delivery.Message{Channel: delivery.ChannelSMS, Body: "Selam"}
	for _, assignment := range []delivery.Assignment{testAssignment, sms} {
		if result := send(t, address, testTimeout, assignment); result.Outcome != delivery.OutcomeAccepted || result.HTTPStatus != http.StatusAccepted {
			t.Errorf("result = %+v", result)
		}
	}
	expected := []string{
		`POST /messages delivery-1 {"channel":"email","to":"ayse@example.com","subject":"Konu","body":"Merhaba"}`,
		`POST /messages delivery-1 {"channel":"sms","to":"+905000000001","subject":null,"body":"Selam"}`,
	}
	if received := listReceived(); strings.Join(received, "\n") != strings.Join(expected, "\n") {
		t.Errorf("received %v, want %v", received, expected)
	}
}

func TestSendClassifiesEveryStatus(t *testing.T) {
	expectedOutcomes := map[int]delivery.Outcome{
		http.StatusOK:                  delivery.OutcomeAccepted,
		http.StatusFound:               delivery.OutcomeRejected,
		http.StatusBadRequest:          delivery.OutcomeRejected,
		http.StatusConflict:            delivery.OutcomeInProgress,
		http.StatusUnprocessableEntity: delivery.OutcomeRejected,
		http.StatusTooManyRequests:     delivery.OutcomeRateLimited,
		http.StatusInternalServerError: delivery.OutcomeUncertain,
		http.StatusServiceUnavailable:  delivery.OutcomeUncertain,
	}
	for status, expected := range expectedOutcomes {
		address, listReceived := startServer(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Location", "/elsewhere")
			w.Header().Set("Retry-After", "3")
			w.WriteHeader(status)
		})
		result := send(t, address, testTimeout, testAssignment)
		if result.Outcome != expected || result.HTTPStatus != status || result.RetryAfter != 3*time.Second {
			t.Errorf("result for %d = %+v, want %s", status, result, expected)
		}
		if count := len(listReceived()); count != 1 {
			t.Errorf("requests for %d = %d, want 1", status, count)
		}
	}
}

// Go repeats a request by itself only on a connection that was used before, so the first message must succeed.
func TestDroppedConnectionIsUncertainAndNotRepeated(t *testing.T) {
	isFirst := true
	address, listReceived := startServer(t, func(w http.ResponseWriter, _ *http.Request) {
		if isFirst {
			isFirst = false
			return
		}
		connection, _, err := http.NewResponseController(w).Hijack()
		if err != nil {
			t.Errorf("Hijack: %v", err)
			return
		}
		connection.Close()
	})
	client := NewClient(address, testTimeout, slog.New(slog.DiscardHandler))
	if result := mustSend(t, client, testAssignment); result.Outcome != delivery.OutcomeAccepted {
		t.Fatalf("first result = %+v", result)
	}
	if result := mustSend(t, client, testAssignment); result.Outcome != delivery.OutcomeUncertain || result.HTTPStatus != 0 {
		t.Errorf("result = %+v, want uncertain", result)
	}
	if count := len(listReceived()); count != 2 {
		t.Errorf("requests = %d, want 2", count)
	}
}

func TestTimeoutIsUncertain(t *testing.T) {
	address, _ := startServer(t, func(_ http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
	if result := send(t, address, shortWait, testAssignment); result.Outcome != delivery.OutcomeUncertain || result.Duration < shortWait {
		t.Errorf("result = %+v, want uncertain", result)
	}
}

func TestClosedProviderIsNotReached(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()
	if result := send(t, server.URL, testTimeout, testAssignment); result.Outcome != delivery.OutcomeNotReached {
		t.Errorf("result = %+v, want not reached", result)
	}
}

func TestPermissionIsAskedAfterTheConnectionIsReady(t *testing.T) {
	address, listReceived := startServer(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusAccepted) })
	client := NewClient(address, testTimeout, slog.New(slog.DiscardHandler))
	var isAllowed atomic.Bool
	isAllowed.Store(true)
	// The permission ends while the connection is being made.
	client.httpClient.Transport.(*http.Transport).DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		connection, err := new(net.Dialer).DialContext(ctx, network, address)
		isAllowed.Store(false)
		return connection, err
	}
	if result, err := client.Send(t.Context(), testAssignment, isAllowed.Load); !errors.Is(err, delivery.ErrHeldBack) {
		t.Errorf("Send = %+v, %v, want ErrHeldBack", result, err)
	}

	// The same on a connection that is used again.
	client = NewClient(address, testTimeout, slog.New(slog.DiscardHandler))
	mustSend(t, client, testAssignment)
	if result, err := client.Send(t.Context(), testAssignment, func() bool { return false }); !errors.Is(err, delivery.ErrHeldBack) {
		t.Errorf("Send = %+v, %v, want ErrHeldBack", result, err)
	}
	// Gives a wrong message time to show up.
	time.Sleep(shortWait)
	if received := listReceived(); len(received) != 1 {
		t.Errorf("received %q, want only the allowed message", received)
	}
}

// The answer comes after the request has timed out: the message must not leave any more.
func TestLatePermissionIsNotUsed(t *testing.T) {
	address, listReceived := startServer(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusAccepted) })
	client := NewClient(address, shortWait, slog.New(slog.DiscardHandler))
	result, err := client.Send(t.Context(), testAssignment, func() bool {
		time.Sleep(2 * shortWait)
		return true
	})
	if !errors.Is(err, delivery.ErrHeldBack) {
		t.Errorf("Send = %+v, %v, want ErrHeldBack", result, err)
	}
	time.Sleep(2 * shortWait)
	if received := listReceived(); len(received) != 0 {
		t.Errorf("received %q, want nothing", received)
	}
}

func TestParseRetryAfter(t *testing.T) {
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	const providerDate = "Sun, 27 Dec 2026 15:00:00 GMT"
	testCases := map[string]struct {
		value, date string
		expected    time.Duration
	}{
		"seconds":                    {"7", providerDate, 7 * time.Second},
		"date on the provider clock": {"Sun, 27 Dec 2026 15:00:09 GMT", providerDate, 9 * time.Second},
		"date without Date":          {"Sun, 27 Dec 2026 12:00:04 GMT", "", 4 * time.Second},
		"date in the past":           {"Sun, 27 Dec 2026 14:59:59 GMT", providerDate, 0},
		"missing":                    {"", providerDate, 0},
		"negative":                   {"-5", providerDate, 0},
		"words":                      {"soon", providerDate, 0},
		"longest possible":           {"18446744073709551615", providerDate, 9223372036 * time.Second},
	}
	for name, testCase := range testCases {
		header := http.Header{"Retry-After": {testCase.value}, "Date": {testCase.date}}
		if wait := parseRetryAfter(header, now); wait != testCase.expected {
			t.Errorf("%s: wait = %v, want %v", name, wait, testCase.expected)
		}
	}
}
