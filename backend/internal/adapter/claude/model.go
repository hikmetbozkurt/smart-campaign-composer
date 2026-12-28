// Package claude connects the composer to the Claude API.
package claude

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/composer"
)

// Settings hold what can change without a new release.
type Settings struct {
	APIKey  string
	BaseURL string
	Model   string
	// MaxTokens includes the thinking of the model.
	MaxTokens int
	// MaxRetries is for 429, 5xx and connection errors. The SDK waits between them.
	MaxRetries int
	// DailyRequestLimit is the most requests in any 24 hours.
	DailyRequestLimit int
	SegmentEffort     string
	ContentEffort     string
}

// UsageRecorder adds up what the requests cost.
type UsageRecorder interface {
	RecordAnswer(call string, duration time.Duration, inputTokens, outputTokens int64)
	RecordFailure(call string, duration time.Duration)
}

// Model asks Claude. It never falls back to another model or to the mock.
type Model struct {
	client   anthropic.Client
	settings Settings
	budget   *requestBudget
	recorder UsageRecorder
	logger   *slog.Logger
}

// NewModel creates a Model.
func NewModel(settings Settings, recorder UsageRecorder, logger *slog.Logger) *Model {
	client := anthropic.NewClient(
		// Every setting comes from Settings, not from variables that the SDK reads on its own.
		option.WithoutEnvironmentDefaults(),
		option.WithAPIKey(settings.APIKey),
		option.WithBaseURL(settings.BaseURL),
		option.WithMaxRetries(settings.MaxRetries),
	)
	return &Model{client: client, settings: settings, budget: newRequestBudget(settings.DailyRequestLimit, time.Now), recorder: recorder, logger: logger}
}

// IdentifySegment implements composer.SegmentModel.
func (m *Model) IdentifySegment(request composer.SegmentRequest) string {
	return identify(m.newSegmentMessage(request))
}

// ProposeSegment implements composer.SegmentModel.
func (m *Model) ProposeSegment(ctx context.Context, request composer.SegmentRequest) ([]byte, error) {
	params, err := m.newSegmentMessage(request)
	if err != nil {
		return nil, err
	}
	if err := m.budget.spend(); err != nil {
		return nil, err
	}
	startedAt := time.Now()
	message, err := m.client.Messages.New(ctx, params)
	if err != nil {
		return nil, m.reportFailure(ctx, "segment", startedAt, err)
	}
	if err := m.checkAnswer(ctx, "segment", params, startedAt, *message); err != nil {
		return nil, err
	}
	var answer []byte
	for _, block := range message.Content {
		// The answer can start with thinking blocks.
		if text, isText := block.AsAny().(anthropic.TextBlock); isText {
			answer = []byte(text.Text)
		}
	}
	return answer, nil
}

// IdentifyContent implements composer.ContentModel.
func (m *Model) IdentifyContent(request composer.ContentRequest) string {
	return identify(m.newContentMessage(request))
}

// StreamContent implements composer.ContentModel.
func (m *Model) StreamContent(ctx context.Context, request composer.ContentRequest, onFragment func(fragment string)) error {
	params, err := m.newContentMessage(request)
	if err != nil {
		return err
	}
	if err := m.budget.spend(); err != nil {
		return err
	}
	startedAt := time.Now()
	stream := m.client.Messages.NewStreaming(ctx, params)
	defer stream.Close()
	var message anthropic.Message
	for stream.Next() {
		event := stream.Current()
		if err := message.Accumulate(event); err != nil {
			return m.reportFailure(ctx, "content", startedAt, err)
		}
		if delta, isDelta := event.AsAny().(anthropic.ContentBlockDeltaEvent); isDelta {
			if text, isText := delta.Delta.AsAny().(anthropic.TextDelta); isText {
				onFragment(text.Text)
			}
		}
	}
	if err := stream.Err(); err != nil {
		return m.reportFailure(ctx, "content", startedAt, err)
	}
	return m.checkAnswer(ctx, "content", params, startedAt, message)
}

// reportFailure is for a request without a complete answer. The error of the API contains neither the key nor the brief.
func (m *Model) reportFailure(ctx context.Context, call string, startedAt time.Time, err error) error {
	m.logger.WarnContext(ctx, "claude gave no answer", "call", call, "model", m.settings.Model,
		"durationMs", time.Since(startedAt).Milliseconds(), "error", err)
	// A marketer who left is not a failure of Claude. An answer that came too late is one.
	if !errors.Is(ctx.Err(), context.Canceled) {
		m.recorder.RecordFailure(call, time.Since(startedAt))
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return fmt.Errorf("%w: %w", classifyFailure(err), err)
}

// classifyFailure tells an error that passes by itself from one that a person must fix.
// It never reads the message of the API: its wording can change.
func classifyFailure(err error) error {
	apiErr, isAPIError := errors.AsType[*anthropic.Error](err)
	switch {
	case !isAPIError:
		return composer.ErrModelUnavailable
	case apiErr.StatusCode == http.StatusUnauthorized, apiErr.StatusCode == http.StatusForbidden:
		return composer.ErrModelKeyRejected
	case apiErr.ErrorCode() == anthropic.ErrorCodeEnforcedSpendLimitReached,
		// 402 is a billing problem. A spend limit of the account gives a 400, and an unknown model a 404.
		slices.Contains([]int{http.StatusBadRequest, http.StatusPaymentRequired, http.StatusNotFound}, apiErr.StatusCode):
		return composer.ErrModelRequestRejected
	default:
		return composer.ErrModelUnavailable
	}
}

// checkAnswer decides by the stop reason whether the text may be read at all.
func (m *Model) checkAnswer(ctx context.Context, call string, params anthropic.MessageNewParams, startedAt time.Time, message anthropic.Message) error {
	m.logger.InfoContext(ctx, "claude answered", "call", call, "model", m.settings.Model,
		"promptVersion", identifyPrompt(params), "stopReason", message.StopReason,
		"durationMs", time.Since(startedAt).Milliseconds(),
		"inputTokens", message.Usage.InputTokens, "outputTokens", message.Usage.OutputTokens)
	m.recorder.RecordAnswer(call, time.Since(startedAt), message.Usage.InputTokens, message.Usage.OutputTokens)
	switch message.StopReason {
	case anthropic.StopReasonEndTurn:
		return nil
	case anthropic.StopReasonRefusal:
		return composer.ErrModelRefused
	case anthropic.StopReasonSchemaEnforcementFailed:
		return fmt.Errorf("%w: it did not match the schema", composer.ErrModelAnswerBroken)
	case "":
		// The connection was closed before the end of the stream.
		return fmt.Errorf("%w: the answer was cut off", composer.ErrModelUnavailable)
	default:
		return fmt.Errorf("%w: claude stopped with %s", composer.ErrModelOutputInvalid, message.StopReason)
	}
}

// identify hashes the whole request: anything that changes the answer changes the key.
func identify(params anthropic.MessageNewParams, err error) string {
	if err != nil {
		return ""
	}
	paramsJSON, err := json.Marshal(params)
	if err != nil {
		return ""
	}
	return hashText(string(paramsJSON))
}

func hashText(text string) string {
	hash := sha256.Sum256([]byte(text))
	return hex.EncodeToString(hash[:])
}
