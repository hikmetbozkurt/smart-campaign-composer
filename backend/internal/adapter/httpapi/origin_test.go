package httpapi

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOnlyOwnPagesReachTheAPI(t *testing.T) {
	ownPage := map[string]string{"Origin": "http://localhost:8080", "Sec-Fetch-Site": "same-origin"}
	testCases := map[string]struct {
		method, host   string
		headers        map[string]string
		expectedStatus int
	}{
		"own page":                       {http.MethodPost, "localhost:8080", ownPage, http.StatusNoContent},
		"tool without a browser":         {http.MethodPost, "127.0.0.1:8081", nil, http.StatusNoContent},
		"browser without fetch metadata": {http.MethodPost, "localhost:8080", map[string]string{"Origin": "http://localhost:8080"}, http.StatusNoContent},
		"other website":                  {http.MethodPost, "localhost:8080", map[string]string{"Origin": "https://evil.example", "Sec-Fetch-Site": "cross-site"}, http.StatusForbidden},
		"other website, old browser":     {http.MethodPost, "localhost:8080", map[string]string{"Origin": "https://evil.example"}, http.StatusForbidden},
		"other local application":        {http.MethodPost, "localhost:8080", map[string]string{"Origin": "http://localhost:3000", "Sec-Fetch-Site": "same-site"}, http.StatusForbidden},
		"rebound name, reading":          {http.MethodGet, "evil.example:8080", map[string]string{"Sec-Fetch-Site": "same-origin"}, http.StatusForbidden},
		"rebound name, writing":          {http.MethodPost, "evil.example:8080", map[string]string{"Origin": "http://evil.example:8080", "Sec-Fetch-Site": "same-origin"}, http.StatusForbidden},
		"name that starts like ours":     {http.MethodGet, "localhost.evil.example", nil, http.StatusForbidden},
	}
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	handler := AllowOnlyOwnPages([]string{"localhost", "127.0.0.1"}, slog.New(slog.DiscardHandler), next)
	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			request := httptest.NewRequest(testCase.method, "/api/campaigns", nil)
			request.Host = testCase.host
			for header, value := range testCase.headers {
				request.Header.Set(header, value)
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != testCase.expectedStatus {
				t.Errorf("status = %d, want %d", response.Code, testCase.expectedStatus)
			}
			if response.Code == http.StatusForbidden && !strings.Contains(response.Body.String(), `"originNotAllowed"`) {
				t.Errorf("body = %s", response.Body)
			}
		})
	}
}
