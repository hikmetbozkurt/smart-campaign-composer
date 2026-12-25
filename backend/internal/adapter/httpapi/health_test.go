package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type pingFunc func(ctx context.Context) error

func (ping pingFunc) Ping(ctx context.Context) error { return ping(ctx) }

func requestHealth(database DatabasePinger, readinessTimeout time.Duration, path string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	NewHealthHandler(database, readinessTimeout, slog.New(slog.DiscardHandler)).RegisterRoutes(mux)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	return recorder
}

func TestHealthEndpoints(t *testing.T) {
	reachable := pingFunc(func(context.Context) error { return nil })
	unreachable := pingFunc(func(context.Context) error { return errors.New("secret-host refused the connection") })
	hanging := pingFunc(func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	})

	testCases := []struct {
		name           string
		database       DatabasePinger
		path           string
		expectedStatus int
		expectedBody   string
	}{
		{"alive while the database is down", unreachable, "/healthz", http.StatusOK, `{"status":"alive"}`},
		{"ready", reachable, "/readyz", http.StatusOK, `{"status":"ready"}`},
		{"not ready while the database is down", unreachable, "/readyz", http.StatusServiceUnavailable, `{"status":"databaseUnavailable"}`},
		{"not ready when the database hangs", hanging, "/readyz", http.StatusServiceUnavailable, `{"status":"databaseUnavailable"}`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			recorder := requestHealth(testCase.database, 10*time.Millisecond, testCase.path)
			if recorder.Code != testCase.expectedStatus {
				t.Errorf("status = %d, want %d", recorder.Code, testCase.expectedStatus)
			}
			if body := strings.TrimSpace(recorder.Body.String()); body != testCase.expectedBody {
				t.Errorf("body = %s, want %s", body, testCase.expectedBody)
			}
		})
	}
}
