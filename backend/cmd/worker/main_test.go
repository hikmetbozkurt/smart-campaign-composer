package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/mockprovider"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/postgres"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/provider"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/dispatch"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/config"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/testdatabase"
)

const (
	testTimeout       = 60 * time.Second
	providerRateLimit = 100
	faultDelay        = 500 * time.Millisecond
	crashedLease      = 300 * time.Millisecond
)

// arrival is one complete request as the provider sees it.
type arrival struct {
	at             time.Time
	answeredAt     time.Time
	idempotencyKey string
	channel        delivery.Channel
	status         int
}

// environment is a database with a queue and a mock provider whose faults the test chooses.
type environment struct {
	t           *testing.T
	pool        *pgxpool.Pool
	databaseURL string
	providerURL string
	// workerURL belongs to the worker that was started last.
	workerURL string

	mutex    sync.Mutex
	arrivals []arrival
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *statusRecorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func startEnvironment(t *testing.T, peopleCount int, channels ...string) *environment {
	t.Helper()
	databaseURL := testdatabase.Create(t)
	pool, err := pgxpool.New(t.Context(), databaseURL)
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	t.Cleanup(pool.Close)
	if _, err := postgres.Migrate(t.Context(), pool); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	testdatabase.InsertDeliveries(t, pool, peopleCount, channels...)

	handler := mockprovider.NewHandler(mockprovider.NewMessageStore(pool), mockprovider.NewRateLimiter(providerRateLimit, time.Now),
		mockprovider.NewFaultSelector(mockprovider.FaultRates{}, func() float64 { return 0 }),
		mockprovider.Timing{FaultDelay: faultDelay, StoreTimeout: testTimeout, Now: time.Now, Sleep: time.Sleep}, slog.New(slog.DiscardHandler))
	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)
	handler.RegisterTestRoutes(mux)
	env := &environment{t: t, pool: pool, databaseURL: databaseURL}
	server := httptest.NewServer(env.recordArrivals(mux))
	t.Cleanup(server.Close)
	env.providerURL = server.URL
	return env
}

func (e *environment) recordArrivals(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/messages" {
			next.ServeHTTP(w, r)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			// The worker held the message back after the headers had left.
			return
		}
		received := arrival{at: time.Now(), idempotencyKey: r.Header.Get("Idempotency-Key")}
		var message mockprovider.Message
		_ = json.Unmarshal(body, &message)
		received.channel = message.Channel
		e.mutex.Lock()
		index := len(e.arrivals)
		e.arrivals = append(e.arrivals, received)
		e.mutex.Unlock()

		r.Body = io.NopCloser(bytes.NewReader(body))
		recorder := &statusRecorder{ResponseWriter: w}
		next.ServeHTTP(recorder, r)
		e.mutex.Lock()
		defer e.mutex.Unlock()
		e.arrivals[index].status, e.arrivals[index].answeredAt = recorder.status, time.Now()
	})
}

func (e *environment) listArrivals() []arrival {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	return slices.Clone(e.arrivals)
}

func (e *environment) queueFaults(faults ...mockprovider.Fault) {
	e.t.Helper()
	for _, fault := range faults {
		response, err := http.Post(e.providerURL+"/test/faults", "application/json", strings.NewReader(`{"fault": "`+string(fault)+`"}`))
		if err != nil {
			e.t.Fatalf("queue %s: %v", fault, err)
		}
		response.Body.Close()
		if response.StatusCode != http.StatusNoContent {
			e.t.Fatalf("queue %s = %d", fault, response.StatusCode)
		}
	}
}

func (e *environment) execute(statement string, arguments ...any) {
	e.t.Helper()
	if _, err := e.pool.Exec(e.t.Context(), statement, arguments...); err != nil {
		e.t.Fatalf("%s: %v", statement, err)
	}
}

func (e *environment) readTexts(query string) []string {
	e.t.Helper()
	rows, _ := e.pool.Query(e.t.Context(), query)
	texts, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		e.t.Fatalf("%s: %v", query, err)
	}
	return texts
}

func (e *environment) expectTexts(description, query string, expected ...string) {
	e.t.Helper()
	if texts := e.readTexts(query); !slices.Equal(texts, expected) {
		e.t.Errorf("%s = %q, want %q", description, texts, expected)
	}
}

// startWorker returns a function that stops the worker like SIGTERM and waits for its end.
func (e *environment) startWorker() (stop func()) {
	e.t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		e.t.Fatalf("listen: %v", err)
	}
	e.workerURL = "http://" + listener.Addr().String()
	settings := config.WorkerConfig{
		DatabaseURL: e.databaseURL, ReadinessTimeout: testTimeout, ShutdownTimeout: testTimeout, StoreTimeout: testTimeout, FinalCheckTimeout: testTimeout,
		ProviderURL: e.providerURL, ProviderTimeout: testTimeout, SendRatePerSecond: 90, SlotTolerance: 100 * time.Millisecond,
		ClaimBatchSize: 10, PollInterval: 20 * time.Millisecond, LeaseDuration: testTimeout,
		Retry: config.RetryConfig{MaxAttempts: 5, BaseDelay: 20 * time.Millisecond, MaxDelay: 100 * time.Millisecond, SendPeriod: time.Hour},
	}
	ctx, cancel := context.WithCancel(e.t.Context())
	serveResult := make(chan error, 1)
	go func() { serveResult <- serve(ctx, settings, slog.New(slog.DiscardHandler), listener) }()
	stop = sync.OnceFunc(func() {
		cancel()
		select {
		case err := <-serveResult:
			if err != nil {
				e.t.Errorf("serve returned an error after a clean stop: %v", err)
			}
		case <-time.After(testTimeout):
			e.t.Error("the worker did not stop")
		}
	})
	e.t.Cleanup(stop)
	return stop
}

func (e *environment) await(description string, isMet func() bool) {
	e.t.Helper()
	deadline := time.Now().Add(testTimeout)
	for !isMet() {
		if time.Now().After(deadline) {
			e.t.Fatalf("not reached: %s", description)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func (e *environment) awaitEmptyQueue(channels string) {
	e.t.Helper()
	e.await("every delivery on "+channels+" has a final status", func() bool {
		return len(e.readTexts("SELECT id::text FROM deliveries WHERE status IN ('queued', 'sending') AND channel = ANY ('{"+channels+"}')")) == 0
	})
}

const (
	statusCountsQuery = "SELECT concat_ws(' ', channel, status, status_reason, count(*)) FROM deliveries GROUP BY channel, status, status_reason ORDER BY 1"
	attemptsQuery     = `SELECT concat_ws(' ', attempt_number, coalesce(outcome, 'none'))
		FROM delivery_attempts JOIN deliveries d ON d.id = delivery_id ORDER BY d.user_id, attempt_number`
	acceptedPeopleQuery = "SELECT recipient_address FROM mock_provider.messages ORDER BY 1"
)

func TestSeveralWorkersSendEveryMessageOnceWithinTheLimit(t *testing.T) {
	const workerCount = 3
	env := startEnvironment(t, 200, "sms", "email")
	env.execute("UPDATE channel_consents SET is_granted = false WHERE channel = 'sms' AND user_id <= 20")
	for range 3 {
		env.queueFaults(mockprovider.FaultUnavailable, mockprovider.FaultDropAfterAccept, mockprovider.FaultDelay)
	}
	env.queueFaults(mockprovider.FaultRateLimitedSeconds, mockprovider.FaultUnavailable, mockprovider.FaultRateLimitedDate)
	for range workerCount {
		env.startWorker()
	}
	env.awaitEmptyQueue("sms,email")

	env.expectTexts("statuses", statusCountsQuery, "email sent 200", "sms sent 180", "sms skipped consentWithdrawn 20")
	// The provider has exactly the messages that we call sent, one for each person and channel.
	env.expectTexts("messages at the provider that do not match ours", `
		SELECT coalesce(m.idempotency_key, d.id::text) FROM mock_provider.messages m
		FULL JOIN (SELECT * FROM deliveries WHERE status = 'sent') d
		ON (d.id::text, d.recipient_address, d.channel, d.body) = (m.idempotency_key, m.recipient_address, m.channel, m.body)
		WHERE m.idempotency_key IS NULL OR d.id IS NULL`)
	env.expectTexts("people with two messages on a channel", `
		SELECT recipient_address FROM mock_provider.messages GROUP BY recipient_address, channel HAVING count(*) > 1`)

	arrivals := env.listArrivals()
	for _, channel := range []delivery.Channel{delivery.ChannelSMS, delivery.ChannelEmail} {
		expectLimitKept(t, slices.DeleteFunc(slices.Clone(arrivals), func(received arrival) bool { return received.channel != channel }))
	}
}

// expectLimitKept checks the arrivals of one channel, in order.
func expectLimitKept(t *testing.T, arrivals []arrival) {
	t.Helper()
	busiest := 0
	for first := range arrivals {
		last := first
		for last < len(arrivals) && arrivals[last].at.Sub(arrivals[first].at) < time.Second {
			last++
		}
		busiest = max(busiest, last-first)
	}
	if busiest > providerRateLimit {
		t.Errorf("%s: %d requests arrived within a second", arrivals[0].channel, busiest)
	}
	// Requests that were already on their way when the answer came cannot be called back.
	const onTheWay = 150 * time.Millisecond
	for _, limited := range arrivals {
		if limited.status != http.StatusTooManyRequests {
			continue
		}
		for _, received := range arrivals {
			if wait := received.at.Sub(limited.answeredAt); wait > onTheWay && wait < time.Second {
				t.Errorf("%s: a request arrived %v after a 429 with a pause of one second", received.channel, wait)
			}
		}
	}
}

func TestCrashedWorkersLeaveNothingBehind(t *testing.T) {
	env := startEnvironment(t, 3, "sms")
	// The third person's delivery has one attempt left.
	env.execute(`INSERT INTO delivery_attempts (delivery_id, attempt_number, outcome)
		SELECT id, i, 'notReached' FROM deliveries CROSS JOIN generate_series(1, 4) AS i WHERE user_id = 3`)
	retry := delivery.RetryPolicy{MaxAttempts: 5, BaseDelay: time.Second, MaxDelay: time.Second, SendPeriod: time.Hour}
	crashed := postgres.NewDeliveryStore(env.pool, postgres.DeliverySettings{LeaseDuration: crashedLease, SlotInterval: time.Millisecond, Retry: retry})
	assignments, err := crashed.Claim(t.Context(), delivery.ChannelSMS, 3)
	if err != nil || len(assignments) != 3 {
		t.Fatalf("Claim = %v, %v", assignments, err)
	}
	for _, assignment := range assignments {
		// The first person's delivery was only claimed.
		if assignment.Message.UserID == 1 {
			continue
		}
		if _, decision, err := crashed.BeginAttempt(t.Context(), assignment); err != nil || decision.Status != delivery.StatusSending {
			t.Fatalf("BeginAttempt = %+v, %v", decision, err)
		}
		if assignment.Message.UserID == 2 {
			client := provider.NewClient(env.providerURL, testTimeout, slog.New(slog.DiscardHandler))
			if result, err := client.Send(t.Context(), assignment, func() bool { return true }); err != nil || result.Outcome != delivery.OutcomeAccepted {
				t.Fatalf("Send = %+v, %v", result, err)
			}
		}
	}

	env.startWorker()
	env.awaitEmptyQueue("sms")
	env.expectTexts("statuses", "SELECT concat_ws(' ', status, status_reason) FROM deliveries ORDER BY user_id",
		"sent", "sent", "unknown attemptsExhausted")
	env.expectTexts("attempts", attemptsQuery,
		"1 accepted", "1 none", "2 accepted", "1 notReached", "2 notReached", "3 notReached", "4 notReached", "5 none")
	env.expectTexts("people at the provider", acceptedPeopleQuery, "+905000000001", "+905000000002")
}

func TestAnswersThatAlwaysGetLostEndAsUnknown(t *testing.T) {
	env := startEnvironment(t, 1, "sms")
	env.queueFaults(slices.Repeat([]mockprovider.Fault{mockprovider.FaultDropAfterAccept}, 5)...)
	env.startWorker()
	env.awaitEmptyQueue("sms")
	env.expectTexts("statuses", statusCountsQuery, "sms unknown attemptsExhausted 1")
	env.expectTexts("people at the provider", acceptedPeopleQuery, "+905000000001")
	arrivals := env.listArrivals()
	if len(arrivals) != 5 {
		t.Errorf("requests = %d, want 5", len(arrivals))
	}
	for _, received := range arrivals {
		if received.idempotencyKey != arrivals[0].idempotencyKey {
			t.Error("a repeat has a different key")
		}
	}
}

func TestClosedProviderEndsAsFailed(t *testing.T) {
	env := startEnvironment(t, 1, "sms")
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	env.providerURL = closed.URL
	env.startWorker()
	env.awaitEmptyQueue("sms")
	env.expectTexts("statuses", statusCountsQuery, "sms failed attemptsExhausted 1")
	env.expectTexts("attempts", attemptsQuery, "1 notReached", "2 notReached", "3 notReached", "4 notReached", "5 notReached")
}

func TestPausedChannelDoesNotStopTheOther(t *testing.T) {
	env := startEnvironment(t, 5, "sms", "email")
	env.execute("UPDATE channel_limits SET paused_until = now() + interval '1 hour' WHERE channel = 'sms'")
	env.startWorker()
	env.awaitEmptyQueue("email")
	env.expectTexts("statuses", statusCountsQuery, "email sent 5", "sms queued 5")
}

// interferingQueue lets the world change right after the worker has begun an attempt.
type interferingQueue struct {
	*postgres.DeliveryStore
	afterBegin func()
}

func (q interferingQueue) BeginAttempt(ctx context.Context, assignment delivery.Assignment) (delivery.Attempt, delivery.Decision, error) {
	attempt, decision, err := q.DeliveryStore.BeginAttempt(ctx, assignment)
	q.afterBegin()
	return attempt, decision, err
}

func TestChangeAfterTheBeginStillStopsTheMessage(t *testing.T) {
	testCases := map[string]struct{ change, expectedStatus string }{
		"consent withdrawn": {"UPDATE channel_consents SET is_granted = false", "sms skipped consentWithdrawn 1"},
		"channel paused":    {"UPDATE channel_limits SET paused_until = now() + interval '1 hour'", "sms queued 1"},
	}
	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			env := startEnvironment(t, 1, "sms")
			retry := delivery.RetryPolicy{MaxAttempts: 5, BaseDelay: time.Second, MaxDelay: time.Second, SendPeriod: time.Hour}
			store := postgres.NewDeliveryStore(env.pool, postgres.DeliverySettings{
				LeaseDuration: testTimeout, SlotInterval: time.Millisecond, SlotTolerance: testTimeout, Retry: retry,
			})
			hasChanged := make(chan struct{})
			queue := interferingQueue{DeliveryStore: store, afterBegin: sync.OnceFunc(func() {
				env.execute(testCase.change)
				close(hasChanged)
			})}
			dispatcher := dispatch.NewDispatcher(queue, provider.NewClient(env.providerURL, testTimeout, slog.New(slog.DiscardHandler)),
				dispatch.Settings{
					Channels: []delivery.Channel{delivery.ChannelSMS}, BatchSize: 1, PollInterval: time.Millisecond,
					StoreTimeout: testTimeout, FinalCheckTimeout: testTimeout, Retry: retry,
				}, func() float64 { return 0 }, slog.New(slog.DiscardHandler))
			ctx, stop := context.WithCancel(t.Context())
			defer stop()
			go dispatcher.Run(ctx)

			select {
			case <-hasChanged:
			case <-time.After(testTimeout):
				t.Fatal("no attempt began")
			}
			env.await("the message has its expected status", func() bool {
				return len(env.listArrivals()) > 0 || slices.Equal(env.readTexts(statusCountsQuery), []string{testCase.expectedStatus})
			})
			if count := len(env.listArrivals()); count != 0 {
				t.Errorf("requests = %d, want 0", count)
			}
			env.expectTexts("attempts", attemptsQuery)
		})
	}
}

// The pause must not depend on what happens to the message that got the 429.
func TestRateLimitWithoutRetryAfterPausesTheChannelForAnExpiredMessage(t *testing.T) {
	env := startEnvironment(t, 1, "sms")
	env.execute("UPDATE campaigns SET approved_at = now() - interval '2 hours'")
	limiting := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTooManyRequests) }))
	defer limiting.Close()
	env.providerURL = limiting.URL
	env.startWorker()
	env.awaitEmptyQueue("sms")
	env.expectTexts("statuses", statusCountsQuery, "sms failed deadlineExceeded 1")
	// The shortest first wait is half of the base delay, 10 ms.
	env.expectTexts("channels with a pause", `SELECT l.channel FROM channel_limits l JOIN deliveries d ON d.channel = l.channel
		JOIN delivery_attempts a ON a.delivery_id = d.id WHERE l.paused_until > a.started_at + interval '10 ms'`, "sms")
}

func TestWorkerCountsItsResults(t *testing.T) {
	env := startEnvironment(t, 3, "sms")
	env.execute("UPDATE channel_consents SET is_granted = false WHERE user_id = 3")
	env.queueFaults(mockprovider.FaultRateLimitedSeconds, mockprovider.FaultUnavailable)
	env.startWorker()
	env.awaitEmptyQueue("sms")

	response, err := http.Get(env.workerURL + "/metrics")
	if err != nil {
		t.Fatalf("GET /metrics: %v", err)
	}
	defer response.Body.Close()
	metricsText, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read the metrics: %v", err)
	}
	for _, expected := range []string{
		`composer_deliveries_finished_total{channel="sms",status="sent"} 2`,
		`composer_deliveries_finished_total{channel="sms",status="skipped"} 1`,
		`composer_provider_attempts_total{channel="sms",outcome="rateLimited"} 1`,
		`composer_provider_attempts_total{channel="sms",outcome="uncertain"} 1`,
		`composer_provider_attempts_total{channel="sms",outcome="accepted"} 2`,
		`composer_delivery_retries_total{channel="sms"} 2`,
		`composer_provider_request_duration_seconds_count{channel="sms"} 4`,
	} {
		if !strings.Contains(string(metricsText), expected+"\n") {
			t.Errorf("metrics have no %q", expected)
		}
	}
}

func TestStoppedWorkerFinishesWhatItBegan(t *testing.T) {
	env := startEnvironment(t, 100, "sms")
	env.queueFaults(mockprovider.FaultDelay)
	stop := env.startWorker()
	env.await("the first request arrives", func() bool { return len(env.listArrivals()) > 0 })
	stop()

	arrivalCount := len(env.listArrivals())
	if arrivalCount == 100 {
		t.Error("the worker sent everything before it stopped")
	}
	if delayed := env.listArrivals()[0]; delayed.answeredAt.Sub(delayed.at) < faultDelay || delayed.status != http.StatusAccepted {
		t.Errorf("first request = %+v, want a late answer", delayed)
	}
	env.expectTexts("deliveries that are neither sent nor queued", "SELECT status FROM deliveries WHERE status NOT IN ('sent', 'queued')")
	sentCount := len(env.readTexts("SELECT id::text FROM deliveries WHERE status = 'sent'"))
	acceptedCount := len(env.readTexts("SELECT outcome FROM delivery_attempts WHERE outcome = 'accepted'"))
	attemptCount := len(env.readTexts("SELECT delivery_id::text FROM delivery_attempts"))
	if sentCount != arrivalCount || acceptedCount != arrivalCount || attemptCount != arrivalCount {
		t.Errorf("sent = %d, accepted = %d, attempts = %d, want %d of each", sentCount, acceptedCount, attemptCount, arrivalCount)
	}

	env.startWorker()
	env.awaitEmptyQueue("sms")
	env.expectTexts("statuses", statusCountsQuery, "sms sent 100")
}
