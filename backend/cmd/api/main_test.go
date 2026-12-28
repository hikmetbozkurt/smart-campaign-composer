package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/postgres"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/seed"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/config"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/fakeclaude"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/testdatabase"
)

const (
	unreachableDatabaseURL = "postgres://nobody@127.0.0.1:1/none"
	testTimeout            = 10 * time.Second
	exampleBrief           = "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara " +
		"%30 indirim hatırlatması gönder. Samimi ama kısa olsun."
)

func startServer(t *testing.T, databaseURL string, claudeSettings config.ClaudeConfig) (address string, stop context.CancelFunc, serveResult <-chan error) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	settings := config.Config{
		AllowedHosts:          []string{"127.0.0.1"},
		DatabaseURL:           databaseURL,
		ReadinessTimeout:      testTimeout,
		ShutdownTimeout:       testTimeout,
		SimilarCampaignPeriod: time.Hour,
		ProgressInterval:      time.Second,
		LLMMaxAttempts:        1,
		LLMSegmentTimeout:     testTimeout,
		LLMContentTimeout:     testTimeout,
		LLMAnswerLifetime:     time.Hour,
		Claude:                claudeSettings,
	}
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	result := make(chan error, 1)
	go func() { result <- serve(ctx, settings, slog.New(slog.DiscardHandler), listener) }()
	return "http://" + listener.Addr().String(), cancel, result
}

func TestServeReportsReadinessAndShutsDown(t *testing.T) {
	testCases := []struct {
		name           string
		databaseURL    string
		expectedStatus int
	}{
		{"real database", testdatabase.Create(t), http.StatusOK},
		{"unreachable database", unreachableDatabaseURL, http.StatusServiceUnavailable},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			address, stop, serveResult := startServer(t, testCase.databaseURL, config.ClaudeConfig{})
			client := http.Client{Timeout: testTimeout}
			response, err := client.Get(address + "/readyz")
			if err != nil {
				t.Fatalf("request readiness: %v", err)
			}
			response.Body.Close()
			if response.StatusCode != testCase.expectedStatus {
				t.Errorf("readiness status = %d, want %d", response.StatusCode, testCase.expectedStatus)
			}

			stop()
			select {
			case err := <-serveResult:
				if err != nil {
					t.Errorf("serve returned an error after a clean stop: %v", err)
				}
			case <-time.After(testTimeout):
				t.Fatal("serve did not stop after its context was cancelled")
			}
		})
	}
}

func TestMetricsWorkWithoutTheDatabase(t *testing.T) {
	const queueMetric = `composer_queue_waiting{channel="sms"} 0`
	for databaseURL, hasQueue := range map[string]bool{createSeededDatabase(t): true, unreachableDatabaseURL: false} {
		address, _, _ := startServer(t, databaseURL, config.ClaudeConfig{})
		client := http.Client{Timeout: testTimeout}
		response, err := client.Get(address + "/metrics")
		if err != nil {
			t.Fatalf("GET /metrics: %v", err)
		}
		metricsText, err := io.ReadAll(response.Body)
		response.Body.Close()
		if err != nil || response.StatusCode != http.StatusOK || !strings.Contains(string(metricsText), "go_goroutines ") ||
			strings.Contains(string(metricsText), queueMetric) != hasQueue {
			t.Errorf("metrics with a database %t = %d, %v, %s", hasQueue, response.StatusCode, err, metricsText)
		}
	}
}

func createSeededDatabase(t *testing.T) string {
	t.Helper()
	databaseURL := testdatabase.Create(t)
	pool, err := pgxpool.New(t.Context(), databaseURL)
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	defer pool.Close()
	if _, err := postgres.Migrate(t.Context(), pool); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	generate := func() seed.Dataset { return seed.Generate(time.Now()) }
	if _, err := postgres.NewSeedStore(pool).InsertIfEmpty(t.Context(), generate); err != nil {
		t.Fatalf("InsertIfEmpty: %v", err)
	}
	return databaseURL
}

// The path of the marketer on a clean installation, with the real wiring and the mock LLM.
func TestExampleBriefFindsItsAudience(t *testing.T) {
	address, _, _ := startServer(t, createSeededDatabase(t), config.ClaudeConfig{})

	var created struct{ ID string }
	postJSON(t, address+"/api/campaigns", map[string]any{"brief": exampleBrief}, &created)
	var generated struct {
		Audience struct{ Matched, SMS, Email int }
	}
	postJSON(t, address+"/api/campaigns/"+created.ID+"/segment", map[string]any{"version": 1}, &generated)
	// The numbers of docs/architecture.md, section 9.
	if audience := generated.Audience; audience.Matched != 791 || audience.SMS != 591 || audience.Email != 676 {
		t.Errorf("audience = %+v, want 791 people, 591 by SMS and 676 by email", audience)
	}

	streamText := postForText(t, address+"/api/campaigns/"+created.ID+"/content", map[string]any{"version": 2})
	_, completedJSON, isCompleted := strings.Cut(streamText, "event: completed\ndata: ")
	if !isCompleted || strings.Count(streamText, "event: delta\n") < 10 {
		t.Fatalf("content stream = %s", streamText)
	}
	var completed struct {
		LimitReport struct {
			SMS, EmailSubject struct{ Checked, Exceeding int }
		}
		ApprovalBlockers []string
		Warnings         []any
	}
	if err := json.Unmarshal([]byte(completedJSON), &completed); err != nil {
		t.Fatalf("read the completed campaign: %v", err)
	}
	if report := completed.LimitReport; report.SMS.Checked != 591 || report.EmailSubject.Checked != 676 ||
		len(completed.ApprovalBlockers) != 0 || len(completed.Warnings) != 0 {
		t.Errorf("completed campaign = %+v", completed)
	}
}

// The same brief is paid once, "generate again" is paid again, and a failure never brings an answer of the mock.
func TestClaudeIsAskedOnlyWhenItIsNeeded(t *testing.T) {
	const (
		ruleAnswer = `{"outcome": "segment", "conditions": [{"field": "city", "operator": "in", "values": ["Ankara"]}],
			"unsupportedRequests": [], "clarificationQuestion": null}`
		contentAnswer = `{"smsBody": "Merhaba {{first_name}}", "emailSubject": "Konu", "emailBody": "Metin"}`
	)
	answerWith := func(text string) fakeclaude.Reply {
		return fakeclaude.Reply{Text: text, StopReason: fakeclaude.StopEndTurn}
	}
	server := fakeclaude.Start(t, answerWith(ruleAnswer), answerWith(contentAnswer), answerWith(contentAnswer),
		fakeclaude.Reply{HTTPStatus: http.StatusServiceUnavailable})
	address, _, _ := startServer(t, createSeededDatabase(t), config.ClaudeConfig{APIKey: "test-key", BaseURL: server.URL,
		Model: "test-model", MaxTokens: 1000, MaxRetries: 1, DailyRequestLimit: 10, SegmentEffort: "medium", ContentEffort: "low"})
	expectRequests := func(expected int) {
		t.Helper()
		if requestCount := len(server.Requests()); requestCount != expected {
			t.Fatalf("requests to Claude = %d, want %d", requestCount, expected)
		}
	}

	var lastPath string
	for range 2 {
		var created struct{ ID string }
		postJSON(t, address+"/api/campaigns", map[string]any{"brief": exampleBrief}, &created)
		path := address + "/api/campaigns/" + created.ID
		var generated struct {
			Segment struct{ Description string }
		}
		postJSON(t, path+"/segment", map[string]any{"version": 1}, &generated)
		if generated.Segment.Description != "Şehir: Ankara." {
			t.Errorf("segment = %+v, want the one from Claude", generated)
		}
		streamText := postForText(t, path+"/content", map[string]any{"version": 2})
		if !strings.Contains(streamText, "event: delta\n") || !strings.Contains(streamText, "event: completed\n") {
			t.Errorf("content stream = %s", streamText)
		}
		expectRequests(2)
		lastPath = path
	}

	postForText(t, lastPath+"/content", map[string]any{"version": 3})
	expectRequests(3)

	response, err := http.Post(lastPath+"/segment", "application/json", strings.NewReader(`{"version": 4}`))
	if err != nil {
		t.Fatalf("POST segment: %v", err)
	}
	defer response.Body.Close()
	if body, _ := io.ReadAll(response.Body); response.StatusCode != http.StatusBadGateway || !strings.Contains(string(body), "llmUnavailable") {
		t.Errorf("status %d, body %s, want llmUnavailable", response.StatusCode, body)
	}
	expectRequests(5)

	metricsResponse, err := http.Get(address + "/metrics")
	if err != nil {
		t.Fatalf("GET /metrics: %v", err)
	}
	defer metricsResponse.Body.Close()
	metricsText, _ := io.ReadAll(metricsResponse.Body)
	for _, expected := range []string{
		`composer_llm_request_duration_seconds_count{call="segment",result="answered"} 1`,
		`composer_llm_request_duration_seconds_count{call="content",result="answered"} 2`,
		// The retries of the client belong to one request.
		`composer_llm_request_duration_seconds_count{call="segment",result="failed"} 1`,
	} {
		if !strings.Contains(string(metricsText), expected+"\n") {
			t.Errorf("metrics have no %q", expected)
		}
	}
}

func TestSystemTellsWhichLLMRuns(t *testing.T) {
	expectedBodies := map[string]config.ClaudeConfig{
		`{"llmMode":"mock","llmModel":null}`:           {},
		`{"llmMode":"claude","llmModel":"test-model"}`: {APIKey: "test-key", BaseURL: "http://localhost", Model: "test-model"},
	}
	for expected, claudeSettings := range expectedBodies {
		address, _, _ := startServer(t, unreachableDatabaseURL, claudeSettings)
		client := http.Client{Timeout: testTimeout}
		response, err := client.Get(address + "/api/system")
		if err != nil {
			t.Fatalf("GET /api/system: %v", err)
		}
		body, err := io.ReadAll(response.Body)
		response.Body.Close()
		if err != nil || strings.TrimSpace(string(body)) != expected {
			t.Errorf("system = %s, %v, want %s", body, err, expected)
		}
	}
}

func TestServeRefusesAnotherWebsite(t *testing.T) {
	address, _, _ := startServer(t, unreachableDatabaseURL, config.ClaudeConfig{})
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, address+"/api/system", nil)
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	request.Host = "evil.example"
	client := http.Client{Timeout: testTimeout}
	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("GET /api/system: %v", err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusForbidden {
		t.Errorf("status = %d, want %d", response.StatusCode, http.StatusForbidden)
	}
}

func postJSON(t *testing.T, address string, request, result any) {
	t.Helper()
	if err := json.Unmarshal([]byte(postForText(t, address, request)), result); err != nil {
		t.Fatalf("read the response of %s: %v", address, err)
	}
}

// postForText returns the whole response as text.
func postForText(t *testing.T, address string, request any) string {
	t.Helper()
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	client := http.Client{Timeout: testTimeout}
	response, err := client.Post(address, "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("POST %s: %v", address, err)
	}
	defer response.Body.Close()
	responseText, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode >= http.StatusBadRequest {
		t.Fatalf("POST %s: status %d, %v", address, response.StatusCode, err)
	}
	return string(responseText)
}
