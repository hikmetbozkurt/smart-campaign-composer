package httpapi

import (
	"fmt"
	"net/http"
	"testing"
)

// A change and the campaign in its response belong together: when the response cannot be made, nothing is stored.
func TestFailedReadAfterSavingUndoesTheChange(t *testing.T) {
	api := newCampaignAPI(t)
	path := api.createAudience(t)
	api.streamContent(t, path, 2)
	const newTexts = `"smsBody": "yeni", "emailSubject": "yeni", "emailBody": "yeni"`

	renameColumn := func(from, to string) {
		t.Helper()
		if _, err := api.pool.Exec(t.Context(), "ALTER TABLE users RENAME COLUMN "+from+" TO "+to); err != nil {
			t.Fatalf("rename column: %v", err)
		}
	}
	renameColumn("first_name", "unreadable")
	api.expectError(t, http.MethodPut, path+"/content", `{"version": 3, `+newTexts+`}`, http.StatusInternalServerError, "internalError")
	api.expectError(t, http.MethodPut, path+"/channels", `{"version": 3, "channels": ["sms"]}`, http.StatusInternalServerError, "internalError")
	api.expectError(t, http.MethodPost, path+"/audience", `{"version": 3}`, http.StatusInternalServerError, "internalError")
	renameColumn("unreadable", "first_name")

	kept := api.expectCampaign(t, http.MethodGet, path, "")
	if kept.Version != 3 || kept.Content.SMSBody == "yeni" || len(kept.Channels) != 2 {
		t.Errorf("campaign after failed changes = %+v", kept)
	}
}

func TestLimitReportBelongsToTheAudienceInTheSameResponse(t *testing.T) {
	const changeCount = 100
	api := newCampaignAPI(t)
	path := api.createAudience(t)
	api.streamContent(t, path, 2)

	writerResult := make(chan error, 1)
	go func() {
		for i := range changeCount {
			if _, err := api.pool.Exec(t.Context(), "UPDATE channel_consents SET is_granted = NOT is_granted"); err != nil {
				writerResult <- err
				return
			}
			if response := api.request(http.MethodPost, path+"/audience", fmt.Sprintf(`{"version": %d}`, i+3)); response.Code != http.StatusOK {
				writerResult <- fmt.Errorf("refresh: %s", response.Body)
				return
			}
		}
		writerResult <- nil
	}()
	for {
		select {
		case err := <-writerResult:
			if err != nil {
				t.Fatal(err)
			}
			return
		default:
		}
		if read := api.expectCampaign(t, http.MethodGet, path, ""); read.LimitReport.SMS.Checked != read.Audience.SMS {
			t.Fatalf("version %d has %d SMS recipients, but the limit report checked %d",
				read.Version, read.Audience.SMS, read.LimitReport.SMS.Checked)
		}
	}
}
