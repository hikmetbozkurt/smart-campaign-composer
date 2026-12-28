package composer

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

var (
	// ErrModelRefused means that the LLM declined the brief. Asking again does not help.
	ErrModelRefused = errors.New("llm refused the brief")
	// ErrModelUnavailable means that the LLM gave no answer, after the retries of its own client.
	ErrModelUnavailable = errors.New("llm is unavailable")
	// ErrModelKeyRejected means that the API key is wrong or not allowed. Only a new key helps.
	ErrModelKeyRejected = errors.New("llm rejected the api key")
	// ErrModelRequestRejected means that the LLM account or its settings need a change, for example without credit.
	ErrModelRequestRejected = errors.New("llm rejected the request")
	// ErrModelLimitReached means that our own daily limit stopped the request before it was sent.
	ErrModelLimitReached = errors.New("daily llm request limit is reached")
	// ErrModelOutputInvalid means that no attempt gave a valid answer.
	ErrModelOutputInvalid = errors.New("llm output is invalid")
	// ErrModelAnswerBroken means that this one answer is unusable. A new answer can be good.
	ErrModelAnswerBroken = errors.New("llm answer is broken")
)

// SegmentRequest is everything the LLM learns about a campaign. It contains no customer data.
type SegmentRequest struct {
	Brief  string
	Cities []string
	// PreviousProblems tells what was wrong with the last answer. It is empty in the first attempt.
	PreviousProblems string
}

// SegmentModel is the LLM. The mock and the Claude client are interchangeable.
type SegmentModel interface {
	// ProposeSegment returns the raw JSON answer without validating it.
	// It reports one of the ErrModel errors when there is no answer to validate.
	ProposeSegment(ctx context.Context, request SegmentRequest) ([]byte, error)
	// IdentifySegment returns a key that changes with everything that shapes the answer: the request,
	// the model and its instructions. It is empty when answers are not worth keeping.
	IdentifySegment(request SegmentRequest) string
}

// GenerationLimits says when to give up on an answer.
type GenerationLimits struct {
	// MaxAttempts counts the first request too.
	MaxAttempts int
	// Timeout covers all attempts together, with the retries of the LLM client.
	Timeout time.Duration
}

// AnswerRecorder counts the answers that the validation refused.
type AnswerRecorder interface {
	RecordInvalidAnswer(call string)
}

// SegmentGenerator turns a brief into a valid rule.
type SegmentGenerator struct {
	model    SegmentModel
	answers  *answerCache
	limits   GenerationLimits
	recorder AnswerRecorder
	logger   *slog.Logger
}

// NewSegmentGenerator creates a SegmentGenerator.
func NewSegmentGenerator(model SegmentModel, answers AnswerStore, limits GenerationLimits, recorder AnswerRecorder, logger *slog.Logger) *SegmentGenerator {
	return &SegmentGenerator{model: model, answers: newAnswerCache(answers, logger), limits: limits, recorder: recorder, logger: logger}
}

// Generate asks again while the answer is invalid and tells the LLM what was wrong.
// A saved answer is used unless the marketer asks for a new one.
func (g *SegmentGenerator) Generate(ctx context.Context, request SegmentRequest, isNewAnswerWanted bool) (segment.Rule, error) {
	ctx, cancel := context.WithTimeout(ctx, g.limits.Timeout)
	defer cancel()
	answerKey := g.model.IdentifySegment(request)
	// An answer that arrives while waiting is new, so it also serves a marketer who wants a new one.
	known, release, err := g.answers.claim(ctx, answerKey)
	if err != nil {
		return segment.Rule{}, fmt.Errorf("wait for the same segment request: %w", explainTimeout(ctx, err))
	}
	defer release()
	if known == nil && !isNewAnswerWanted {
		known = g.answers.find(ctx, answerKey)
	}
	if known != nil {
		// The rules may have become stricter since the answer was saved.
		if rule, err := segment.ParseRule(known, request.Cities); err == nil {
			g.logger.InfoContext(ctx, "saved llm answer is used", "call", "segment")
			return rule.KeepPhrasesOf(request.Brief), nil
		}
	}
	for attempt := 1; attempt <= g.limits.MaxAttempts; attempt++ {
		answer, err := g.model.ProposeSegment(ctx, request)
		if err != nil && !errors.Is(err, ErrModelAnswerBroken) {
			return segment.Rule{}, fmt.Errorf("propose segment: %w", explainTimeout(ctx, err))
		}
		var rule segment.Rule
		if err == nil {
			rule, err = segment.ParseRule(answer, request.Cities)
		}
		if err == nil {
			g.answers.save(ctx, answerKey, answer)
			return rule.KeepPhrasesOf(request.Brief), nil
		}
		// The problem can quote the answer, and generated text does not belong in the log.
		g.recorder.RecordInvalidAnswer("segment")
		g.logger.WarnContext(ctx, "llm gave an invalid segment", "attempt", attempt)
		request.PreviousProblems = err.Error()
	}
	return segment.Rule{}, fmt.Errorf("%w after %d attempts", ErrModelOutputInvalid, g.limits.MaxAttempts)
}

// explainTimeout tells an LLM that is too slow apart from a marketer who has left.
func explainTimeout(ctx context.Context, err error) error {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("%w: no answer in time: %w", ErrModelUnavailable, err)
	}
	return err
}
