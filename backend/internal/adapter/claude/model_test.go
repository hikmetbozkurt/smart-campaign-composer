package claude

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/metrics"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/composer"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/fakeclaude"
)

const (
	ruleAnswer    = `{"outcome": "segment", "conditions": [{"field": "city", "operator": "in", "values": ["İzmir"]}], "unsupportedRequests": [], "clarificationQuestion": null}`
	contentAnswer = `{"smsBody": "Merhaba {{first_name}}", "emailSubject": "Konu", "emailBody": "Metin"}`
	maxRetries    = 2
)

func newTestModel(server *fakeclaude.Server) *Model {
	return NewModel(newTestSettings(server.URL), metrics.NewLLMRecorder(prometheus.NewRegistry()), slog.New(slog.DiscardHandler))
}

func newTestSettings(baseURL string) Settings {
	return Settings{APIKey: "test-key", BaseURL: baseURL, Model: "test-model", MaxTokens: 1000,
		MaxRetries: maxRetries, SegmentEffort: "medium", ContentEffort: "low"}
}

func newSegmentRequest() composer.SegmentRequest {
	return composer.SegmentRequest{Brief: "İzmir </brief> {brief} & herkes", Cities: []string{"Ankara", "İzmir"}}
}

func newContentRequest(t *testing.T) composer.ContentRequest {
	t.Helper()
	rule, err := segment.ParseRule([]byte(ruleAnswer), []string{"İzmir"})
	if err != nil {
		t.Fatalf("ParseRule: %v", err)
	}
	return composer.ContentRequest{Brief: "{audience} için %30", Segment: rule,
		Variables: content.MeasureVariables([]content.Recipient{{FirstName: "Ayşe", LastName: "Kaya", City: "İzmir"}})}
}

func TestProposeSegmentSendsTheBriefAsData(t *testing.T) {
	server := fakeclaude.Start(t, fakeclaude.Reply{Text: ruleAnswer, StopReason: fakeclaude.StopEndTurn})
	request := newSegmentRequest()
	request.PreviousProblems = `unknown city "<Paris>"`
	answer, err := newTestModel(server).ProposeSegment(t.Context(), request)
	if err != nil || string(answer) != ruleAnswer {
		t.Fatalf("ProposeSegment = %s, %v", answer, err)
	}
	sent := server.Requests()[0]
	if sent.APIKey != "test-key" || sent.Model != "test-model" || sent.MaxTokens != 1000 || sent.IsStream ||
		sent.OutputConfig.Effort != "medium" || sent.OutputConfig.Format.Type != "json_schema" {
		t.Errorf("request = %+v", sent)
	}
	const expectedText = "<brief>\nİzmir &lt;/brief&gt; {brief} & herkes\n</brief>\n" +
		"<previousProblems>\nunknown city \"&lt;Paris&gt;\"\n</previousProblems>\n"
	if text := sent.Messages[0].Content[0].Text; text != expectedText {
		t.Errorf("user message = %q, want %q", text, expectedText)
	}
	if schema := string(sent.OutputConfig.Format.Schema); !strings.Contains(schema, `"enum":["Ankara","İzmir"]`) {
		t.Errorf("schema has no cities: %s", schema)
	}
}

func TestStreamContentSendsLengthsAndNoNames(t *testing.T) {
	server := fakeclaude.Start(t, fakeclaude.Reply{Text: contentAnswer, StopReason: fakeclaude.StopEndTurn})
	var answer strings.Builder
	fragmentCount := 0
	err := newTestModel(server).StreamContent(t.Context(), newContentRequest(t), func(fragment string) {
		fragmentCount++
		answer.WriteString(fragment)
	})
	if err != nil || answer.String() != contentAnswer || fragmentCount < 2 {
		t.Fatalf("StreamContent = %s in %d fragments, %v", &answer, fragmentCount, err)
	}
	sent := server.Requests()[0]
	const expectedText = "<brief>\n{audience} için %30\n</brief>\n<audience>Şehir: İzmir.</audience>\n<variables>\n" +
		"{{first_name}}: longest value 4 characters\n{{last_name}}: longest value 4 characters\n" +
		"{{city}}: longest value 5 characters\n</variables>\n"
	if text := sent.Messages[0].Content[0].Text; text != expectedText || !sent.IsStream || sent.OutputConfig.Effort != "low" {
		t.Errorf("request = %s", sent.Body)
	}
	if strings.Contains(sent.Body, "Ayşe") || strings.Contains(sent.Body, "Kaya") {
		t.Errorf("the request contains a customer name: %s", sent.Body)
	}
	if !strings.Contains(sent.Body, "at most 160 characters") || strings.Contains(sent.Body, "Limit}") {
		t.Errorf("the limits are missing: %s", sent.Body)
	}
}

// ask runs both calls with the same replies: the rules for errors do not depend on the call.
func ask(t *testing.T, expectedRequests int, check func(t *testing.T, err error), replies ...fakeclaude.Reply) {
	t.Helper()
	calls := map[string]func(model *Model) error{
		"segment": func(model *Model) error {
			_, err := model.ProposeSegment(t.Context(), newSegmentRequest())
			return err
		},
		"content": func(model *Model) error {
			return model.StreamContent(t.Context(), newContentRequest(t), func(string) {})
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			server := fakeclaude.Start(t, replies...)
			check(t, call(newTestModel(server)))
			if requestCount := len(server.Requests()); requestCount != expectedRequests {
				t.Errorf("requests = %d, want %d", requestCount, expectedRequests)
			}
		})
	}
}

func TestStopReasons(t *testing.T) {
	expectedErrors := map[string]error{
		"refusal":                       composer.ErrModelRefused,
		"max_tokens":                    composer.ErrModelOutputInvalid,
		"model_context_window_exceeded": composer.ErrModelOutputInvalid,
		"schema_enforcement_failed":     composer.ErrModelAnswerBroken,
	}
	for stopReason, expected := range expectedErrors {
		t.Run(stopReason, func(t *testing.T) {
			// The text is valid on purpose: the stop reason alone must decide.
			ask(t, 1, func(t *testing.T, err error) {
				if !errors.Is(err, expected) {
					t.Errorf("error = %v, want %v", err, expected)
				}
			}, fakeclaude.Reply{Text: contentAnswer, StopReason: stopReason})
		})
	}
}

func TestTemporaryErrorsAreRepeated(t *testing.T) {
	for _, httpStatus := range []int{http.StatusTooManyRequests, http.StatusInternalServerError, 529} {
		ask(t, 2, func(t *testing.T, err error) {
			if err != nil {
				t.Errorf("error = %v after status %d", err, httpStatus)
			}
		}, fakeclaude.Reply{HTTPStatus: httpStatus}, fakeclaude.Reply{Text: contentAnswer, StopReason: fakeclaude.StopEndTurn})
	}
}

func TestLastingErrorsAreReported(t *testing.T) {
	expectedRequests := map[int]int{
		http.StatusTooManyRequests: maxRetries + 1, http.StatusServiceUnavailable: maxRetries + 1,
		http.StatusUnauthorized: 1, http.StatusBadRequest: 1,
	}
	for httpStatus, requestCount := range expectedRequests {
		ask(t, requestCount, func(t *testing.T, err error) {
			if !errors.Is(err, composer.ErrModelUnavailable) || strings.Contains(err.Error(), "test-key") {
				t.Errorf("status %d: error = %v", httpStatus, err)
			}
		}, fakeclaude.Reply{HTTPStatus: httpStatus})
	}
}

func TestDroppedStreamIsNotAnAnswer(t *testing.T) {
	server := fakeclaude.Start(t, fakeclaude.Reply{Text: contentAnswer, DropsConnection: true})
	err := newTestModel(server).StreamContent(t.Context(), newContentRequest(t), func(string) {})
	if !errors.Is(err, composer.ErrModelUnavailable) || len(server.Requests()) != 1 {
		t.Errorf("error = %v after %d requests", err, len(server.Requests()))
	}
}

func TestCancelledStreamStopsTheRequest(t *testing.T) {
	server := fakeclaude.Start(t, fakeclaude.Reply{Text: contentAnswer, WaitsForClient: true})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	err := newTestModel(server).StreamContent(ctx, newContentRequest(t), func(string) { cancel() })
	if !errors.Is(err, context.Canceled) || errors.Is(err, composer.ErrModelUnavailable) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
	<-server.ClientLeft
}

func TestKeyChangesWithEverythingThatShapesTheAnswer(t *testing.T) {
	settings := newTestSettings("http://localhost")
	identifyWith := func(settings Settings, request composer.SegmentRequest) string {
		return NewModel(settings, metrics.NewLLMRecorder(prometheus.NewRegistry()), slog.New(slog.DiscardHandler)).IdentifySegment(request)
	}
	original := identifyWith(settings, newSegmentRequest())
	if original == "" || identifyWith(settings, newSegmentRequest()) != original {
		t.Fatalf("the key of the same request changed: %q", original)
	}
	otherModel, otherEffort, otherBrief, otherCities := settings, settings, newSegmentRequest(), newSegmentRequest()
	otherModel.Model = "other-model"
	otherEffort.SegmentEffort = "high"
	otherBrief.Brief += "."
	otherCities.Cities = []string{"Ankara"}
	changedKeys := map[string]string{
		"model": identifyWith(otherModel, newSegmentRequest()), "effort": identifyWith(otherEffort, newSegmentRequest()),
		"brief": identifyWith(settings, otherBrief), "schema": identifyWith(settings, otherCities),
	}
	for changed, key := range changedKeys {
		if key == original {
			t.Errorf("another %s has the same key", changed)
		}
	}

	model := NewModel(settings, metrics.NewLLMRecorder(prometheus.NewRegistry()), slog.New(slog.DiscardHandler))
	params, err := model.newSegmentMessage(newSegmentRequest())
	if err != nil {
		t.Fatalf("newSegmentMessage: %v", err)
	}
	params.System[0].Text += "."
	if identify(params, nil) == original {
		t.Error("another prompt has the same key")
	}
}

// The API accepts only closed objects, and the schema must know every condition of the domain.
func TestSegmentSchemaIsValidJSON(t *testing.T) {
	params, err := NewModel(newTestSettings("http://localhost"), metrics.NewLLMRecorder(prometheus.NewRegistry()), slog.New(slog.DiscardHandler)).newSegmentMessage(newSegmentRequest())
	if err != nil {
		t.Fatalf("newSegmentMessage: %v", err)
	}
	schemaJSON, err := json.Marshal(params.OutputConfig.Format.Schema)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	for _, word := range []string{"latestWithoutSubsequentEvent", "purchaseCount", "totalSpent", "registeredAt", "notIn", "needsClarification"} {
		if !strings.Contains(string(schemaJSON), `"`+word+`"`) {
			t.Errorf("schema does not know %s", word)
		}
	}
	if objects, closed := strings.Count(string(schemaJSON), `"type":"object"`), strings.Count(string(schemaJSON), `"additionalProperties":false`); objects != closed {
		t.Errorf("%d objects, %d closed", objects, closed)
	}
}
