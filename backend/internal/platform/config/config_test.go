package config

import (
	"log/slog"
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
		"LLM_MAX_ATTEMPTS":        "3",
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
	loaded, err := Load(lookupIn(validEnvironment()))
	if err != nil {
		t.Fatalf("Load returned an error: %v", err)
	}
	expected := Config{
		HTTPAddress:          ":8080",
		DatabaseURL:          "postgres://localhost/example",
		LogLevel:             slog.LevelWarn,
		ReadinessTimeout:     2 * time.Second,
		ShutdownTimeout:      10 * time.Second,
		LLMMaxAttempts:       3,
		MockLLMFragmentDelay: 40 * time.Millisecond,
	}
	if loaded != expected {
		t.Fatalf("Load = %+v, want %+v", loaded, expected)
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
