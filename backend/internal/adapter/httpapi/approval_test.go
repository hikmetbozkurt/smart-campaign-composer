package httpapi

import (
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/campaign"
)

// createApprovable returns the path of a campaign at version 3 that reaches customer 1 on both channels.
func (a *campaignAPI) createApprovable(t *testing.T) string {
	t.Helper()
	path := a.createAudience(t)
	a.streamContent(t, path, 2)
	return path
}

func (a *campaignAPI) execute(t *testing.T, statement string) {
	t.Helper()
	if _, err := a.pool.Exec(t.Context(), statement); err != nil {
		t.Fatalf("%s: %v", statement, err)
	}
}

func (a *campaignAPI) countDeliveries(t *testing.T) int {
	t.Helper()
	var count int
	if err := a.pool.QueryRow(t.Context(), "SELECT count(*) FROM deliveries").Scan(&count); err != nil {
		t.Fatalf("count deliveries: %v", err)
	}
	return count
}

// expectBlocked approves and expects these blockers, no delivery and an unchanged draft.
func (a *campaignAPI) expectBlocked(t *testing.T, path, body string, expected ...campaign.ApprovalBlocker) approvalBlockedDetails {
	t.Helper()
	recorder := a.request(http.MethodPost, path+"/approval", body)
	var response struct {
		Error struct {
			Code    string
			Details approvalBlockedDetails
		}
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("read error: %v", err)
	}
	if recorder.Code != http.StatusUnprocessableEntity || response.Error.Code != "approvalBlocked" ||
		!slices.Equal(response.Error.Details.ApprovalBlockers, expected) {
		t.Errorf("approval: status %d, body %s, want blockers %v", recorder.Code, recorder.Body, expected)
	}
	draft := a.expectCampaign(t, http.MethodGet, path, "")
	if count := a.countDeliveries(t); count != 0 || draft.Status != campaign.StatusDraft || draft.ApprovedAt != nil {
		t.Errorf("blocked approval left %d deliveries and campaign %+v", count, draft)
	}
	return response.Error.Details
}

func TestApprovalClosesTheCampaign(t *testing.T) {
	api := newCampaignAPI(t)
	path := api.createApprovable(t)
	previews := api.request(http.MethodGet, path+"/previews", "").Body.String()

	approved := api.expectCampaign(t, http.MethodPost, path+"/approval", `{"version": 3, "scheduledAt": null}`)
	if approved.Version != 3 || approved.Status != campaign.StatusSending || approved.ApprovedAt == nil ||
		len(approved.ApprovalBlockers) != 0 || approved.LimitReport.SMS.Checked != 1 {
		t.Errorf("approved campaign = %+v", approved)
	}
	if audience := approved.Audience; audience.Matched != 1 || audience.SMS != 1 || audience.Email != 1 || *audience.RemovedAtApproval != 0 || audience.LengthGroups != nil {
		t.Errorf("audience = %+v", audience)
	}
	if after := api.request(http.MethodGet, path+"/previews", "").Body.String(); after != previews {
		t.Errorf("previews after the approval = %s, want %s", after, previews)
	}

	repeated := api.expectCampaign(t, http.MethodPost, path+"/approval", `{"version": 3}`)
	if !repeated.ApprovedAt.Equal(*approved.ApprovedAt) || api.countDeliveries(t) != 2 {
		t.Errorf("repeated approval = %+v with %d deliveries", repeated, api.countDeliveries(t))
	}
	api.expectError(t, http.MethodPost, path+"/approval", `{"version": 2}`, http.StatusConflict, "versionConflict")

	const texts = `"smsBody": "a", "emailSubject": "b", "emailBody": "c"`
	changes := []struct{ method, path, body string }{
		{http.MethodPut, "/brief", `{"version": 3, "brief": "a"}`},
		{http.MethodPost, "/segment", `{"version": 3}`},
		{http.MethodPatch, "/segment", `{"version": 3, "conditions": []}`},
		{http.MethodPost, "/audience", `{"version": 3}`},
		{http.MethodPost, "/content", `{"version": 3}`},
		{http.MethodPut, "/content", `{"version": 3, ` + texts + `}`},
		{http.MethodPut, "/channels", `{"version": 3, "channels": ["sms"]}`},
	}
	for _, change := range changes {
		api.expectError(t, change.method, path+change.path, change.body, http.StatusConflict, "campaignNotEditable")
	}

	expectListedStatus := func(expected string) {
		t.Helper()
		if body := api.request(http.MethodGet, "/api/campaigns", "").Body.String(); !strings.Contains(body, `"status":"`+expected+`"`) {
			t.Errorf("list = %s, want status %s", body, expected)
		}
	}
	expectListedStatus("sending")
	api.execute(t, "UPDATE deliveries SET status = 'sent'")
	expectListedStatus("completed")

	api.execute(t, "UPDATE campaigns SET status = 'cancelled', scheduled_at = now()")
	api.expectError(t, http.MethodPost, path+"/approval", `{"version": 3}`, http.StatusConflict, "campaignNotEditable")
}

func TestApprovalSendsNothingToAClosedChannel(t *testing.T) {
	api := newCampaignAPI(t)
	path := api.createApprovable(t)
	api.expectCampaign(t, http.MethodPut, path+"/channels", `{"version": 3, "channels": ["email"]}`)
	// Losing the consent of a closed channel takes no message away.
	api.execute(t, "UPDATE channel_consents SET is_granted = false WHERE channel = 'sms'")
	approved := api.expectCampaign(t, http.MethodPost, path+"/approval", `{"version": 4}`)
	if audience := approved.Audience; audience.SMS != 0 || audience.Email != 1 || *audience.RemovedAtApproval != 0 || api.countDeliveries(t) != 1 {
		t.Errorf("audience = %+v with %d deliveries", audience, api.countDeliveries(t))
	}
}

func TestBlockedApprovalQueuesNothing(t *testing.T) {
	api := newCampaignAPI(t)
	path := api.createCampaign(t)
	api.expectBlocked(t, path, `{"version": 1}`, campaign.BlockerSegmentMissing, campaign.BlockerContentMissing)
	api.expectCampaign(t, http.MethodPost, path+"/segment", `{"version": 1}`)

	// "A" makes the text 161 characters long.
	longSMS := strings.Repeat("ş", 160) + "{{first_name}}"
	api.expectCampaign(t, http.MethodPut, path+"/content",
		`{"version": 2, "smsBody": "`+longSMS+`", "emailSubject": "Konu", "emailBody": "Metin"}`)
	if details := api.expectBlocked(t, path, `{"version": 3}`, campaign.BlockerLimitExceeded); details.LimitReport == nil ||
		details.LimitReport.SMS.Exceeding != 1 || details.LimitReport.SMS.Excess != 1 {
		t.Errorf("limit report = %+v", details.LimitReport)
	}

	api.expectCampaign(t, http.MethodPut, path+"/content",
		`{"version": 3, "smsBody": "Selam", "emailSubject": "Konu", "emailBody": "Metin"}`)
	api.expectError(t, http.MethodPost, path+"/approval", `{"version": 3}`, http.StatusConflict, "versionConflict")
	api.expectError(t, http.MethodPost, path+"/approval", `{}`, http.StatusBadRequest, "requestInvalid")
	// A date must not be ignored: the messages would leave at once.
	api.expectError(t, http.MethodPost, path+"/approval", `{"version": 4, "scheduledAt": "2026-12-28T09:00:00Z"}`, http.StatusBadRequest, "requestInvalid")
	api.expectError(t, http.MethodPost, missingCampaignPath+"/approval", `{"version": 1}`, http.StatusNotFound, "notFound")

	api.execute(t, "UPDATE channel_consents SET is_granted = false")
	api.expectBlocked(t, path, `{"version": 4}`, campaign.BlockerAudienceEmpty)
}

func TestRecentSimilarCampaignIsAWarningOnly(t *testing.T) {
	api := newCampaignAPI(t)
	first := api.createApprovable(t)
	approved := api.expectCampaign(t, http.MethodPost, first+"/approval", `{"version": 3}`)
	findSimilar := func(read campaignResponse) []campaign.Warning {
		return slices.DeleteFunc(read.Warnings, func(warning campaign.Warning) bool {
			return warning.Code != campaign.WarningRecentSimilarCampaign
		})
	}
	if warnings := findSimilar(approved); len(warnings) != 0 {
		t.Errorf("a campaign is not similar to itself: %+v", warnings)
	}

	second := api.createApprovable(t)
	warnings := findSimilar(api.expectCampaign(t, http.MethodGet, second, ""))
	if len(warnings) != 1 || warnings[0].CampaignID != approved.ID || !warnings[0].ApprovedAt.Equal(*approved.ApprovedAt) {
		t.Errorf("warnings = %+v, want campaign %s", warnings, approved.ID)
	}

	api.execute(t, "UPDATE campaigns SET approved_at = approved_at - interval '61 minutes' WHERE status = 'approved'")
	if warnings := findSimilar(api.expectCampaign(t, http.MethodGet, second, "")); len(warnings) != 0 {
		t.Errorf("warnings after the period = %+v", warnings)
	}
	api.execute(t, "UPDATE campaigns SET approved_at = now() WHERE status = 'approved'")
	changed := api.expectCampaign(t, http.MethodPut, second+"/content",
		`{"version": 3, "smsBody": "Başka", "emailSubject": "Konu", "emailBody": "Metin"}`)
	if warnings := findSimilar(changed); len(warnings) != 0 {
		t.Errorf("warnings for other texts = %+v", warnings)
	}

	third := api.createApprovable(t)
	if repeated := api.expectCampaign(t, http.MethodPost, third+"/approval", `{"version": 3}`); repeated.Status != campaign.StatusSending {
		t.Errorf("a warning must not block the approval: %+v", repeated)
	}
}

// The marketer must see what is in the queue, also when the data of a customer changes later.
func TestApprovedCampaignShowsTheQueuedTexts(t *testing.T) {
	api := newCampaignAPI(t)
	path := api.createApprovable(t)
	approved := api.expectCampaign(t, http.MethodPost, path+"/approval", `{"version": 3}`)
	api.execute(t, "UPDATE users SET first_name = repeat('B', 200), city = 'Bursa'")

	read := api.expectCampaign(t, http.MethodGet, path, "")
	if !reflect.DeepEqual(read.LimitReport, approved.LimitReport) || len(read.ApprovalBlockers) != 0 {
		t.Errorf("limit report = %+v, blockers %v, want the ones of the approval", read.LimitReport.SMS, read.ApprovalBlockers)
	}
	previews := decode[[]previewResponse](t, api.request(http.MethodGet, path+"/previews", "").Body.String())
	if len(previews) != 1 || previews[0].SMS.Body != "Selam A, %50" || previews[0].Email.Subject != "Konu" || previews[0].Email.Body != "Selam Ankara" {
		t.Errorf("previews = %+v, SMS %+v, email %+v", previews, previews[0].SMS, previews[0].Email)
	}
}
