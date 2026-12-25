package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/config"
)

const (
	testDatabaseVariable   = "TEST_DATABASE_URL"
	unreachableDatabaseURL = "postgres://nobody@127.0.0.1:1/none"
	testTimeout            = 10 * time.Second
)

func TestServeReportsReadinessAndShutsDown(t *testing.T) {
	databaseURL := os.Getenv(testDatabaseVariable)
	if databaseURL == "" {
		t.Fatalf("%s is not set; run the tests with make test", testDatabaseVariable)
	}
	testCases := []struct {
		name           string
		databaseURL    string
		expectedStatus int
	}{
		{"real database", databaseURL, http.StatusOK},
		{"unreachable database", unreachableDatabaseURL, http.StatusServiceUnavailable},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			listener, err := net.Listen("tcp", "127.0.0.1:0")
			if err != nil {
				t.Fatalf("listen: %v", err)
			}
			settings := config.Config{
				DatabaseURL:      testCase.databaseURL,
				ReadinessTimeout: testTimeout,
				ShutdownTimeout:  testTimeout,
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			serveResult := make(chan error, 1)
			go func() { serveResult <- serve(ctx, settings, slog.New(slog.DiscardHandler), listener) }()

			client := http.Client{Timeout: testTimeout}
			response, err := client.Get("http://" + listener.Addr().String() + "/readyz")
			if err != nil {
				t.Fatalf("request readiness: %v", err)
			}
			response.Body.Close()
			if response.StatusCode != testCase.expectedStatus {
				t.Errorf("readiness status = %d, want %d", response.StatusCode, testCase.expectedStatus)
			}

			cancel()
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
