package composer

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
)

const answerTime = time.Second

// slowModel needs answerTime for every answer. Its first failures requests give no answer.
type slowModel struct {
	failures int32
	requests atomic.Int32
}

func (m *slowModel) IdentifySegment(request SegmentRequest) string { return request.Brief }

func (m *slowModel) IdentifyContent(request ContentRequest) string { return request.Brief }

func (m *slowModel) ProposeSegment(ctx context.Context, _ SegmentRequest) ([]byte, error) {
	return []byte(validAnswer), m.wait(ctx)
}

func (m *slowModel) StreamContent(ctx context.Context, _ ContentRequest, onFragment func(string)) error {
	if err := m.wait(ctx); err != nil {
		return err
	}
	onFragment(validContent)
	return nil
}

func (m *slowModel) wait(ctx context.Context) error {
	number := m.requests.Add(1)
	select {
	case <-time.After(answerTime):
	case <-ctx.Done():
		return ctx.Err()
	}
	if number <= m.failures {
		return ErrModelUnavailable
	}
	return nil
}

// lockedStore makes a memoryStore safe for requests at the same time.
type lockedStore struct {
	mutex  sync.Mutex
	memory memoryStore
}

func (s *lockedStore) FindAnswer(ctx context.Context, answerKey string) ([]byte, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.memory.FindAnswer(ctx, answerKey)
}

func (s *lockedStore) SaveAnswer(ctx context.Context, answerKey string, answer []byte) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.memory.SaveAnswer(ctx, answerKey, answer)
}

func TestTheSameRequestsAtTheSameTimeAreAskedOnce(t *testing.T) {
	testCases := map[string]struct {
		briefs            []string
		isNewAnswerWanted bool
		storeError        error
		failures          int32
		expectedRequests  int32
		expectedErrors    int
	}{
		"same brief":              {briefs: []string{"a", "a", "a"}, expectedRequests: 1},
		"same brief, regenerated": {briefs: []string{"a", "a"}, isNewAnswerWanted: true, expectedRequests: 1},
		"store is down":           {briefs: []string{"a", "a"}, storeError: errors.New("no connection"), expectedRequests: 1},
		"different briefs":        {briefs: []string{"a", "b"}, expectedRequests: 2},
		"answers have no key":     {briefs: []string{"", ""}, expectedRequests: 2},
		// A failure is not an answer: the one that waited asks itself.
		"first request fails": {briefs: []string{"a", "a"}, failures: 1, expectedRequests: 2, expectedErrors: 1},
	}
	for name, testCase := range testCases {
		generators := map[string]func(ctx context.Context, model *slowModel, store AnswerStore) func(brief string) error{
			"segment": func(ctx context.Context, model *slowModel, store AnswerStore) func(string) error {
				generator := NewSegmentGenerator(model, store, testLimits, &countingRecorder{}, slog.New(slog.DiscardHandler))
				return func(brief string) error {
					rule, err := generator.Generate(ctx, SegmentRequest{Brief: brief, Cities: []string{"Ankara"}}, testCase.isNewAnswerWanted)
					if err == nil && rule.Describe() != "Şehir: Ankara." {
						t.Errorf("rule = %q", rule.Describe())
					}
					return err
				}
			},
			"content": func(ctx context.Context, model *slowModel, store AnswerStore) func(string) error {
				generator := NewContentGenerator(model, store, testLimits, &countingRecorder{}, slog.New(slog.DiscardHandler))
				return func(brief string) error {
					shown := &screen{texts: map[content.Field]string{}}
					_, err := generator.Generate(ctx, ContentRequest{Brief: brief}, testCase.isNewAnswerWanted, shown)
					if err == nil && shown.String() != expectedValidTexts {
						t.Errorf("screen = %q", shown)
					}
					return err
				}
			},
		}
		for call, newGenerate := range generators {
			t.Run(name+"/"+call, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					model := &slowModel{failures: testCase.failures}
					store := &lockedStore{memory: memoryStore{answers: map[string]string{}, err: testCase.storeError}}
					generate := newGenerate(t.Context(), model, store)
					var failed atomic.Int32
					var everyone sync.WaitGroup
					for _, brief := range testCase.briefs {
						everyone.Go(func() {
							if generate(brief) != nil {
								failed.Add(1)
							}
						})
					}
					everyone.Wait()
					if model.requests.Load() != testCase.expectedRequests || int(failed.Load()) != testCase.expectedErrors {
						t.Errorf("%d requests and %d errors, want %d and %d",
							model.requests.Load(), failed.Load(), testCase.expectedRequests, testCase.expectedErrors)
					}
				})
			})
		}
	}
}

func TestOneMarketerLeavingDoesNotStopTheOther(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		model := &slowModel{}
		store := &lockedStore{memory: memoryStore{answers: map[string]string{}}}
		generator := NewSegmentGenerator(model, store, testLimits, &countingRecorder{}, slog.New(slog.DiscardHandler))
		request := SegmentRequest{Brief: "a", Cities: []string{"Ankara"}}
		leavingCtx, leave := context.WithCancel(t.Context())

		var everyone sync.WaitGroup
		everyone.Go(func() {
			if _, err := generator.Generate(leavingCtx, request, false); !errors.Is(err, context.Canceled) {
				t.Errorf("error of the one who left = %v", err)
			}
		})
		synctest.Wait()
		everyone.Go(func() {
			if _, err := generator.Generate(t.Context(), request, false); err != nil {
				t.Errorf("error of the one who stayed = %v", err)
			}
		})
		synctest.Wait()
		leave()
		everyone.Wait()
	})
}

func TestWaitingForTheSameRequestHasATimeLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		cache := newAnswerCache(&lockedStore{}, slog.New(slog.DiscardHandler))
		_, release, err := cache.claim(t.Context(), "a")
		if err != nil {
			t.Fatal(err)
		}
		defer release()
		ctx, cancel := context.WithTimeout(t.Context(), answerTime)
		defer cancel()
		if _, _, err := cache.claim(ctx, "a"); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("error = %v", err)
		}
	})
}

func TestAllUsersNeverHidesAnUnsupportedRequest(t *testing.T) {
	const hidingAnswer = `{"outcome": "allUsers", "conditions": [], "unsupportedRequests": ["kahve sevenler"]}`
	const question = `{"outcome": "needsClarification", "conditions": [], "unsupportedRequests": ["kahve sevenler"], "clarificationQuestion": "Hangi kitle?"}`
	model := &scriptedModel{answers: []string{hidingAnswer, question}}
	rule, err := generate(t, model)
	if err != nil || rule.ClarificationQuestion() == "" || len(model.requests) != 2 {
		t.Fatalf("outcome = %s after %d requests, %v", rule.Outcome(), len(model.requests), err)
	}
	if !strings.Contains(model.requests[1].PreviousProblems, "needsClarification") {
		t.Errorf("problem = %q, want one that names the way out", model.requests[1].PreviousProblems)
	}
}
