package composer

import (
	"context"
	"errors"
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
	// Variables tells how long the personalized texts can become.
	Variables []content.VariableLength
	// PreviousProblems tells what was wrong with the last answer. It is empty in the first attempt.
	PreviousProblems string
}

// ContentModel is the LLM as a writer. The mock and the Claude client are interchangeable.
type ContentModel interface {
	// StreamContent passes the raw JSON answer to onFragment piece by piece, without validating it.
	// It stops when ctx is cancelled. It reports the same errors as SegmentModel.
	StreamContent(ctx context.Context, request ContentRequest, onFragment func(fragment string)) error
	// IdentifyContent works like SegmentModel.IdentifySegment.
	IdentifyContent(request ContentRequest) string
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
	model    ContentModel
	answers  *answerCache
	limits   GenerationLimits
	recorder AnswerRecorder
	logger   *slog.Logger
}

// NewContentGenerator creates a ContentGenerator.
func NewContentGenerator(model ContentModel, answers AnswerStore, limits GenerationLimits, recorder AnswerRecorder, logger *slog.Logger) *ContentGenerator {
	return &ContentGenerator{model: model, answers: newAnswerCache(answers, logger), limits: limits, recorder: recorder, logger: logger}
}

// Generate asks again while the answer is invalid and tells the LLM what was wrong.
// A saved answer is used unless the marketer asks for a new one. The listener gets it too, one text at a time.
func (g *ContentGenerator) Generate(ctx context.Context, request ContentRequest, isNewAnswerWanted bool, listener ContentListener) (content.Content, error) {
	ctx, cancel := context.WithTimeout(ctx, g.limits.Timeout)
	defer cancel()
	answerKey := g.model.IdentifyContent(request)
	// An answer that arrives while waiting is new, so it also serves a marketer who wants a new one.
	known, release, err := g.answers.claim(ctx, answerKey)
	if err != nil {
		return content.Content{}, fmt.Errorf("wait for the same content request: %w", explainTimeout(ctx, err))
	}
	defer release()
	if known == nil && !isNewAnswerWanted {
		known = g.answers.find(ctx, answerKey)
	}
	if known != nil {
		// The rules may have become stricter since the answer was saved.
		if saved, err := content.Parse(known); err == nil {
			g.logger.InfoContext(ctx, "saved llm answer is used", "call", "content")
			for _, named := range saved.Texts().List() {
				listener.AppendText(named.Field, named.Text)
			}
			return saved, nil
		}
	}
	for attempt := 1; attempt <= g.limits.MaxAttempts; attempt++ {
		if attempt > 1 {
			listener.Restart(attempt)
		}
		reader := newPartialContentReader(listener)
		err := g.model.StreamContent(ctx, request, reader.read)
		if err != nil && !errors.Is(err, ErrModelAnswerBroken) {
			return content.Content{}, fmt.Errorf("stream content: %w", explainTimeout(ctx, err))
		}
		var generated content.Content
		if err == nil {
			generated, err = content.Parse(reader.answer)
		}
		if err == nil {
			g.answers.save(ctx, answerKey, reader.answer)
			return generated, nil
		}
		// The problem can quote the answer, and generated text does not belong in the log.
		g.recorder.RecordInvalidAnswer("content")
		g.logger.WarnContext(ctx, "llm gave invalid content", "attempt", attempt)
		request.PreviousProblems = err.Error()
	}
	return content.Content{}, fmt.Errorf("%w after %d attempts", ErrModelOutputInvalid, g.limits.MaxAttempts)
}
