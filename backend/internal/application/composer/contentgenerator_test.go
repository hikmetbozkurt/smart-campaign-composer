package composer

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

const (
	validContent       = `{"smsBody": "Kışın \"%30\" \ud83d\ude00 \\ ş\u015f", "emailSubject": "Konu", "emailBody": "a\nb"}`
	unknownVariable    = `{"smsBody": "{{phone}}", "emailSubject": "b", "emailBody": "c"}`
	unfinishedContent  = `{"smsBody": "yar`
	expectedSMS        = "Kışın \"%30\" 😀 \\ şş"
	expectedValidTexts = "smsBody=" + expectedSMS + " emailSubject=Konu emailBody=a\nb"
)

// scriptedWriter streams the prepared answers in order, fragmentBytes at a time.
type scriptedWriter struct {
	answers       []string
	fragmentBytes int
	err           error
	requests      []ContentRequest
}

func (w *scriptedWriter) StreamContent(_ context.Context, request ContentRequest, onFragment func(string)) error {
	w.requests = append(w.requests, request)
	if w.err != nil {
		return w.err
	}
	for part := range slices.Chunk([]byte(w.answers[len(w.requests)-1]), w.fragmentBytes) {
		onFragment(string(part))
	}
	return nil
}

// screen shows what the marketer would see.
type screen struct {
	texts    map[content.Field]string
	restarts []int
}

func (s *screen) AppendText(field content.Field, text string) { s.texts[field] += text }

func (s *screen) Restart(attempt int) {
	s.texts = map[content.Field]string{}
	s.restarts = append(s.restarts, attempt)
}

func (s *screen) String() string {
	return fmt.Sprintf("smsBody=%s emailSubject=%s emailBody=%s",
		s.texts[content.FieldSMSBody], s.texts[content.FieldEmailSubject], s.texts[content.FieldEmailBody])
}

func generateContent(t *testing.T, model *scriptedWriter) (content.Content, *screen, error) {
	t.Helper()
	shown := &screen{texts: map[content.Field]string{}}
	generated, err := NewContentGenerator(model, maxAttempts, slog.New(slog.DiscardHandler)).Generate(t.Context(), "brief", segment.Rule{}, shown)
	return generated, shown, err
}

// One byte at a time splits every letter, emoji and escape sequence.
func TestGenerateContentShowsTheTextWhileItArrives(t *testing.T) {
	for _, fragmentBytes := range []int{1, 2, 3, 7, len(validContent)} {
		generated, shown, err := generateContent(t, &scriptedWriter{answers: []string{validContent}, fragmentBytes: fragmentBytes})
		if err != nil || generated.Texts().SMSBody != expectedSMS {
			t.Fatalf("Generate = %+v, %v", generated.Texts(), err)
		}
		if shown.String() != expectedValidTexts || len(shown.restarts) != 0 {
			t.Errorf("%d bytes at a time: screen = %q, restarts %v", fragmentBytes, shown, shown.restarts)
		}
	}
}

func TestPartialContentAppearsBeforeTheAnswerIsComplete(t *testing.T) {
	shown := &screen{texts: map[content.Field]string{}}
	newPartialContentReader(shown).read(unfinishedContent)
	if shown.texts[content.FieldSMSBody] != "yar" {
		t.Errorf("screen = %q", shown)
	}
}

func TestGenerateContentClearsAnInvalidTextAndAsksAgain(t *testing.T) {
	model := &scriptedWriter{answers: []string{unfinishedContent, unknownVariable, validContent}, fragmentBytes: 5}
	_, shown, err := generateContent(t, model)
	if err != nil || shown.String() != expectedValidTexts || !slices.Equal(shown.restarts, []int{2, 3}) {
		t.Errorf("screen = %q, restarts %v, error %v", shown, shown.restarts, err)
	}
	if model.requests[0].PreviousProblems != "" || !strings.Contains(model.requests[2].PreviousProblems, "smsBody") {
		t.Errorf("requests = %+v, want each to report the problem of the last answer", model.requests)
	}
}

func TestGenerateContentStopsAfterTheLastAttempt(t *testing.T) {
	model := &scriptedWriter{answers: slices.Repeat([]string{unfinishedContent}, maxAttempts+1), fragmentBytes: 5}
	if _, _, err := generateContent(t, model); !errors.Is(err, ErrModelOutputInvalid) || len(model.requests) != maxAttempts {
		t.Errorf("error = %v after %d requests", err, len(model.requests))
	}
}

func TestGenerateContentDoesNotRepeatAFailedRequest(t *testing.T) {
	for _, expected := range []error{ErrModelRefused, ErrModelUnavailable, ErrModelOutputInvalid} {
		model := &scriptedWriter{err: expected}
		if _, _, err := generateContent(t, model); !errors.Is(err, expected) || len(model.requests) != 1 {
			t.Errorf("error = %v after %d requests, want %v after one", err, len(model.requests), expected)
		}
	}
}
