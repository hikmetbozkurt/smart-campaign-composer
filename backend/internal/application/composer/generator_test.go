package composer

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

const (
	brokenAnswer      = `{"outcome": "segment", "conditions": [`
	unknownCityAnswer = `{"outcome": "segment", "conditions": [{"field": "city", "operator": "in", "values": ["Paris"]}], "unsupportedRequests": []}`
	validAnswer       = `{"outcome": "segment", "conditions": [{"field": "city", "operator": "in", "values": ["Ankara"]}], "unsupportedRequests": []}`
	maxAttempts       = 3
)

var testLimits = GenerationLimits{MaxAttempts: maxAttempts, Timeout: time.Minute}

// scriptedModel gives the prepared answers in order and remembers the requests.
type scriptedModel struct {
	answers  []string
	err      error
	requests []SegmentRequest
}

func (m *scriptedModel) IdentifySegment(request SegmentRequest) string { return request.Brief }

// memoryStore is an AnswerStore without a lifetime.
type memoryStore struct {
	answers map[string]string
	err     error
}

func (s *memoryStore) FindAnswer(_ context.Context, answerKey string) ([]byte, error) {
	return []byte(s.answers[answerKey]), s.err
}

func (s *memoryStore) SaveAnswer(_ context.Context, answerKey string, answer []byte) error {
	if s.err == nil {
		s.answers[answerKey] = string(answer)
	}
	return s.err
}

func (m *scriptedModel) ProposeSegment(_ context.Context, request SegmentRequest) ([]byte, error) {
	m.requests = append(m.requests, request)
	if m.err != nil {
		return nil, m.err
	}
	return []byte(m.answers[len(m.requests)-1]), nil
}

func generate(t *testing.T, model *scriptedModel) (segment.Rule, error) {
	t.Helper()
	return generateWith(t, model, &memoryStore{answers: map[string]string{}}, false)
}

func generateWith(t *testing.T, model *scriptedModel, store AnswerStore, isNewAnswerWanted bool) (segment.Rule, error) {
	t.Helper()
	generator := NewSegmentGenerator(model, store, testLimits, &countingRecorder{}, slog.New(slog.DiscardHandler))
	return generator.Generate(t.Context(), SegmentRequest{Brief: "brief", Cities: []string{"Ankara"}}, isNewAnswerWanted)
}

func TestGenerateReportsTheProblemAndAsksAgain(t *testing.T) {
	model := &scriptedModel{answers: []string{brokenAnswer, unknownCityAnswer, validAnswer}}
	rule, err := generate(t, model)
	if err != nil || rule.Describe() != "Şehir: Ankara." {
		t.Fatalf("Generate = %q, %v", rule.Describe(), err)
	}
	if len(model.requests) != maxAttempts {
		t.Fatalf("requests = %d, want %d", len(model.requests), maxAttempts)
	}
	if model.requests[0].PreviousProblems != "" || model.requests[1].PreviousProblems == "" ||
		!strings.Contains(model.requests[2].PreviousProblems, `unknown city "Paris"`) {
		t.Errorf("requests = %+v, want each to report the problem of the last answer", model.requests)
	}
}

func TestGenerateStopsAfterTheLastAttempt(t *testing.T) {
	model := &scriptedModel{answers: []string{brokenAnswer, brokenAnswer, brokenAnswer, validAnswer}}
	recorder := &countingRecorder{}
	generator := NewSegmentGenerator(model, &memoryStore{answers: map[string]string{}}, testLimits, recorder, slog.New(slog.DiscardHandler))
	_, err := generator.Generate(t.Context(), SegmentRequest{Brief: "brief", Cities: []string{"Ankara"}}, false)
	if !errors.Is(err, ErrModelOutputInvalid) || len(model.requests) != maxAttempts || recorder.invalidCount != maxAttempts {
		t.Errorf("error = %v after %d requests and %d counted answers", err, len(model.requests), recorder.invalidCount)
	}
}

func TestGenerateDoesNotRepeatAFailedRequest(t *testing.T) {
	for _, expected := range []error{ErrModelRefused, ErrModelUnavailable} {
		model := &scriptedModel{err: expected}
		if _, err := generate(t, model); !errors.Is(err, expected) || len(model.requests) != 1 {
			t.Errorf("error = %v after %d requests, want %v after one", err, len(model.requests), expected)
		}
	}
}

func TestGenerateAsksAgainAfterABrokenAnswer(t *testing.T) {
	model := &scriptedModel{err: ErrModelAnswerBroken}
	if _, err := generate(t, model); !errors.Is(err, ErrModelOutputInvalid) || len(model.requests) != maxAttempts {
		t.Errorf("error = %v after %d requests", err, len(model.requests))
	}
	if model.requests[1].PreviousProblems == "" {
		t.Error("the second request does not tell what was wrong")
	}
}

func TestGenerateUsesASavedAnswer(t *testing.T) {
	const newAnswer = `{"outcome": "allUsers", "conditions": [], "unsupportedRequests": []}`
	store := &memoryStore{answers: map[string]string{}}
	model := &scriptedModel{answers: []string{brokenAnswer, validAnswer, newAnswer}}
	for _, step := range []struct {
		isNewAnswerWanted bool
		expectedRequests  int
		expectedOutcome   segment.Outcome
	}{
		{false, 2, segment.OutcomeSegment},
		{false, 2, segment.OutcomeSegment},
		{true, 3, segment.OutcomeAllUsers},
		{false, 3, segment.OutcomeAllUsers},
	} {
		rule, err := generateWith(t, model, store, step.isNewAnswerWanted)
		if err != nil || rule.Outcome() != step.expectedOutcome || len(model.requests) != step.expectedRequests {
			t.Errorf("%+v: outcome %s after %d requests, %v", step, rule.Outcome(), len(model.requests), err)
		}
	}
}

func TestGenerateDoesNotDependOnTheAnswerStore(t *testing.T) {
	stores := map[string]*memoryStore{
		"store is down":            {err: errors.New("no connection")},
		"saved answer is outdated": {answers: map[string]string{"brief": unknownCityAnswer}},
	}
	for name, store := range stores {
		model := &scriptedModel{answers: []string{validAnswer}}
		if _, err := generateWith(t, model, store, false); err != nil || len(model.requests) != 1 {
			t.Errorf("%s: error = %v after %d requests", name, err, len(model.requests))
		}
	}
}

// silentModel answers only when its request is cancelled.
type silentModel struct{ scriptedModel }

func (m *silentModel) ProposeSegment(ctx context.Context, _ SegmentRequest) ([]byte, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

func TestGenerateStopsWhenTheTimeIsOver(t *testing.T) {
	limits := GenerationLimits{MaxAttempts: maxAttempts, Timeout: time.Millisecond}
	generator := NewSegmentGenerator(&silentModel{}, &memoryStore{}, limits, &countingRecorder{}, slog.New(slog.DiscardHandler))
	if _, err := generator.Generate(t.Context(), SegmentRequest{}, false); !errors.Is(err, ErrModelUnavailable) {
		t.Errorf("error = %v, want ErrModelUnavailable", err)
	}
	ctx, leave := context.WithCancel(t.Context())
	leave()
	if _, err := generator.Generate(ctx, SegmentRequest{}, false); errors.Is(err, ErrModelUnavailable) || !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want only context.Canceled", err)
	}
}

// countingRecorder counts the invalid answers.
type countingRecorder struct{ invalidCount int }

func (r *countingRecorder) RecordInvalidAnswer(string) { r.invalidCount++ }
