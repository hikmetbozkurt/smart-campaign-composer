// Package config reads and validates process settings from the environment.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"
)

// Config holds every setting the api process needs.
type Config struct {
	HTTPAddress      string
	DatabaseURL      string
	LogLevel         slog.Level
	ReadinessTimeout time.Duration
	ShutdownTimeout  time.Duration
	// LLMMaxAttempts counts the first request too.
	LLMMaxAttempts int
	// MockLLMFragmentDelay makes the text of the mock LLM flow at a readable speed.
	MockLLMFragmentDelay time.Duration
}

// SetupConfig holds every setting the setup process needs.
type SetupConfig struct {
	DatabaseURL string
	LogLevel    slog.Level
	Timeout     time.Duration
}

// Load reads the api settings through lookupEnv (os.LookupEnv in production).
// It reports every invalid setting at once.
func Load(lookupEnv func(string) (string, bool)) (Config, error) {
	reader := envReader{lookupEnv: lookupEnv}
	config := Config{
		HTTPAddress:          reader.readString("HTTP_ADDRESS"),
		DatabaseURL:          reader.readString("DATABASE_URL"),
		LogLevel:             reader.readLogLevel("LOG_LEVEL"),
		ReadinessTimeout:     reader.readPositiveDuration("READINESS_TIMEOUT"),
		ShutdownTimeout:      reader.readPositiveDuration("SHUTDOWN_TIMEOUT"),
		LLMMaxAttempts:       reader.readPositiveInteger("LLM_MAX_ATTEMPTS"),
		MockLLMFragmentDelay: reader.readPositiveDuration("MOCK_LLM_FRAGMENT_DELAY"),
	}
	if err := reader.joinProblems(); err != nil {
		return Config{}, err
	}
	return config, nil
}

// LoadSetup reads the setup settings in the same way as Load.
func LoadSetup(lookupEnv func(string) (string, bool)) (SetupConfig, error) {
	reader := envReader{lookupEnv: lookupEnv}
	config := SetupConfig{
		DatabaseURL: reader.readString("DATABASE_URL"),
		LogLevel:    reader.readLogLevel("LOG_LEVEL"),
		Timeout:     reader.readPositiveDuration("SETUP_TIMEOUT"),
	}
	if err := reader.joinProblems(); err != nil {
		return SetupConfig{}, err
	}
	return config, nil
}

type envReader struct {
	lookupEnv func(string) (string, bool)
	problems  []error
}

func (r *envReader) joinProblems() error {
	if err := errors.Join(r.problems...); err != nil {
		return fmt.Errorf("invalid configuration: %w", err)
	}
	return nil
}

func (r *envReader) readString(name string) string {
	value, _ := r.lookupEnv(name)
	if value == "" {
		r.problems = append(r.problems, fmt.Errorf("%s is required", name))
	}
	return value
}

func (r *envReader) readLogLevel(name string) slog.Level {
	value := r.readString(name)
	if value == "" {
		return 0
	}
	var level slog.Level
	if err := level.UnmarshalText([]byte(value)); err != nil {
		r.problems = append(r.problems, fmt.Errorf("%s must be debug, info, warn or error", name))
	}
	return level
}

func (r *envReader) readPositiveDuration(name string) time.Duration {
	value := r.readString(name)
	if value == "" {
		return 0
	}
	duration, err := time.ParseDuration(value)
	if err != nil || duration <= 0 {
		r.problems = append(r.problems, fmt.Errorf("%s must be a positive duration such as 5s", name))
	}
	return duration
}

func (r *envReader) readPositiveInteger(name string) int {
	value := r.readString(name)
	if value == "" {
		return 0
	}
	number, err := strconv.Atoi(value)
	if err != nil || number <= 0 {
		r.problems = append(r.problems, fmt.Errorf("%s must be a positive whole number", name))
	}
	return number
}
