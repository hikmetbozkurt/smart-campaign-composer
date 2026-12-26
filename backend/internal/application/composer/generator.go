package composer

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

var (
	// ErrModelRefused means that the LLM declined the brief. Asking again does not help.
	ErrModelRefused = errors.New("llm refused the brief")
	// ErrModelUnavailable means that the LLM gave no answer, after the retries of its own client.
	ErrModelUnavailable = errors.New("llm is unavailable")
	// ErrModelOutputInvalid means that no attempt gave a valid answer.
	ErrModelOutputInvalid = errors.New("llm output is invalid")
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
	// It reports ErrModelRefused, ErrModelUnavailable or ErrModelOutputInvalid when there is no answer to validate.
	ProposeSegment(ctx context.Context, request SegmentRequest) ([]byte, error)
}

// SegmentGenerator turns a brief into a valid rule.
type SegmentGenerator struct {
	model       SegmentModel
	maxAttempts int
	logger      *slog.Logger
}

// NewSegmentGenerator creates a SegmentGenerator. maxAttempts counts the first request too.
func NewSegmentGenerator(model SegmentModel, maxAttempts int, logger *slog.Logger) *SegmentGenerator {
	return &SegmentGenerator{model: model, maxAttempts: maxAttempts, logger: logger}
}

// Generate asks again while the answer is invalid and tells the LLM what was wrong.
func (g *SegmentGenerator) Generate(ctx context.Context, brief string, cities []string) (segment.Rule, error) {
	request := SegmentRequest{Brief: brief, Cities: cities}
	for attempt := 1; attempt <= g.maxAttempts; attempt++ {
		answer, err := g.model.ProposeSegment(ctx, request)
		if err != nil {
			return segment.Rule{}, fmt.Errorf("propose segment: %w", err)
		}
		rule, err := segment.ParseRule(answer, cities)
		if err == nil {
			return rule, nil
		}
		// The problem can quote the answer, and generated text does not belong in the log.
		g.logger.WarnContext(ctx, "llm gave an invalid segment", "attempt", attempt)
		request.PreviousProblems = err.Error()
	}
	return segment.Rule{}, fmt.Errorf("%w after %d attempts", ErrModelOutputInvalid, g.maxAttempts)
}
