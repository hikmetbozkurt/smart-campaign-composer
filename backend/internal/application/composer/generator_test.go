package composer

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

const (
	brokenAnswer      = `{"outcome": "segment", "conditions": [`
	unknownCityAnswer = `{"outcome": "segment", "conditions": [{"field": "city", "operator": "in", "values": ["Paris"]}], "unsupportedRequests": []}`
	validAnswer       = `{"outcome": "segment", "conditions": [{"field": "city", "operator": "in", "values": ["Ankara"]}], "unsupportedRequests": []}`
	maxAttempts       = 3
)

// scriptedModel gives the prepared answers in order and remembers the requests.
type scriptedModel struct {
	answers  []string
	err      error
	requests []SegmentRequest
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
	generator := NewSegmentGenerator(model, maxAttempts, slog.New(slog.DiscardHandler))
	return generator.Generate(t.Context(), "brief", []string{"Ankara"})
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
	if _, err := generate(t, model); !errors.Is(err, ErrModelOutputInvalid) || len(model.requests) != maxAttempts {
		t.Errorf("error = %v after %d requests", err, len(model.requests))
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
