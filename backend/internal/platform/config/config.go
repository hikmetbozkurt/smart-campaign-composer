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
	HTTPAddress string
	// AllowedHosts are the names, without a port, under which a browser may open the application.
	AllowedHosts     []string
	DatabaseURL      string
	LogLevel         slog.Level
	ReadinessTimeout time.Duration
	ShutdownTimeout  time.Duration
	// SimilarCampaignPeriod is how long an approved campaign causes a warning on a draft with the same rule and texts.
	SimilarCampaignPeriod time.Duration
	// ProgressInterval is the time between two events of the live dashboard.
	ProgressInterval time.Duration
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
	MaxRetries int
	// DailyRequestLimit stops the spending: it is the most requests in any 24 hours.
	DailyRequestLimit int
	SegmentEffort     string
	ContentEffort     string
}

// SetupConfig holds every setting the setup process needs.
type SetupConfig struct {
	DatabaseURL string
	LogLevel    slog.Level
	Timeout     time.Duration
}

// MockProviderConfig holds every setting the mock provider process needs.
type MockProviderConfig struct {
	HTTPAddress      string
	DatabaseURL      string
	LogLevel         slog.Level
	ReadinessTimeout time.Duration
	ShutdownTimeout  time.Duration
	// StoreTimeout limits the database work of one message.
	StoreTimeout time.Duration
	// RateLimitPerSecond is for one channel.
	RateLimitPerSecond int
	FaultRates         FaultRates
	// FaultDelay is how long a delayed message waits.
	FaultDelay time.Duration
	// HasTestTools opens the /test endpoints.
	HasTestTools bool
}

// FaultRates are the shares of requests, from 0 to 1, that fail at random.
type FaultRates struct {
	Delay           float64
	Unavailable     float64
	RateLimited     float64
	DropAfterAccept float64
}

// WorkerConfig holds every setting the worker process needs.
type WorkerConfig struct {
	HTTPAddress      string
	DatabaseURL      string
	LogLevel         slog.Level
	ReadinessTimeout time.Duration
	ShutdownTimeout  time.Duration
	// StoreTimeout limits each database call for a delivery.
	StoreTimeout time.Duration
	// FinalCheckTimeout limits the last consent check. It is the longest time in which a withdrawal can come too late.
	FinalCheckTimeout time.Duration
	ProviderURL       string
	ProviderTimeout   time.Duration
	// SendRatePerSecond is for one channel and is shared by all workers.
	SendRatePerSecond int
	// SlotTolerance is how late a request may leave after its turn in the rate limit.
	SlotTolerance time.Duration
	// ClaimBatchSize is how many deliveries a worker takes from the queue at once.
	ClaimBatchSize int
	// PollInterval is the wait when the queue is empty.
	PollInterval time.Duration
	// LeaseDuration is how long a delivery waits for a worker that stopped without a word.
	LeaseDuration time.Duration
	Retry         RetryConfig
}

// RetryConfig holds the limits for sending one message again.
type RetryConfig struct {
	// MaxAttempts counts the first attempt too.
	MaxAttempts int
	BaseDelay   time.Duration
	MaxDelay    time.Duration
	// SendPeriod is how long after its due time a message may be tried again.
	SendPeriod time.Duration
}

// Load reads the api settings through lookupEnv (os.LookupEnv in production).
// It reports every invalid setting at once.
func Load(lookupEnv func(string) (string, bool)) (Config, error) {
	reader := envReader{lookupEnv: lookupEnv}
	config := Config{
		HTTPAddress:           reader.readString("HTTP_ADDRESS"),
		AllowedHosts:          reader.readList("ALLOWED_HOSTS"),
		DatabaseURL:           reader.readString("DATABASE_URL"),
		LogLevel:              reader.readLogLevel("LOG_LEVEL"),
		ReadinessTimeout:      reader.readPositiveDuration("READINESS_TIMEOUT"),
		ShutdownTimeout:       reader.readPositiveDuration("SHUTDOWN_TIMEOUT"),
		SimilarCampaignPeriod: reader.readPositiveDuration("SIMILAR_CAMPAIGN_PERIOD"),
		ProgressInterval:      reader.readPositiveDuration("PROGRESS_INTERVAL"),
		LLMMaxAttempts:        reader.readPositiveInteger("LLM_MAX_ATTEMPTS"),
		LLMSegmentTimeout:     reader.readPositiveDuration("LLM_SEGMENT_TIMEOUT"),
		LLMContentTimeout:     reader.readPositiveDuration("LLM_CONTENT_TIMEOUT"),
		LLMAnswerLifetime:     reader.readPositiveDuration("LLM_ANSWER_LIFETIME"),
		Claude: ClaudeConfig{
			APIKey:            reader.readOptionalString("ANTHROPIC_API_KEY"),
			BaseURL:           reader.readString("ANTHROPIC_BASE_URL"),
			Model:             reader.readString("LLM_MODEL"),
			MaxTokens:         reader.readPositiveInteger("LLM_MAX_TOKENS"),
			MaxRetries:        reader.readPositiveInteger("LLM_MAX_RETRIES"),
			DailyRequestLimit: reader.readPositiveInteger("LLM_DAILY_REQUEST_LIMIT"),
			SegmentEffort:     reader.readEffort("LLM_SEGMENT_EFFORT"),
			ContentEffort:     reader.readEffort("LLM_CONTENT_EFFORT"),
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

// LoadMockProvider reads the mock provider settings in the same way as Load.
func LoadMockProvider(lookupEnv func(string) (string, bool)) (MockProviderConfig, error) {
	reader := envReader{lookupEnv: lookupEnv}
	config := MockProviderConfig{
		HTTPAddress:        reader.readString("HTTP_ADDRESS"),
		DatabaseURL:        reader.readString("DATABASE_URL"),
		LogLevel:           reader.readLogLevel("LOG_LEVEL"),
		ReadinessTimeout:   reader.readPositiveDuration("READINESS_TIMEOUT"),
		ShutdownTimeout:    reader.readPositiveDuration("SHUTDOWN_TIMEOUT"),
		StoreTimeout:       reader.readPositiveDuration("STORE_TIMEOUT"),
		RateLimitPerSecond: reader.readPositiveInteger("RATE_LIMIT_PER_SECOND"),
		FaultRates: FaultRates{
			Delay:           reader.readShare("FAULT_DELAY_RATE"),
			Unavailable:     reader.readShare("FAULT_UNAVAILABLE_RATE"),
			RateLimited:     reader.readShare("FAULT_RATE_LIMITED_RATE"),
			DropAfterAccept: reader.readShare("FAULT_DROP_AFTER_ACCEPT_RATE"),
		},
		FaultDelay:   reader.readPositiveDuration("FAULT_DELAY"),
		HasTestTools: reader.readBoolean("TEST_TOOLS_ENABLED"),
	}
	if rates := config.FaultRates; rates.Delay+rates.Unavailable+rates.RateLimited+rates.DropAfterAccept > 1 {
		reader.problems = append(reader.problems, errors.New("the FAULT_*_RATE values together must be at most 1"))
	}
	if err := reader.joinProblems(); err != nil {
		return MockProviderConfig{}, err
	}
	return config, nil
}

// LoadWorker reads the worker settings in the same way as Load.
func LoadWorker(lookupEnv func(string) (string, bool)) (WorkerConfig, error) {
	reader := envReader{lookupEnv: lookupEnv}
	config := WorkerConfig{
		HTTPAddress:       reader.readString("HTTP_ADDRESS"),
		DatabaseURL:       reader.readString("DATABASE_URL"),
		LogLevel:          reader.readLogLevel("LOG_LEVEL"),
		ReadinessTimeout:  reader.readPositiveDuration("READINESS_TIMEOUT"),
		ShutdownTimeout:   reader.readPositiveDuration("SHUTDOWN_TIMEOUT"),
		StoreTimeout:      reader.readPositiveDuration("STORE_TIMEOUT"),
		FinalCheckTimeout: reader.readPositiveDuration("FINAL_CHECK_TIMEOUT"),
		ProviderURL:       reader.readString("PROVIDER_URL"),
		ProviderTimeout:   reader.readPositiveDuration("PROVIDER_TIMEOUT"),
		SendRatePerSecond: reader.readPositiveInteger("SEND_RATE_PER_SECOND"),
		SlotTolerance:     reader.readPositiveDuration("SLOT_TOLERANCE"),
		ClaimBatchSize:    reader.readPositiveInteger("CLAIM_BATCH_SIZE"),
		PollInterval:      reader.readPositiveDuration("POLL_INTERVAL"),
		LeaseDuration:     reader.readPositiveDuration("LEASE_DURATION"),
		Retry: RetryConfig{
			MaxAttempts: reader.readPositiveInteger("RETRY_MAX_ATTEMPTS"),
			BaseDelay:   reader.readPositiveDuration("RETRY_BASE_DELAY"),
			MaxDelay:    reader.readPositiveDuration("RETRY_MAX_DELAY"),
			SendPeriod:  reader.readPositiveDuration("SEND_PERIOD"),
		},
	}
	// After the last renewal of the lease come the request and up to two database calls.
	if len(reader.problems) == 0 && config.LeaseDuration <= config.ProviderTimeout+2*config.StoreTimeout {
		reader.problems = append(reader.problems, errors.New("LEASE_DURATION must be longer than PROVIDER_TIMEOUT and two STORE_TIMEOUT together"))
	}
	if err := reader.joinProblems(); err != nil {
		return WorkerConfig{}, err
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

// readList reads values that are separated by commas.
func (r *envReader) readList(name string) []string {
	return strings.FieldsFunc(r.readString(name), func(character rune) bool { return character == ',' || character == ' ' })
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

// readShare reads a number from 0 to 1.
func (r *envReader) readShare(name string) float64 {
	value := r.readString(name)
	if value == "" {
		return 0
	}
	share, err := strconv.ParseFloat(value, 64)
	// Written this way, the check also refuses NaN.
	if err != nil || !(share >= 0 && share <= 1) {
		r.problems = append(r.problems, fmt.Errorf("%s must be a number from 0 to 1", name))
	}
	return share
}

func (r *envReader) readBoolean(name string) bool {
	value := r.readString(name)
	if value != "" && value != "true" && value != "false" {
		r.problems = append(r.problems, fmt.Errorf("%s must be true or false", name))
	}
	return value == "true"
}
