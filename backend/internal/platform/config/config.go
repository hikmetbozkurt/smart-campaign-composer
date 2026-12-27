// Package config reads and validates process settings from the environment.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"time"
)

// efforts are the levels that the Claude API knows.
var efforts = []string{"low", "medium", "high", "xhigh", "max"}

// Config holds every setting the api process needs.
type Config struct {
	HTTPAddress      string
	DatabaseURL      string
	LogLevel         slog.Level
	ReadinessTimeout time.Duration
	ShutdownTimeout  time.Duration
	// SimilarCampaignPeriod is how long an approved campaign causes a warning on a draft with the same rule and texts.
	SimilarCampaignPeriod time.Duration
	// LLMMaxAttempts counts the first request too.
	LLMMaxAttempts int
	// LLMSegmentTimeout and LLMContentTimeout cover all attempts for one answer.
	LLMSegmentTimeout time.Duration
	LLMContentTimeout time.Duration
	// LLMAnswerLifetime is how long a paid answer is used again for the same request.
	LLMAnswerLifetime time.Duration
	Claude            ClaudeConfig
	// MockLLMFragmentDelay makes the text of the mock LLM flow at a readable speed.
	MockLLMFragmentDelay time.Duration
}

// ClaudeConfig holds the settings of the Claude client. The mock LLM runs when APIKey is empty.
type ClaudeConfig struct {
	APIKey    string
	BaseURL   string
	Model     string
	MaxTokens int
	// MaxRetries is for requests that fail for a moment, not for invalid answers.
	MaxRetries    int
	SegmentEffort string
	ContentEffort string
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
		HTTPAddress:           reader.readString("HTTP_ADDRESS"),
		DatabaseURL:           reader.readString("DATABASE_URL"),
		LogLevel:              reader.readLogLevel("LOG_LEVEL"),
		ReadinessTimeout:      reader.readPositiveDuration("READINESS_TIMEOUT"),
		ShutdownTimeout:       reader.readPositiveDuration("SHUTDOWN_TIMEOUT"),
		SimilarCampaignPeriod: reader.readPositiveDuration("SIMILAR_CAMPAIGN_PERIOD"),
		LLMMaxAttempts:        reader.readPositiveInteger("LLM_MAX_ATTEMPTS"),
		LLMSegmentTimeout:     reader.readPositiveDuration("LLM_SEGMENT_TIMEOUT"),
		LLMContentTimeout:     reader.readPositiveDuration("LLM_CONTENT_TIMEOUT"),
		LLMAnswerLifetime:     reader.readPositiveDuration("LLM_ANSWER_LIFETIME"),
		Claude: ClaudeConfig{
			APIKey:        reader.readOptionalString("ANTHROPIC_API_KEY"),
			BaseURL:       reader.readString("ANTHROPIC_BASE_URL"),
			Model:         reader.readString("LLM_MODEL"),
			MaxTokens:     reader.readPositiveInteger("LLM_MAX_TOKENS"),
			MaxRetries:    reader.readPositiveInteger("LLM_MAX_RETRIES"),
			SegmentEffort: reader.readEffort("LLM_SEGMENT_EFFORT"),
			ContentEffort: reader.readEffort("LLM_CONTENT_EFFORT"),
		},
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

// readOptionalString ignores spaces: a key that was pasted with a line break still works.
func (r *envReader) readOptionalString(name string) string {
	value, _ := r.lookupEnv(name)
	return strings.TrimSpace(value)
}

func (r *envReader) readEffort(name string) string {
	value := r.readString(name)
	if value != "" && !slices.Contains(efforts, value) {
		r.problems = append(r.problems, fmt.Errorf("%s must be one of %s", name, strings.Join(efforts, ", ")))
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
