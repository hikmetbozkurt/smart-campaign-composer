package config

import (
	"log/slog"
	"reflect"
	"strings"
	"testing"
	"time"
)

func validEnvironment() map[string]string {
	return map[string]string{
		"HTTP_ADDRESS":            ":8080",
		"DATABASE_URL":            "postgres://localhost/example",
		"LOG_LEVEL":               "warn",
		"READINESS_TIMEOUT":       "2s",
		"SHUTDOWN_TIMEOUT":        "10s",
		"SIMILAR_CAMPAIGN_PERIOD": "24h",
		"PROGRESS_INTERVAL":       "1s",
		"LLM_MAX_ATTEMPTS":        "3",
		"LLM_SEGMENT_TIMEOUT":     "60s",
		"LLM_CONTENT_TIMEOUT":     "120s",
		"LLM_ANSWER_LIFETIME":     "168h",
		"ANTHROPIC_BASE_URL":      "http://localhost",
		"LLM_MODEL":               "example-model",
		"LLM_MAX_TOKENS":          "16000",
		"LLM_MAX_RETRIES":         "2",
		"LLM_DAILY_REQUEST_LIMIT": "100",
		"ALLOWED_HOSTS":           "localhost, 127.0.0.1",
		"LLM_SEGMENT_EFFORT":      "medium",
		"LLM_CONTENT_EFFORT":      "low",
		"MOCK_LLM_FRAGMENT_DELAY": "40ms",
	}
}

func lookupIn(environment map[string]string) func(string) (string, bool) {
	return func(name string) (string, bool) {
		value, isSet := environment[name]
		return value, isSet
	}
}

func TestLoadReadsEverySetting(t *testing.T) {
	environment := validEnvironment()
	environment["ANTHROPIC_API_KEY"] = " example-key\n"
	loaded, err := Load(lookupIn(environment))
	if err != nil {
		t.Fatalf("Load returned an error: %v", err)
	}
	expected := Config{
		HTTPAddress:           ":8080",
		AllowedHosts:          []string{"localhost", "127.0.0.1"},
		DatabaseURL:           "postgres://localhost/example",
		LogLevel:              slog.LevelWarn,
		ReadinessTimeout:      2 * time.Second,
		ShutdownTimeout:       10 * time.Second,
		SimilarCampaignPeriod: 24 * time.Hour,
		ProgressInterval:      time.Second,
		LLMMaxAttempts:        3,
		LLMSegmentTimeout:     time.Minute,
		LLMContentTimeout:     2 * time.Minute,
		LLMAnswerLifetime:     7 * 24 * time.Hour,
		Claude: ClaudeConfig{
			APIKey: "example-key", BaseURL: "http://localhost", Model: "example-model",
			MaxTokens: 16000, MaxRetries: 2, DailyRequestLimit: 100, SegmentEffort: "medium", ContentEffort: "low",
		},
		MockLLMFragmentDelay: 40 * time.Millisecond,
	}
	if !reflect.DeepEqual(loaded, expected) {
		t.Fatalf("Load = %+v, want %+v", loaded, expected)
	}
}

func TestLoadWorksWithoutAnAPIKey(t *testing.T) {
	if loaded, err := Load(lookupIn(validEnvironment())); err != nil || loaded.Claude.APIKey != "" {
		t.Errorf("Load = %+v, %v", loaded, err)
	}
}

func TestLoadReportsEveryMissingSetting(t *testing.T) {
	_, err := Load(lookupIn(nil))
	if err == nil {
		t.Fatal("Load accepted an empty environment")
	}
	for name := range validEnvironment() {
		if !strings.Contains(err.Error(), name+" is required") {
			t.Errorf("error does not mention missing %s: %v", name, err)
		}
	}
}

func TestLoadRejectsInvalidValues(t *testing.T) {
	invalidValues := map[string]string{
		"LOG_LEVEL":               "loud",
		"READINESS_TIMEOUT":       "0s",
		"SHUTDOWN_TIMEOUT":        "soon",
		"LLM_MAX_ATTEMPTS":        "0",
		"LLM_MAX_TOKENS":          "many",
		"LLM_CONTENT_EFFORT":      "huge",
		"MOCK_LLM_FRAGMENT_DELAY": "-1s",
	}
	for name, value := range invalidValues {
		t.Run(name, func(t *testing.T) {
			environment := validEnvironment()
			environment[name] = value
			if _, err := Load(lookupIn(environment)); err == nil || !strings.Contains(err.Error(), name) {
				t.Fatalf("Load error = %v, want one that names %s", err, name)
			}
		})
	}
}

func TestLoadSetup(t *testing.T) {
	loaded, err := LoadSetup(lookupIn(map[string]string{
		"DATABASE_URL":  "postgres://localhost/example",
		"LOG_LEVEL":     "info",
		"SETUP_TIMEOUT": "2m",
	}))
	if err != nil {
		t.Fatalf("LoadSetup returned an error: %v", err)
	}
	expected := SetupConfig{DatabaseURL: "postgres://localhost/example", LogLevel: slog.LevelInfo, Timeout: 2 * time.Minute}
	if loaded != expected {
		t.Fatalf("LoadSetup = %+v, want %+v", loaded, expected)
	}
	if _, err := LoadSetup(lookupIn(nil)); err == nil {
		t.Fatal("LoadSetup accepted an empty environment")
	}
}

func validMockProviderEnvironment() map[string]string {
	return map[string]string{
		"HTTP_ADDRESS":                 ":8080",
		"DATABASE_URL":                 "postgres://localhost/example",
		"LOG_LEVEL":                    "info",
		"READINESS_TIMEOUT":            "2s",
		"SHUTDOWN_TIMEOUT":             "8s",
		"STORE_TIMEOUT":                "5s",
		"RATE_LIMIT_PER_SECOND":        "100",
		"FAULT_DELAY_RATE":             "0.03",
		"FAULT_UNAVAILABLE_RATE":       "0.02",
		"FAULT_RATE_LIMITED_RATE":      "0",
		"FAULT_DROP_AFTER_ACCEPT_RATE": "0.01",
		"FAULT_DELAY":                  "3s",
		"TEST_TOOLS_ENABLED":           "true",
	}
}

func TestLoadMockProvider(t *testing.T) {
	loaded, err := LoadMockProvider(lookupIn(validMockProviderEnvironment()))
	if err != nil {
		t.Fatalf("LoadMockProvider returned an error: %v", err)
	}
	expected := MockProviderConfig{
		HTTPAddress:        ":8080",
		DatabaseURL:        "postgres://localhost/example",
		LogLevel:           slog.LevelInfo,
		ReadinessTimeout:   2 * time.Second,
		ShutdownTimeout:    8 * time.Second,
		StoreTimeout:       5 * time.Second,
		RateLimitPerSecond: 100,
		FaultRates:         FaultRates{Delay: 0.03, Unavailable: 0.02, RateLimited: 0, DropAfterAccept: 0.01},
		FaultDelay:         3 * time.Second,
		HasTestTools:       true,
	}
	if loaded != expected {
		t.Fatalf("LoadMockProvider = %+v, want %+v", loaded, expected)
	}
}

func TestLoadMockProviderRejectsInvalidValues(t *testing.T) {
	invalidValues := []struct{ name, value, expectedProblem string }{
		{"FAULT_DELAY_RATE", "1.5", "FAULT_DELAY_RATE must be"},
		{"FAULT_DELAY_RATE", "-0.1", "FAULT_DELAY_RATE must be"},
		{"FAULT_DELAY_RATE", "NaN", "FAULT_DELAY_RATE must be"},
		{"FAULT_DELAY_RATE", "", "FAULT_DELAY_RATE is required"},
		{"FAULT_DELAY_RATE", "0.98", "together"},
		{"TEST_TOOLS_ENABLED", "yes", "TEST_TOOLS_ENABLED must be"},
		{"TEST_TOOLS_ENABLED", "", "TEST_TOOLS_ENABLED is required"},
	}
	for _, testCase := range invalidValues {
		t.Run(testCase.name+"="+testCase.value, func(t *testing.T) {
			environment := validMockProviderEnvironment()
			environment[testCase.name] = testCase.value
			if _, err := LoadMockProvider(lookupIn(environment)); err == nil || !strings.Contains(err.Error(), testCase.expectedProblem) {
				t.Fatalf("error = %v, want one with %q", err, testCase.expectedProblem)
			}
		})
	}
}

func validWorkerEnvironment() map[string]string {
	return map[string]string{
		"HTTP_ADDRESS":         ":8080",
		"DATABASE_URL":         "postgres://localhost/example",
		"LOG_LEVEL":            "info",
		"READINESS_TIMEOUT":    "2s",
		"SHUTDOWN_TIMEOUT":     "8s",
		"STORE_TIMEOUT":        "3s",
		"FINAL_CHECK_TIMEOUT":  "50ms",
		"PROVIDER_URL":         "http://localhost",
		"PROVIDER_TIMEOUT":     "5s",
		"SEND_RATE_PER_SECOND": "90",
		"SLOT_TOLERANCE":       "100ms",
		"CLAIM_BATCH_SIZE":     "10",
		"POLL_INTERVAL":        "500ms",
		"LEASE_DURATION":       "30s",
		"RETRY_MAX_ATTEMPTS":   "4",
		"RETRY_BASE_DELAY":     "2s",
		"RETRY_MAX_DELAY":      "1m",
		"SEND_PERIOD":          "1h",
	}
}

func TestLoadWorker(t *testing.T) {
	loaded, err := LoadWorker(lookupIn(validWorkerEnvironment()))
	if err != nil {
		t.Fatalf("LoadWorker returned an error: %v", err)
	}
	expected := WorkerConfig{
		HTTPAddress:       ":8080",
		DatabaseURL:       "postgres://localhost/example",
		LogLevel:          slog.LevelInfo,
		ReadinessTimeout:  2 * time.Second,
		ShutdownTimeout:   8 * time.Second,
		StoreTimeout:      3 * time.Second,
		FinalCheckTimeout: 50 * time.Millisecond,
		ProviderURL:       "http://localhost",
		ProviderTimeout:   5 * time.Second,
		SendRatePerSecond: 90,
		SlotTolerance:     100 * time.Millisecond,
		ClaimBatchSize:    10,
		PollInterval:      500 * time.Millisecond,
		LeaseDuration:     30 * time.Second,
		Retry:             RetryConfig{MaxAttempts: 4, BaseDelay: 2 * time.Second, MaxDelay: time.Minute, SendPeriod: time.Hour},
	}
	if loaded != expected {
		t.Fatalf("LoadWorker = %+v, want %+v", loaded, expected)
	}

	_, err = LoadWorker(lookupIn(nil))
	for name := range validWorkerEnvironment() {
		if err == nil || !strings.Contains(err.Error(), name+" is required") {
			t.Errorf("error does not mention missing %s: %v", name, err)
		}
	}
	environment := validWorkerEnvironment()
	environment["LEASE_DURATION"] = "11s"
	if _, err := LoadWorker(lookupIn(environment)); err == nil || !strings.Contains(err.Error(), "LEASE_DURATION") {
		t.Errorf("error for a lease shorter than an attempt = %v", err)
	}
}
