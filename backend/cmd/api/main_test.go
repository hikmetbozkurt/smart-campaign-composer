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
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/testdatabase"
)

const (
	unreachableDatabaseURL = "postgres://nobody@127.0.0.1:1/none"
	testTimeout            = 10 * time.Second
)

func startServer(t *testing.T, databaseURL string) (address string, stop context.CancelFunc, serveResult <-chan error) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	settings := config.Config{
		DatabaseURL:      databaseURL,
		ReadinessTimeout: testTimeout,
		ShutdownTimeout:  testTimeout,
		LLMMaxAttempts:   1,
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
			address, stop, serveResult := startServer(t, testCase.databaseURL)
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

// The path of the marketer on a clean installation, with the real wiring and the mock LLM.
func TestExampleBriefFindsItsAudience(t *testing.T) {
	const exampleBrief = "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara " +
		"%30 indirim hatırlatması gönder. Samimi ama kısa olsun."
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
	address, _, _ := startServer(t, databaseURL)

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
