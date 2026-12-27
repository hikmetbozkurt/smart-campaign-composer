package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/postgres"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/config"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/testdatabase"
)

const testTimeout = 10 * time.Second

func TestServeOpensTestToolsOnlyWhenAsked(t *testing.T) {
	databaseURL := testdatabase.Create(t)
	pool, err := pgxpool.New(t.Context(), databaseURL)
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	defer pool.Close()
	if _, err := postgres.Migrate(t.Context(), pool); err != nil {
		t.Fatalf("Migrate: %v", err)
	}

	for hasTestTools, expectedToolStatus := range map[bool]int{false: http.StatusNotFound, true: http.StatusOK} {
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatalf("listen: %v", err)
		}
		settings := config.MockProviderConfig{
			DatabaseURL: databaseURL, ReadinessTimeout: testTimeout, ShutdownTimeout: testTimeout, StoreTimeout: testTimeout,
			RateLimitPerSecond: 100, HasTestTools: hasTestTools,
		}
		ctx, stop := context.WithCancel(t.Context())
		defer stop()
		serveResult := make(chan error, 1)
		go func() { serveResult <- serve(ctx, settings, slog.New(slog.DiscardHandler), listener) }()

		address := "http://" + listener.Addr().String()
		message := `{"channel": "sms", "to": "+905000000001", "subject": null, "body": "Merhaba"}`
		expectStatus(t, http.MethodGet, address+"/readyz", "", http.StatusOK)
		expectStatus(t, http.MethodPost, address+"/messages", message, http.StatusAccepted)
		expectStatus(t, http.MethodGet, address+"/test/messages", "", expectedToolStatus)
		expectStatus(t, http.MethodGet, address+"/test/requests", "", expectedToolStatus)

		stop()
		select {
		case err := <-serveResult:
			if err != nil {
				t.Errorf("serve returned an error after a clean stop: %v", err)
			}
		case <-time.After(testTimeout):
			t.Fatal("serve did not stop after its context was cancelled")
		}
	}
}

func expectStatus(t *testing.T, method, address, body string, expected int) {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), method, address, strings.NewReader(body))
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	request.Header.Set("Idempotency-Key", "a")
	client := http.Client{Timeout: testTimeout}
	response, err := client.Do(request)
	if err != nil {
		t.Fatalf("%s %s: %v", method, address, err)
	}
	response.Body.Close()
	if response.StatusCode != expected {
		t.Errorf("%s %s = %d, want %d", method, address, response.StatusCode, expected)
	}
}
