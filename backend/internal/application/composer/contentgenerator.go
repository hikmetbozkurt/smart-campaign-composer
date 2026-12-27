package composer

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

// ContentRequest is everything the LLM learns when it writes the texts. It contains no customer data.
type ContentRequest struct {
	Brief string
	// Segment tells who reads the texts. The marketer may have changed it, so it can differ from the brief.
	Segment segment.Rule
	// PreviousProblems tells what was wrong with the last answer. It is empty in the first attempt.
	PreviousProblems string
}

// ContentModel is the LLM as a writer. The mock and the Claude client are interchangeable.
type ContentModel interface {
	// StreamContent passes the raw JSON answer to onFragment piece by piece, without validating it.
	// It stops when ctx is cancelled. It reports ErrModelRefused, ErrModelUnavailable or
	// ErrModelOutputInvalid when there is no answer to validate.
	StreamContent(ctx context.Context, request ContentRequest, onFragment func(fragment string)) error
}

// ContentListener follows the texts while they are written. It sees a preview: only the validated content is stored.
type ContentListener interface {
	// AppendText adds text to the end of a field.
	AppendText(field content.Field, text string)
	// Restart means that the last answer was invalid: every text is written again. The first attempt is 1.
	Restart(attempt int)
}

// ContentGenerator turns a brief into valid texts.
type ContentGenerator struct {
	model       ContentModel
	maxAttempts int
	logger      *slog.Logger
}

// NewContentGenerator creates a ContentGenerator. maxAttempts counts the first request too.
func NewContentGenerator(model ContentModel, maxAttempts int, logger *slog.Logger) *ContentGenerator {
	return &ContentGenerator{model: model, maxAttempts: maxAttempts, logger: logger}
}

// Generate asks again while the answer is invalid and tells the LLM what was wrong.
func (g *ContentGenerator) Generate(ctx context.Context, brief string, rule segment.Rule, listener ContentListener) (content.Content, error) {
	request := ContentRequest{Brief: brief, Segment: rule}
	for attempt := 1; attempt <= g.maxAttempts; attempt++ {
		if attempt > 1 {
			listener.Restart(attempt)
		}
		reader := newPartialContentReader(listener)
		if err := g.model.StreamContent(ctx, request, reader.read); err != nil {
			return content.Content{}, fmt.Errorf("stream content: %w", err)
		}
		generated, err := content.Parse(reader.answer)
		if err == nil {
			return generated, nil
		}
		// The problem can quote the answer, and generated text does not belong in the log.
		g.logger.WarnContext(ctx, "llm gave invalid content", "attempt", attempt)
		request.PreviousProblems = err.Error()
	}
	return content.Content{}, fmt.Errorf("%w after %d attempts", ErrModelOutputInvalid, g.maxAttempts)
}
