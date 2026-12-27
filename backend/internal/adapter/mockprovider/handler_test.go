package mockprovider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/postgres"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/testdatabase"
)

const (
	testTimeout  = 10 * time.Second
	highLimit    = 1000
	smsMessage   = `{"channel": "sms", "to": "+905000000001", "subject": null, "body": "Merhaba Ayşe"}`
	emailMessage = `{"channel": "email", "to": "ayse@example.com", "subject": "Konu", "body": "Merhaba Ayşe"}`
)

// The clock stands between two whole seconds, where a wrong rounding of the date shows.
var testTime = time.Date(2026, 12, 27, 12, 0, 0, int(500*time.Millisecond), time.UTC)

type testProvider struct {
	t       *testing.T
	address string
	pool    *pgxpool.Pool
	// sleeping gets a value when a delayed message starts to wait. The message goes on after a value on wake.
	sleeping chan time.Duration
	wake     chan struct{}
}

type reply struct {
	status            int
	header            http.Header
	ProviderMessageID string
	Code              errorCode
}

func startProvider(t *testing.T, limit int) *testProvider {
	t.Helper()
	return startFaultyProvider(t, limit, FaultRates{})
}

func startFaultyProvider(t *testing.T, limit int, rates FaultRates) *testProvider {
	t.Helper()
	pool, err := pgxpool.New(t.Context(), testdatabase.Create(t))
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	t.Cleanup(pool.Close)
	if _, err := postgres.Migrate(t.Context(), pool); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	provider := &testProvider{t: t, pool: pool, sleeping: make(chan time.Duration), wake: make(chan struct{})}
	now := func() time.Time { return testTime }
	sleep := func(duration time.Duration) {
		provider.sleeping <- duration
		<-provider.wake
	}
	handler := NewHandler(NewMessageStore(pool), NewRateLimiter(limit, now),
		NewFaultSelector(rates, func() float64 { return 0 }),
		Timing{FaultDelay: time.Minute, StoreTimeout: testTimeout, Now: now, Sleep: sleep}, slog.New(slog.DiscardHandler))
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	handler.RegisterTestRoutes(mux)
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	provider.address = server.URL
	return provider
}

func (p *testProvider) request(ctx context.Context, method, path, idempotencyKey, body string) (reply, []byte, error) {
	request, err := http.NewRequestWithContext(ctx, method, p.address+path, strings.NewReader(body))
	if err != nil {
		return reply{}, nil, err
	}
	// Without this, the Go client repeats a request with an Idempotency-Key by itself when the connection drops.
	request.GetBody = nil
	if idempotencyKey != "" {
		request.Header.Set("Idempotency-Key", idempotencyKey)
	}
	client := http.Client{Timeout: testTimeout}
	response, err := client.Do(request)
	if err != nil {
		return reply{}, nil, err
	}
	defer response.Body.Close()
	responseBody, err := io.ReadAll(response.Body)
	return reply{status: response.StatusCode, header: response.Header}, responseBody, err
}

func (p *testProvider) send(idempotencyKey, message string) (reply, error) {
	result, body, err := p.request(p.t.Context(), http.MethodPost, "/messages", idempotencyKey, message)
	if err != nil {
		return reply{}, err
	}
	return result, json.Unmarshal(body, &result)
}

func (p *testProvider) mustSend(idempotencyKey, message string, expectedStatus int) reply {
	p.t.Helper()
	result, err := p.send(idempotencyKey, message)
	if err != nil || result.status != expectedStatus {
		p.t.Fatalf("send %s = %+v, %v, want status %d", idempotencyKey, result, err, expectedStatus)
	}
	return result
}

func (p *testProvider) queueFault(fault Fault) {
	p.t.Helper()
	result, _, err := p.request(p.t.Context(), http.MethodPost, "/test/faults", "", `{"fault": "`+string(fault)+`"}`)
	if err != nil || result.status != http.StatusNoContent {
		p.t.Fatalf("queue %s = %+v, %v", fault, result, err)
	}
}

func (p *testProvider) listAccepted() []AcceptedMessage {
	p.t.Helper()
	result, body, err := p.request(p.t.Context(), http.MethodGet, "/test/messages", "", "")
	var accepted messagesResponse
	if err != nil || result.status != http.StatusOK || json.Unmarshal(body, &accepted) != nil {
		p.t.Fatalf("list messages = %d %s, %v", result.status, body, err)
	}
	return accepted.Messages
}

func (p *testProvider) expectAccepted(expectedKeys ...string) []AcceptedMessage {
	p.t.Helper()
	messages := p.listAccepted()
	keys := make([]string, 0, len(messages))
	for _, message := range messages {
		keys = append(keys, message.IdempotencyKey)
	}
	if strings.Join(keys, ",") != strings.Join(expectedKeys, ",") {
		p.t.Fatalf("accepted messages = %v, want %v", keys, expectedKeys)
	}
	return messages
}

func (p *testProvider) awaitCondition(description string, isMet func() bool) {
	p.t.Helper()
	deadline := time.Now().Add(testTimeout)
	for !isMet() {
		if time.Now().After(deadline) {
			p.t.Fatalf("not reached: %s", description)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func (p *testProvider) awaitSleep() {
	p.t.Helper()
	select {
	case duration := <-p.sleeping:
		if duration != time.Minute {
			p.t.Errorf("delay = %v, want the configured one", duration)
		}
	case <-time.After(testTimeout):
		p.t.Fatal("the message was not delayed")
	}
}

func TestSameKeyIsAcceptedOnce(t *testing.T) {
	provider := startProvider(t, highLimit)
	first := provider.mustSend("a", smsMessage, http.StatusAccepted)
	if first.ProviderMessageID == "" {
		t.Fatal("the message id is empty")
	}
	if again := provider.mustSend("a", smsMessage, http.StatusAccepted); again.ProviderMessageID != first.ProviderMessageID {
		t.Errorf("second answer = %s, want %s", again.ProviderMessageID, first.ProviderMessageID)
	}
	if email := provider.mustSend("b", emailMessage, http.StatusAccepted); email.ProviderMessageID == first.ProviderMessageID {
		t.Error("two messages have the same id")
	}

	changedMessages := []string{
		strings.Replace(emailMessage, "Merhaba", "Selam", 1),
		strings.Replace(emailMessage, "Konu", "Başka konu", 1),
		strings.Replace(emailMessage, "ayse@", "fatma@", 1),
		smsMessage,
	}
	for _, changed := range changedMessages {
		if refused := provider.mustSend("b", changed, http.StatusUnprocessableEntity); refused.Code != codeKeyReused {
			t.Errorf("code for %s = %s", changed, refused.Code)
		}
	}

	messages := provider.expectAccepted("a", "b")
	sms, email := messages[0], messages[1]
	if sms.ProviderMessageID != first.ProviderMessageID || sms.Channel != "sms" || sms.To != "+905000000001" ||
		sms.Subject != nil || sms.Body != "Merhaba Ayşe" {
		t.Errorf("stored SMS = %+v", sms)
	}
	if email.Subject == nil || *email.Subject != "Konu" {
		t.Errorf("stored email = %+v", email)
	}
}

func TestConcurrentRequestsWithTheSameKey(t *testing.T) {
	const requestCount = 30
	provider := startProvider(t, highLimit)
	replies := make([]reply, requestCount)
	sendErrors := make([]error, requestCount)
	var group sync.WaitGroup
	for i := range requestCount {
		group.Go(func() { replies[i], sendErrors[i] = provider.send("a", smsMessage) })
	}
	group.Wait()

	if err := errors.Join(sendErrors...); err != nil {
		t.Fatalf("send: %v", err)
	}
	messageID := provider.expectAccepted("a")[0].ProviderMessageID
	acceptedCount := 0
	for _, result := range replies {
		switch {
		case result.status == http.StatusAccepted && result.ProviderMessageID == messageID:
			acceptedCount++
		case result.status != http.StatusConflict:
			t.Errorf("reply = %+v, want the one message or 409", result)
		}
	}
	if acceptedCount == 0 {
		t.Error("no request was accepted")
	}
}

func TestInvalidMessagesAreRefused(t *testing.T) {
	provider := startProvider(t, highLimit)
	invalidRequests := map[string]struct{ idempotencyKey, message string }{
		"no key":                {"", smsMessage},
		"long key":              {strings.Repeat("k", maxKeyBytes+1), smsMessage},
		"no JSON":               {"a", "sms"},
		"two objects":           {"a", smsMessage + smsMessage},
		"unknown field":         {"a", strings.Replace(smsMessage, "{", `{"from": "x", `, 1)},
		"unknown channel":       {"a", strings.Replace(smsMessage, "sms", "fax", 1)},
		"no recipient":          {"a", strings.Replace(smsMessage, "+905000000001", " ", 1)},
		"empty body":            {"a", strings.Replace(smsMessage, "Merhaba Ayşe", "", 1)},
		"SMS with subject":      {"a", strings.Replace(smsMessage, "null", `"Konu"`, 1)},
		"email without subject": {"a", strings.Replace(emailMessage, `"Konu"`, "null", 1)},
		"too large":             {"a", strings.Replace(smsMessage, "Merhaba", strings.Repeat("a", maxRequestBytes), 1)},
	}
	for name, testCase := range invalidRequests {
		t.Run(name, func(t *testing.T) {
			result, err := provider.send(testCase.idempotencyKey, testCase.message)
			if err != nil || result.status != http.StatusUnprocessableEntity || result.Code != codeMessageInvalid {
				t.Errorf("reply = %+v, %v", result, err)
			}
		})
	}
	provider.expectAccepted()
}

func TestRequestListShowsRefusedMessages(t *testing.T) {
	provider := startProvider(t, 1)
	provider.queueFault(FaultUnavailable)
	provider.mustSend("refused", smsMessage, http.StatusServiceUnavailable)
	provider.mustSend("tooMany", smsMessage, http.StatusTooManyRequests)
	provider.expectAccepted()

	result, body, err := provider.request(t.Context(), http.MethodGet, "/test/requests", "", "")
	if err != nil || result.status != http.StatusOK || strings.TrimSpace(string(body)) != `{"idempotencyKeys":["refused","tooMany"]}` {
		t.Errorf("list requests = %d %s, %v", result.status, body, err)
	}
}

func TestUnavailableDoesNotAccept(t *testing.T) {
	provider := startProvider(t, highLimit)
	provider.queueFault(FaultUnavailable)
	provider.mustSend("a", smsMessage, http.StatusServiceUnavailable)
	provider.expectAccepted()
	provider.mustSend("a", smsMessage, http.StatusAccepted)
	provider.expectAccepted("a")
}

func TestRateLimitedFaultsHaveBothFormsOfRetryAfter(t *testing.T) {
	provider := startProvider(t, highLimit)
	expectedValues := map[Fault]string{
		FaultRateLimitedSeconds: "1",
		FaultRateLimitedDate:    "Sun, 27 Dec 2026 12:00:02 GMT",
	}
	for fault, expected := range expectedValues {
		provider.queueFault(fault)
		result := provider.mustSend("a", smsMessage, http.StatusTooManyRequests)
		if retryAfter := result.header.Get("Retry-After"); retryAfter != expected {
			t.Errorf("Retry-After of %s = %q, want %q", fault, retryAfter, expected)
		}
		if date := result.header.Get("Date"); date != "Sun, 27 Dec 2026 12:00:00 GMT" {
			t.Errorf("Date of %s = %q", fault, date)
		}
	}
	provider.expectAccepted()
}

func TestTooManyRequestsAreRefused(t *testing.T) {
	provider := startProvider(t, 2)
	provider.mustSend("a", smsMessage, http.StatusAccepted)
	// A repeated request counts too, as it does at a real provider.
	provider.mustSend("a", smsMessage, http.StatusAccepted)
	for _, expected := range []string{"1", "Sun, 27 Dec 2026 12:00:02 GMT", "1"} {
		result := provider.mustSend("b", smsMessage, http.StatusTooManyRequests)
		if retryAfter := result.header.Get("Retry-After"); retryAfter != expected {
			t.Errorf("Retry-After = %q, want %q", retryAfter, expected)
		}
	}
	provider.mustSend("c", emailMessage, http.StatusAccepted)
	provider.expectAccepted("a", "c")
}

func TestDroppedAnswerHidesAnAcceptedMessage(t *testing.T) {
	provider := startProvider(t, highLimit)
	provider.queueFault(FaultDropAfterAccept)
	if result, err := provider.send("a", smsMessage); err == nil {
		t.Fatalf("reply = %+v, want a dropped connection", result)
	}
	messageID := provider.expectAccepted("a")[0].ProviderMessageID
	if again := provider.mustSend("a", smsMessage, http.StatusAccepted); again.ProviderMessageID != messageID {
		t.Errorf("answer after the drop = %s, want %s", again.ProviderMessageID, messageID)
	}
	provider.expectAccepted("a")
}

// Every request that can fail at random does so here.
func TestRepeatOfAnAcceptedMessageHasNoRandomFault(t *testing.T) {
	for name, rates := range map[string]FaultRates{"503": {Unavailable: 1}, "429": {RateLimited: 1}} {
		t.Run(name, func(t *testing.T) {
			provider := startFaultyProvider(t, highLimit, rates)
			provider.queueFault(FaultDropAfterAccept)
			if result, err := provider.send("a", smsMessage); err == nil {
				t.Fatalf("reply = %+v, want a dropped connection", result)
			}
			messageID := provider.expectAccepted("a")[0].ProviderMessageID
			if again := provider.mustSend("a", smsMessage, http.StatusAccepted); again.ProviderMessageID != messageID {
				t.Errorf("answer to the repeat = %s, want %s", again.ProviderMessageID, messageID)
			}
			provider.mustSend("a", emailMessage, http.StatusUnprocessableEntity)
			if result, err := provider.send("b", smsMessage); err != nil || result.status < http.StatusTooManyRequests {
				t.Errorf("reply to a new message = %+v, %v, want the random fault", result, err)
			}

			// A test can still lose every answer.
			provider.queueFault(FaultDropAfterAccept)
			if result, err := provider.send("a", smsMessage); err == nil {
				t.Errorf("reply = %+v, want a dropped connection", result)
			}
			provider.expectAccepted("a")
		})
	}
}

func TestDelayedMessageIsAcceptedAfterTheClientLeaves(t *testing.T) {
	provider := startProvider(t, highLimit)
	provider.queueFault(FaultDelay)
	ctx, leave := context.WithCancel(t.Context())
	defer leave()
	clientResult := make(chan error, 1)
	go func() {
		_, _, err := provider.request(ctx, http.MethodPost, "/messages", "a", smsMessage)
		clientResult <- err
	}()
	provider.awaitSleep()
	leave()
	if err := <-clientResult; !errors.Is(err, context.Canceled) {
		t.Fatalf("client error = %v, want its own cancellation", err)
	}

	provider.expectAccepted()
	if busy := provider.mustSend("a", smsMessage, http.StatusConflict); busy.Code != codeInProgress {
		t.Errorf("code = %s", busy.Code)
	}
	provider.wake <- struct{}{}

	// Only the first request may save the message, so nothing is sent again until it is there.
	provider.awaitCondition("the message of the client that left is accepted", func() bool { return len(provider.listAccepted()) > 0 })
	provider.expectAccepted("a")
}

// The client leaves while the provider still looks for an earlier message with the key.
func TestMessageIsAcceptedWhenTheClientLeavesDuringTheKeyLookup(t *testing.T) {
	provider := startProvider(t, highLimit)
	lock, err := provider.pool.Begin(t.Context())
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer func() { _ = lock.Rollback(context.Background()) }()
	if _, err := lock.Exec(t.Context(), "LOCK TABLE mock_provider.messages IN ACCESS EXCLUSIVE MODE"); err != nil {
		t.Fatalf("lock messages: %v", err)
	}
	ctx, leave := context.WithCancel(t.Context())
	defer leave()
	clientResult := make(chan error, 1)
	go func() {
		_, _, err := provider.request(ctx, http.MethodPost, "/messages", "a", smsMessage)
		clientResult <- err
	}()
	provider.awaitCondition("the key lookup waits for the lock", func() bool {
		var isWaiting bool
		err := lock.QueryRow(t.Context(), `SELECT EXISTS (SELECT FROM pg_locks
			WHERE NOT granted AND relation = 'mock_provider.messages'::regclass)`).Scan(&isWaiting)
		return err == nil && isWaiting
	})
	leave()
	if err := <-clientResult; !errors.Is(err, context.Canceled) {
		t.Fatalf("client error = %v, want its own cancellation", err)
	}
	// Gives the server time to notice that the client has left.
	time.Sleep(100 * time.Millisecond)
	if err := lock.Rollback(t.Context()); err != nil {
		t.Fatalf("release the lock: %v", err)
	}

	provider.awaitCondition("the message of the client that left is accepted", func() bool { return len(provider.listAccepted()) > 0 })
	provider.expectAccepted("a")
}

func TestUnknownFaultIsRefused(t *testing.T) {
	provider := startProvider(t, highLimit)
	for _, body := range []string{`{"fault": "earthquake"}`, `{"fault": ""}`, `{}`} {
		result, responseBody, err := provider.request(t.Context(), http.MethodPost, "/test/faults", "", body)
		if err != nil || result.status != http.StatusUnprocessableEntity || !bytes.Contains(responseBody, []byte(codeFaultUnknown)) {
			t.Errorf("reply for %s = %d %s, %v", body, result.status, responseBody, err)
		}
	}
}
