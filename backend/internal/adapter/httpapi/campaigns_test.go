package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/metrics"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/postgres"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/composer"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/seed"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/testdatabase"
)

const (
	twoConditionsAnswer = `{"outcome": "segment", "conditions": [
		{"field": "city", "operator": "in", "values": ["Ankara"], "phrases": ["Ankara"]},
		{"field": "registeredAt", "operator": "withinDays", "days": 30, "phrases": ["not in the brief"]}],
		"unsupportedRequests": ["Yaşa göre seçim"], "clarificationQuestion": null,
		"phrases": {"everyone": [], "offer": [], "tone": [], "unsupported": []}, "campaignName": "Ankara duyurusu"}`
	clarificationAnswer = `{"outcome": "needsClarification", "conditions": [],
		"unsupportedRequests": [], "clarificationQuestion": "Hangi şehir?"}`
	brokenAnswer = `{"outcome": `

	missingCampaignPath = "/api/campaigns/00000000-0000-0000-0000-000000000009"
)

var now = time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)

// fixedModel always gives the answer that the test has set last.
type fixedModel struct {
	answer string
	err    error
}

func (m *fixedModel) IdentifySegment(composer.SegmentRequest) string { return "" }

func (m *fixedModel) ProposeSegment(context.Context, composer.SegmentRequest) ([]byte, error) {
	return []byte(m.answer), m.err
}

type campaignAPI struct {
	mux    *http.ServeMux
	model  *fixedModel
	writer *scriptedWriter
	pool   *pgxpool.Pool
}

// newCampaignAPI has two customers: one in Ankara with both consents, one in İzmir with none.
func newCampaignAPI(t *testing.T) *campaignAPI {
	t.Helper()
	pool, err := pgxpool.New(t.Context(), testdatabase.Create(t))
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	t.Cleanup(pool.Close)
	if _, err := postgres.Migrate(t.Context(), pool); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	customers := seed.Dataset{
		Users: []seed.User{
			{ID: 1, FirstName: "A", LastName: "A", Email: "a", Phone: "1", City: "Ankara", RegisteredAt: now.AddDate(0, 0, -10)},
			{ID: 2, FirstName: "B", LastName: "B", Email: "b", Phone: "2", City: "İzmir", RegisteredAt: now.AddDate(0, 0, -10)},
		},
		Consents: []seed.Consent{
			{UserID: 1, Channel: delivery.ChannelSMS, IsGranted: true, ChangedAt: now},
			{UserID: 1, Channel: delivery.ChannelEmail, IsGranted: true, ChangedAt: now},
		},
	}
	if _, err := postgres.NewSeedStore(pool).InsertIfEmpty(t.Context(), func() seed.Dataset { return customers }); err != nil {
		t.Fatalf("InsertIfEmpty: %v", err)
	}

	logger := slog.New(slog.DiscardHandler)
	model := &fixedModel{answer: twoConditionsAnswer}
	writer := &scriptedWriter{answers: []string{shortContent}}
	answers := postgres.NewAnswerStore(pool, time.Hour)
	recorder := metrics.NewLLMRecorder(prometheus.NewRegistry())
	limits := composer.GenerationLimits{MaxAttempts: 3, Timeout: time.Minute}
	service := composer.NewService(postgres.NewCampaignStore(pool, time.Hour), postgres.NewAudienceStore(pool, time.Hour),
		composer.NewSegmentGenerator(model, answers, limits, recorder, logger), composer.NewContentGenerator(writer, answers, limits, recorder, logger),
		func() time.Time { return now })
	mux := http.NewServeMux()
	NewCampaignHandler(service, logger).RegisterRoutes(mux)
	NewTrackingHandler(postgres.NewTrackingStore(pool), progressInterval, t.Context().Done(), logger).RegisterRoutes(mux)
	return &campaignAPI{mux: mux, model: model, writer: writer, pool: pool}
}

func (a *campaignAPI) request(method, path, body string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	a.mux.ServeHTTP(recorder, httptest.NewRequest(method, path, strings.NewReader(body)))
	return recorder
}

// expectCampaign returns the campaign of a successful response.
func (a *campaignAPI) expectCampaign(t *testing.T, method, path, body string) campaignResponse {
	t.Helper()
	recorder := a.request(method, path, body)
	var content campaignResponse
	if recorder.Code >= http.StatusBadRequest {
		t.Fatalf("%s %s: status %d, body %s", method, path, recorder.Code, recorder.Body)
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &content); err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	return content
}

func (a *campaignAPI) expectError(t *testing.T, method, path, body string, expectedStatus int, expectedCode string) {
	t.Helper()
	recorder := a.request(method, path, body)
	var response errorResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	if recorder.Code != expectedStatus || response.Error.Code != expectedCode || response.Error.Message == "" {
		t.Errorf("%s %s %s: status %d, body %s, want %d %s", method, path, body, recorder.Code, recorder.Body, expectedStatus, expectedCode)
	}
}

func (a *campaignAPI) createCampaign(t *testing.T) string {
	t.Helper()
	return "/api/campaigns/" + a.expectCampaign(t, http.MethodPost, "/api/campaigns", `{"brief": " Ankara "}`).ID
}

func TestCampaignFromBriefToRefreshedAudience(t *testing.T) {
	api := newCampaignAPI(t)
	path := api.createCampaign(t)

	generated := api.expectCampaign(t, http.MethodPost, path+"/segment", `{"version": 1}`)
	if generated.Version != 2 || generated.Brief != "Ankara" || generated.Status != "draft" || len(generated.Channels) != 2 {
		t.Errorf("campaign = %+v", generated)
	}
	if rule := generated.Segment; rule == nil || len(rule.Conditions) != 2 || rule.Conditions[0].ID != "c1" ||
		rule.Description != "Şehir: Ankara. Son 30 günde kayıt oldu." || len(rule.UnsupportedRequests) != 1 {
		t.Errorf("segment = %+v", rule)
	}
	ankaraGroup := content.LengthGroup{FirstName: 1, LastName: 1, City: 6, SMS: 1, Email: 1}
	expectedAudience := audienceResponse{Matched: 1, SMS: 1, Email: 1, CalculatedAt: now, LengthGroups: []content.LengthGroup{ankaraGroup}}
	if generated.Audience == nil || !reflect.DeepEqual(*generated.Audience, expectedAudience) {
		t.Errorf("audience = %+v, want %+v", generated.Audience, expectedAudience)
	}

	changed := api.expectCampaign(t, http.MethodPatch, path+"/segment",
		`{"version": 2, "conditions": [{"id": "c1", "field": "city", "operator": "in", "values": ["Ankara", "İzmir"]}]}`)
	expectedAudience.Matched = 2
	if changed.Version != 3 || changed.Segment.Description != "Şehir: Ankara, İzmir." || !reflect.DeepEqual(*changed.Audience, expectedAudience) {
		t.Errorf("changed campaign = %+v, segment %+v, audience %+v", changed, changed.Segment, changed.Audience)
	}

	if _, err := api.pool.Exec(t.Context(), "UPDATE channel_consents SET is_granted = false WHERE channel = 'sms'"); err != nil {
		t.Fatalf("withdraw consent: %v", err)
	}
	api.model.err = composer.ErrModelUnavailable // Refreshing must not need the LLM.
	refreshed := api.expectCampaign(t, http.MethodPost, path+"/audience", `{"version": 3}`)
	expectedAudience.SMS, expectedAudience.LengthGroups[0].SMS = 0, 0
	if refreshed.Version != 4 || !reflect.DeepEqual(*refreshed.Audience, expectedAudience) || refreshed.Segment.Conditions[0].ID != "c1" {
		t.Errorf("refreshed campaign = %+v, audience %+v", refreshed, refreshed.Audience)
	}

	rewritten := api.expectCampaign(t, http.MethodPut, path+"/brief", `{"version": 4, "brief": "İzmir"}`)
	if rewritten.Version != 5 || rewritten.Brief != "İzmir" || rewritten.Segment != nil || rewritten.Audience != nil {
		t.Errorf("campaign with a new brief = %+v", rewritten)
	}
	var savedCount int
	if err := api.pool.QueryRow(t.Context(), "SELECT count(*) FROM campaign_audience").Scan(&savedCount); err != nil || savedCount != 0 {
		t.Errorf("saved people after a new brief = %d, %v", savedCount, err)
	}
}

func TestCampaignNameAndPhrases(t *testing.T) {
	api := newCampaignAPI(t)
	path := api.createCampaign(t)
	if created := api.expectCampaign(t, http.MethodGet, path, ""); created.Name != nil {
		t.Errorf("name of a new campaign = %q, want null", *created.Name)
	}
	generated := api.expectCampaign(t, http.MethodPost, path+"/segment", `{"version": 1}`)
	if generated.Name == nil || *generated.Name != "Ankara duyurusu" {
		t.Errorf("name = %v, want the one from the LLM", generated.Name)
	}
	if conditions := generated.Segment.Conditions; !slices.Equal(conditions[0].Phrases, []string{"Ankara"}) || len(conditions[1].Phrases) != 0 {
		t.Errorf("conditions = %+v, want only phrases of the brief", conditions)
	}

	renamed := api.expectCampaign(t, http.MethodPut, path+"/name", `{"version": 2, "name": " Bahar "}`)
	if renamed.Version != 3 || *renamed.Name != "Bahar" || renamed.Audience == nil {
		t.Errorf("renamed campaign = %+v", renamed)
	}
	if again := api.expectCampaign(t, http.MethodPost, path+"/segment", `{"version": 3}`); *again.Name != "Bahar" {
		t.Errorf("name after a new segment = %q, want the one of the marketer", *again.Name)
	}
	api.expectError(t, http.MethodPut, path+"/name", `{"version": 4, "name": " "}`, http.StatusUnprocessableEntity, "nameInvalid")
	api.expectError(t, http.MethodPut, path+"/name", `{"version": 3, "name": "a"}`, http.StatusConflict, "versionConflict")

	var summaries []campaignSummary
	if err := json.Unmarshal(api.request(http.MethodGet, "/api/campaigns", "").Body.Bytes(), &summaries); err != nil || *summaries[0].Name != "Bahar" {
		t.Errorf("list = %+v, %v", summaries, err)
	}
	if rewritten := api.expectCampaign(t, http.MethodPut, path+"/brief", `{"version": 4, "brief": "İzmir"}`); rewritten.Name != nil {
		t.Errorf("name after a new brief = %q, want null", *rewritten.Name)
	}
}

func TestUnclearBriefAsksAQuestion(t *testing.T) {
	api := newCampaignAPI(t)
	path := api.createCampaign(t)
	api.expectCampaign(t, http.MethodPost, path+"/segment", `{"version": 1}`)

	api.model.answer = clarificationAnswer
	unclear := api.expectCampaign(t, http.MethodPost, path+"/segment", `{"version": 2}`)
	if rule := unclear.Segment; rule.Outcome != "needsClarification" || rule.ClarificationQuestion == nil ||
		*rule.ClarificationQuestion != "Hangi şehir?" || len(rule.Conditions) != 0 || unclear.Audience != nil {
		t.Errorf("segment = %+v, audience %+v", rule, unclear.Audience)
	}
	api.expectError(t, http.MethodPost, path+"/audience", `{"version": 3}`, http.StatusUnprocessableEntity, "segmentRequired")
	api.expectError(t, http.MethodPatch, path+"/segment",
		`{"version": 3, "conditions": [{"id": "c1", "field": "city", "operator": "in", "values": ["Ankara"]}]}`,
		http.StatusUnprocessableEntity, "segmentRequired")
}

func TestFailedLLMKeepsThePreviousSegment(t *testing.T) {
	api := newCampaignAPI(t)
	path := api.createCampaign(t)
	api.expectCampaign(t, http.MethodPost, path+"/segment", `{"version": 1}`)

	failures := []struct {
		model          fixedModel
		expectedStatus int
		expectedCode   string
	}{
		{fixedModel{answer: brokenAnswer}, http.StatusBadGateway, "llmOutputInvalid"},
		{fixedModel{err: composer.ErrModelUnavailable}, http.StatusBadGateway, "llmUnavailable"},
		{fixedModel{err: composer.ErrModelKeyRejected}, http.StatusBadGateway, "llmKeyRejected"},
		{fixedModel{err: composer.ErrModelRequestRejected}, http.StatusBadGateway, "llmRequestRejected"},
		{fixedModel{err: composer.ErrModelLimitReached}, http.StatusTooManyRequests, "llmLimitReached"},
		{fixedModel{err: composer.ErrModelRefused}, http.StatusUnprocessableEntity, "llmRefused"},
	}
	for _, failure := range failures {
		*api.model = failure.model
		api.expectError(t, http.MethodPost, path+"/segment", `{"version": 2}`, failure.expectedStatus, failure.expectedCode)
	}
	if kept := api.expectCampaign(t, http.MethodGet, path, ""); kept.Version != 2 || kept.Segment == nil || kept.Audience == nil {
		t.Errorf("campaign after failures = %+v", kept)
	}
}

func TestInvalidRequestsAreRejected(t *testing.T) {
	api := newCampaignAPI(t)
	path := api.createCampaign(t)
	const city = `{"id": "c1", "field": "city", "operator": "in", "values": ["Ankara"]}`
	api.expectError(t, http.MethodPatch, path+"/segment", `{"version": 1, "conditions": [`+city+`]}`, 422, "segmentRequired")
	api.expectError(t, http.MethodPost, path+"/audience", `{"version": 1}`, 422, "segmentRequired")
	api.expectCampaign(t, http.MethodPost, path+"/segment", `{"version": 1}`)

	testCases := []struct {
		method, path, body string
		expectedStatus     int
		expectedCode       string
	}{
		{"POST", "/api/campaigns", `{"brief": "a"`, 400, "requestInvalid"},
		{"POST", "/api/campaigns", `{"brief": "a"} {}`, 400, "requestInvalid"},
		{"POST", "/api/campaigns", `{"brief": "a", "status": "approved"}`, 400, "requestInvalid"},
		{"POST", "/api/campaigns", `{"brief": "` + strings.Repeat("a", maxRequestBytes) + `"}`, 400, "requestInvalid"},
		{"POST", "/api/campaigns", `{"brief": "  "}`, 422, "briefInvalid"},
		{"POST", "/api/campaigns", `{"brief": "a\u0000"}`, 422, "briefInvalid"},
		{"POST", "/api/campaigns", `{"brief": "` + strings.Repeat("ş", 1001) + `"}`, 422, "briefInvalid"},
		{"GET", "/api/campaigns/1", ``, 404, "notFound"},
		{"GET", missingCampaignPath, ``, 404, "notFound"},
		{"PUT", missingCampaignPath + "/brief", `{"version": 1, "brief": "a"}`, 404, "notFound"},
		{"POST", path + "/segment", `{}`, 400, "requestInvalid"},
		{"PUT", path + "/brief", `{"version": 1, "brief": "a"}`, 409, "versionConflict"},
		{"POST", path + "/segment", `{"version": 1}`, 409, "versionConflict"},
		{"PATCH", path + "/segment", `{"version": 1, "conditions": [` + city + `]}`, 409, "versionConflict"},
		{"POST", path + "/audience", `{"version": 1}`, 409, "versionConflict"},
		{"PATCH", path + "/segment", `{"version": 2, "conditions": []}`, 422, "conditionChangeNotAllowed"},
		{"PATCH", path + "/segment", `{"version": 2, "conditions": [{"id": "c1", "field": "city", "operator": "in", "values": ["Paris"]}]}`, 422, "conditionInvalid"},
	}
	for _, testCase := range testCases {
		api.expectError(t, testCase.method, testCase.path, testCase.body, testCase.expectedStatus, testCase.expectedCode)
	}
	if unchanged := api.expectCampaign(t, http.MethodGet, path, ""); unchanged.Version != 2 {
		t.Errorf("version after rejected requests = %d, want 2", unchanged.Version)
	}
}

func TestListCitiesReturnsTheCitiesOfTheCustomers(t *testing.T) {
	api := newCampaignAPI(t)
	recorder := api.request(http.MethodGet, "/api/cities", "")
	var cities []string
	if err := json.Unmarshal(recorder.Body.Bytes(), &cities); err != nil {
		t.Fatalf("GET /api/cities: %v", err)
	}
	if recorder.Code != http.StatusOK || !slices.Equal(cities, []string{"Ankara", "İzmir"}) {
		t.Errorf("GET /api/cities: status %d, body %s", recorder.Code, recorder.Body)
	}
}

func TestListCampaignsStartsWithTheNewest(t *testing.T) {
	api := newCampaignAPI(t)
	if body := strings.TrimSpace(api.request(http.MethodGet, "/api/campaigns", "").Body.String()); body != "[]" {
		t.Errorf("empty list = %s, want []", body)
	}
	for i := range 2 {
		api.expectCampaign(t, http.MethodPost, "/api/campaigns", fmt.Sprintf(`{"brief": "brief %d"}`, i))
	}
	var summaries []campaignSummary
	if err := json.Unmarshal(api.request(http.MethodGet, "/api/campaigns", "").Body.Bytes(), &summaries); err != nil {
		t.Fatalf("read list: %v", err)
	}
	if len(summaries) != 2 || summaries[0].Brief != "brief 1" || summaries[1].Brief != "brief 0" {
		t.Errorf("list = %+v", summaries)
	}
}
