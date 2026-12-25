// Package config reads and validates process settings from the environment.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// Config holds every setting the api process needs.
type Config struct {
	HTTPAddress      string
	DatabaseURL      string
	LogLevel         slog.Level
	ReadinessTimeout time.Duration
	ShutdownTimeout  time.Duration
}

// Load reads settings through lookupEnv (os.LookupEnv in production).
// It reports every invalid setting at once.
func Load(lookupEnv func(string) (string, bool)) (Config, error) {
	reader := envReader{lookupEnv: lookupEnv}
	config := Config{
		HTTPAddress:      reader.readString("HTTP_ADDRESS"),
		DatabaseURL:      reader.readString("DATABASE_URL"),
		LogLevel:         reader.readLogLevel("LOG_LEVEL"),
		ReadinessTimeout: reader.readPositiveDuration("READINESS_TIMEOUT"),
		ShutdownTimeout:  reader.readPositiveDuration("SHUTDOWN_TIMEOUT"),
	}
	if err := errors.Join(reader.problems...); err != nil {
		return Config{}, fmt.Errorf("invalid configuration: %w", err)
	}
	return config, nil
}

type envReader struct {
	lookupEnv func(string) (string, bool)
	problems  []error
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
