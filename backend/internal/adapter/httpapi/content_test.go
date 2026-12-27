package httpapi

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/composer"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/campaign"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
)

const (
	shortContent = `{"smsBody": "Selam {{first_name}}, %50", "emailSubject": "Konu", "emailBody": "Selam {{city}}"}`
	eventTimeout = 10 * time.Second
)

// scriptedWriter streams its answers in order and repeats the last one.
type scriptedWriter struct {
	answers []string
	err     error
	// waitForCancel keeps the request open after the answer, like an LLM that is still writing.
	waitForCancel chan error
	requestCount  int
}

func (w *scriptedWriter) IdentifyContent(composer.ContentRequest) string { return "" }

func (w *scriptedWriter) StreamContent(ctx context.Context, _ composer.ContentRequest, onFragment func(string)) error {
	answer := w.answers[min(w.requestCount, len(w.answers)-1)]
	w.requestCount++
	if w.err != nil {
		return w.err
	}
	for part := range slices.Chunk([]rune(answer), 5) {
		onFragment(string(part))
	}
	if w.waitForCancel != nil {
		<-ctx.Done()
		w.waitForCancel <- ctx.Err()
		return ctx.Err()
	}
	return nil
}

type receivedEvent struct {
	name string
	data string
}

func readEvents(t *testing.T, body string) []receivedEvent {
	t.Helper()
	var events []receivedEvent
	for block := range strings.SplitSeq(strings.TrimSuffix(body, "\n\n"), "\n\n") {
		name, data, isEvent := strings.Cut(block, "\n")
		if !isEvent || !strings.HasPrefix(name, "event: ") || !strings.HasPrefix(data, "data: ") {
			t.Fatalf("not an event: %q", block)
		}
		events = append(events, receivedEvent{strings.TrimPrefix(name, "event: "), strings.TrimPrefix(data, "data: ")})
	}
	return events
}

// streamContent returns the last event and the names of all events, without repeated deltas.
func (a *campaignAPI) streamContent(t *testing.T, path string, version int) (last receivedEvent, names []string) {
	t.Helper()
	recorder := a.request(http.MethodPost, path+"/content", fmt.Sprintf(`{"version": %d}`, version))
	if recorder.Code != http.StatusOK || recorder.Header().Get("Content-Type") != "text/event-stream" {
		t.Fatalf("status %d, body %s", recorder.Code, recorder.Body)
	}
	events := readEvents(t, recorder.Body.String())
	for _, event := range events {
		names = append(names, event.name)
	}
	return events[len(events)-1], slices.Compact(names)
}

func decode[Value any](t *testing.T, text string) Value {
	t.Helper()
	var value Value
	if err := json.Unmarshal([]byte(text), &value); err != nil {
		t.Fatalf("decode %s: %v", text, err)
	}
	return value
}

// createAudience returns the path of a campaign at version 2 that reaches customer 1.
func (a *campaignAPI) createAudience(t *testing.T) string {
	t.Helper()
	path := a.createCampaign(t)
	a.expectCampaign(t, http.MethodPost, path+"/segment", `{"version": 1}`)
	return path
}

func TestContentFromGenerationToPreview(t *testing.T) {
	api := newCampaignAPI(t)
	path := api.createAudience(t)
	if draft := api.expectCampaign(t, http.MethodGet, path, ""); draft.Content != nil || draft.LimitReport != nil ||
		!slices.Equal(draft.ApprovalBlockers, []campaign.ApprovalBlocker{campaign.BlockerContentMissing}) {
		t.Errorf("campaign without content = %+v", draft)
	}

	api.writer.answers = []string{`{"smsBody": "yarım`, shortContent}
	last, names := api.streamContent(t, path, 2)
	if !slices.Equal(names, []string{"delta", "restarted", "delta", "completed"}) {
		t.Errorf("events = %v", names)
	}
	generated := decode[campaignResponse](t, last.data)
	expectedWarnings := []campaign.Warning{{Warning: content.Warning{
		Code: content.WarningNumberNotInBrief, Field: content.FieldSMSBody, Values: []string{"50"},
	}}}
	if generated.Version != 3 || generated.Content.SMSBody != "Selam {{first_name}}, %50" || len(generated.ApprovalBlockers) != 0 ||
		!reflect.DeepEqual(generated.Warnings, expectedWarnings) {
		t.Errorf("generated campaign = %+v", generated)
	}
	if expected := (content.LimitCheck{Limit: 160, Checked: 1, Longest: 12}); *generated.LimitReport.SMS != expected {
		t.Errorf("SMS limits = %+v, want %+v", *generated.LimitReport.SMS, expected)
	}

	// Editing must not need the LLM. "A" makes the text 161 characters long.
	requestCount := api.writer.requestCount
	longSMS := strings.Repeat("ş", 160) + "{{first_name}}"
	edited := api.expectCampaign(t, http.MethodPut, path+"/content",
		`{"version": 3, "smsBody": "`+longSMS+`", "emailSubject": "Konu", "emailBody": "Selam {{city}}"}`)
	if expected := (content.LimitCheck{Limit: 160, Checked: 1, Exceeding: 1, Longest: 161, Excess: 1}); *edited.LimitReport.SMS != expected {
		t.Errorf("SMS limits = %+v, want %+v", *edited.LimitReport.SMS, expected)
	}
	if edited.Version != 4 || !slices.Equal(edited.ApprovalBlockers, []campaign.ApprovalBlocker{campaign.BlockerLimitExceeded}) ||
		len(edited.Warnings) != 0 || api.writer.requestCount != requestCount {
		t.Errorf("edited campaign = %+v after %d requests", edited, api.writer.requestCount)
	}

	const previewStart = `[{"userId":1,"firstName":"A","lastName":"A","city":"Ankara","sms":`
	const emailPreviewJSON = `"email":{"subject":"Konu","body":"Selam Ankara"}}]`
	expectPreviews := func(expected string) {
		t.Helper()
		if body := strings.TrimSpace(api.request(http.MethodGet, path+"/previews", "").Body.String()); body != expected {
			t.Errorf("previews = %s, want %s", body, expected)
		}
	}
	expectPreviews(previewStart + `{"body":"` + strings.Repeat("ş", 160) + `A"},` + emailPreviewJSON)

	emailOnly := api.expectCampaign(t, http.MethodPut, path+"/channels", `{"version": 4, "channels": ["email"]}`)
	if emailOnly.Version != 5 || len(emailOnly.Channels) != 1 || emailOnly.LimitReport.SMS != nil || len(emailOnly.ApprovalBlockers) != 0 {
		t.Errorf("email campaign = %+v", emailOnly)
	}
	expectPreviews(previewStart + `null,` + emailPreviewJSON)

	rewritten := api.expectCampaign(t, http.MethodPut, path+"/brief", `{"version": 5, "brief": "İzmir"}`)
	if rewritten.Content != nil || rewritten.LimitReport != nil || !slices.Equal(rewritten.ApprovalBlockers,
		[]campaign.ApprovalBlocker{campaign.BlockerSegmentMissing, campaign.BlockerContentMissing}) {
		t.Errorf("campaign with a new brief = %+v", rewritten)
	}
	expectPreviews("[]")
}

func TestAudienceWithoutConsentBlocksTheApproval(t *testing.T) {
	api := newCampaignAPI(t)
	path := api.createAudience(t)
	api.streamContent(t, path, 2)
	if _, err := api.pool.Exec(t.Context(), "UPDATE channel_consents SET is_granted = false WHERE channel = 'sms'"); err != nil {
		t.Fatalf("withdraw consent: %v", err)
	}
	refreshed := api.expectCampaign(t, http.MethodPost, path+"/audience", `{"version": 3}`)
	if len(refreshed.ApprovalBlockers) != 0 || refreshed.LimitReport.SMS.Checked != 0 {
		t.Errorf("one empty channel must not block the other: %+v", refreshed)
	}
	smsOnly := api.expectCampaign(t, http.MethodPut, path+"/channels", `{"version": 4, "channels": ["sms"]}`)
	if !slices.Equal(smsOnly.ApprovalBlockers, []campaign.ApprovalBlocker{campaign.BlockerAudienceEmpty}) {
		t.Errorf("blockers = %v", smsOnly.ApprovalBlockers)
	}
	api.model.answer = clarificationAnswer
	unclear := api.expectCampaign(t, http.MethodPost, path+"/segment", `{"version": 5}`)
	if !slices.Equal(unclear.ApprovalBlockers, []campaign.ApprovalBlocker{campaign.BlockerClarificationNeeded}) || unclear.LimitReport != nil {
		t.Errorf("campaign with a question = %+v", unclear)
	}
}

func TestFailedContentKeepsThePreviousTexts(t *testing.T) {
	api := newCampaignAPI(t)
	path := api.createAudience(t)
	api.streamContent(t, path, 2)

	api.writer.answers = []string{`{"smsBody": "yarım`}
	last, names := api.streamContent(t, path, 3)
	if failure := decode[errorResponse](t, last.data); failure.Error.Code != "llmOutputInvalid" || failure.Error.Message == "" ||
		!slices.Equal(names, []string{"delta", "restarted", "delta", "restarted", "delta", "failed"}) {
		t.Errorf("events = %v, last %+v", names, last)
	}
	// Nothing was streamed yet, so the error is a normal HTTP error.
	api.writer.err = composer.ErrModelRefused
	api.expectError(t, http.MethodPost, path+"/content", `{"version": 3}`, http.StatusUnprocessableEntity, "llmRefused")

	if kept := api.expectCampaign(t, http.MethodGet, path, ""); kept.Version != 3 || kept.Content.SMSBody != "Selam {{first_name}}, %50" {
		t.Errorf("campaign after failures = %+v", kept)
	}
}

func TestLostConnectionCancelsTheLLM(t *testing.T) {
	api := newCampaignAPI(t)
	path := api.createAudience(t)
	api.writer.waitForCancel = make(chan error, 1)
	server := httptest.NewServer(api.mux)
	defer server.Close()

	ctx, disconnect := context.WithCancel(t.Context())
	defer disconnect()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, server.URL+path+"/content", strings.NewReader(`{"version": 2}`))
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	defer response.Body.Close()
	// The first event arrives although the answer is not finished: the text is not held back.
	if line, err := bufio.NewReader(response.Body).ReadString('\n'); err != nil || line != "event: delta\n" {
		t.Fatalf("first line = %q, %v", line, err)
	}

	disconnect()
	select {
	case err := <-api.writer.waitForCancel:
		if err != context.Canceled {
			t.Errorf("LLM request ended with %v, want context.Canceled", err)
		}
	case <-time.After(eventTimeout):
		t.Fatal("the LLM request is still running")
	}
	server.Close() // Waits until the handler has returned.
	if unchanged := api.expectCampaign(t, http.MethodGet, path, ""); unchanged.Version != 2 || unchanged.Content != nil {
		t.Errorf("campaign after a lost connection = %+v", unchanged)
	}
}

func TestInvalidContentRequestsAreRejected(t *testing.T) {
	api := newCampaignAPI(t)
	path := api.createCampaign(t)
	api.expectError(t, http.MethodPost, path+"/content", `{"version": 1}`, http.StatusUnprocessableEntity, "segmentRequired")

	const texts = `"smsBody": "a", "emailSubject": "b", "emailBody": "c"`
	testCases := []struct {
		method, path, body string
		expectedStatus     int
		expectedCode       string
	}{
		{"POST", path + "/content", `{"version": 2}`, 409, "versionConflict"},
		{"PUT", path + "/content", `{"version": 2, ` + texts + `}`, 409, "versionConflict"},
		{"PUT", path + "/content", `{` + texts + `}`, 400, "requestInvalid"},
		{"PUT", path + "/content", `{"version": 1, ` + texts + `, "link": "d"}`, 400, "requestInvalid"},
		{"PUT", path + "/content", `{"version": 1, "smsBody": "a"}`, 422, "contentInvalid"},
		{"PUT", path + "/content", `{"version": 1, "smsBody": "{{phone}}", "emailSubject": "b", "emailBody": "c"}`, 422, "contentInvalid"},
		{"PUT", path + "/channels", `{"version": 2, "channels": ["sms"]}`, 409, "versionConflict"},
		{"PUT", path + "/channels", `{"version": 1, "channels": []}`, 422, "channelsInvalid"},
		{"PUT", path + "/channels", `{"version": 1, "channels": ["fax"]}`, 422, "channelsInvalid"},
		{"PUT", missingCampaignPath + "/content", `{"version": 1, ` + texts + `}`, 404, "notFound"},
		{"GET", missingCampaignPath + "/previews", ``, 404, "notFound"},
	}
	for _, testCase := range testCases {
		api.expectError(t, testCase.method, testCase.path, testCase.body, testCase.expectedStatus, testCase.expectedCode)
	}
	// The marketer can write the texts without the LLM, even before the audience exists.
	if written := api.expectCampaign(t, http.MethodPut, path+"/content", `{"version": 1, `+texts+`}`); written.Version != 2 || written.Content == nil {
		t.Errorf("campaign with written texts = %+v", written)
	}
}
