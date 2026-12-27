package httpapi

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/postgres"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/campaign"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/testdatabase"
)

const (
	progressInterval    = 10 * time.Millisecond
	approvedPath        = "/api/campaigns/" + testdatabase.ApprovedCampaignID
	trackingTestTimeout = 10 * time.Second
)

// progressStream is a connected browser.
type progressStream struct {
	t      *testing.T
	body   io.ReadCloser
	reader *bufio.Reader
}

func openProgress(t *testing.T, serverURL, path string) *progressStream {
	t.Helper()
	client := http.Client{Timeout: trackingTestTimeout}
	response, err := client.Get(serverURL + path + "/events")
	if err != nil {
		t.Fatalf("open the stream: %v", err)
	}
	t.Cleanup(func() { response.Body.Close() })
	if response.StatusCode != http.StatusOK || response.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("stream = %d %s", response.StatusCode, response.Header)
	}
	return &progressStream{t: t, body: response.Body, reader: bufio.NewReader(response.Body)}
}

// next returns false when the server has closed the stream.
func (s *progressStream) next() (progressResponse, bool) {
	s.t.Helper()
	var progress progressResponse
	for {
		line, err := s.reader.ReadString('\n')
		if err == io.EOF {
			return progress, false
		}
		if err != nil {
			s.t.Fatalf("read the stream: %v", err)
		}
		if eventJSON, isData := strings.CutPrefix(line, "data: "); isData {
			if err := json.Unmarshal([]byte(eventJSON), &progress); err != nil {
				s.t.Fatalf("read %s: %v", line, err)
			}
			return progress, true
		}
	}
}

func TestProgressIsLiveUntilTheCampaignIsCompleted(t *testing.T) {
	api := newCampaignAPI(t)
	path := api.createApprovable(t)
	api.expectCampaign(t, http.MethodPost, path+"/approval", `{"version": 3}`)
	server := httptest.NewServer(api.mux)
	defer server.Close()

	stream := openProgress(t, server.URL, path)
	first, _ := stream.next()
	if first.Status != campaign.StatusSending || len(first.Channels) != 2 || first.Channels[delivery.ChannelSMS].Queued != 1 {
		t.Fatalf("first event = %+v", first)
	}
	api.execute(t, "UPDATE deliveries SET status = 'sent' WHERE channel = 'sms'")
	for {
		progress, isOpen := stream.next()
		if !isOpen {
			t.Fatal("the stream ended too early")
		}
		if progress.Channels[delivery.ChannelSMS].Sent == 1 {
			break
		}
	}

	// The connection is lost and the rest happens without it: the first event is complete again.
	stream.body.Close()
	api.execute(t, "UPDATE deliveries SET status = 'skipped', status_reason = 'consentWithdrawn' WHERE channel = 'email'")
	stream = openProgress(t, server.URL, path)
	last, _ := stream.next()
	if last.Status != campaign.StatusCompleted || last.Channels[delivery.ChannelSMS].Sent != 1 || last.Channels[delivery.ChannelEmail].Skipped != 1 {
		t.Errorf("event after the reconnect = %+v", last)
	}
	if extra, isOpen := stream.next(); isOpen {
		t.Errorf("the stream goes on after the end: %+v", extra)
	}
}

func TestProgressEndsWithTheServer(t *testing.T) {
	api := newCampaignAPI(t)
	path := api.createCampaign(t)
	stopping := make(chan struct{})
	mux := http.NewServeMux()
	NewTrackingHandler(postgres.NewTrackingStore(api.pool), time.Hour, stopping, slog.New(slog.DiscardHandler)).RegisterRoutes(mux)
	server := httptest.NewServer(mux)
	defer server.Close()
	stream := openProgress(t, server.URL, path)
	if draft, _ := stream.next(); draft.Status != campaign.StatusDraft || len(draft.Channels) != 0 {
		t.Errorf("progress of a draft = %+v", draft)
	}
	close(stopping)
	if _, isOpen := stream.next(); isOpen {
		t.Error("the stream does not end with the server")
	}
}

func (a *campaignAPI) listDeliveries(t *testing.T, query string) deliveriesResponse {
	t.Helper()
	recorder := a.request(http.MethodGet, approvedPath+"/deliveries"+query, "")
	var page deliveriesResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &page); err != nil || recorder.Code != http.StatusOK {
		t.Fatalf("deliveries%s = %d %s", query, recorder.Code, recorder.Body)
	}
	return page
}

// newSendingAPI has an approved campaign for 60 people on both channels.
func newSendingAPI(t *testing.T) *campaignAPI {
	t.Helper()
	api := newCampaignAPI(t)
	api.execute(t, "TRUNCATE users CASCADE")
	testdatabase.InsertDeliveries(t, api.pool, 60, "sms", "email")
	return api
}

func TestDeliveriesComeInPages(t *testing.T) {
	api := newSendingAPI(t)
	seen := map[string]bool{}
	var pageSizes []int
	query := ""
	for {
		page := api.listDeliveries(t, query)
		pageSizes = append(pageSizes, len(page.Deliveries))
		for _, listed := range page.Deliveries {
			seen[listed.ID] = true
		}
		if page.NextCursor == nil {
			break
		}
		// A status that changes between two pages must not move anybody.
		api.execute(t, "UPDATE deliveries SET status = 'sent' WHERE id = (SELECT id FROM deliveries WHERE status = 'queued' ORDER BY id DESC LIMIT 1)")
		query = "?cursor=" + *page.NextCursor
	}
	if fmt.Sprint(pageSizes) != "[50 50 20]" || len(seen) != 120 {
		t.Errorf("pages = %v with %d different deliveries, want [50 50 20] with 120", pageSizes, len(seen))
	}
}

func TestDeliveriesOfAStatusMissNobody(t *testing.T) {
	api := newSendingAPI(t)
	// The people of the second half are done first.
	api.execute(t, "UPDATE deliveries SET status = 'sent' WHERE user_id > 30")
	first := api.listDeliveries(t, "?status=sent")
	// The others follow while the marketer reads the first page.
	api.execute(t, "UPDATE deliveries SET status = 'sent' WHERE user_id <= 30")
	seen := map[string]bool{}
	for page := first; ; page = api.listDeliveries(t, "?status=sent&cursor="+*page.NextCursor) {
		for _, listed := range page.Deliveries {
			if seen[listed.ID] {
				t.Errorf("delivery %s is listed twice", listed.ID)
			}
			seen[listed.ID] = true
		}
		if page.NextCursor == nil {
			break
		}
	}
	if len(seen) != 120 {
		t.Errorf("the pages show %d of 120 sent messages", len(seen))
	}
}

func TestDeliveriesAreFiltered(t *testing.T) {
	api := newSendingAPI(t)
	api.execute(t, "UPDATE deliveries SET status = 'failed', status_reason = 'rejected' WHERE user_id = 7 AND channel = 'email'")
	api.execute(t, "UPDATE channel_consents SET is_granted = false WHERE user_id = 7 AND channel = 'email'")
	api.execute(t, `INSERT INTO delivery_attempts (delivery_id, attempt_number, outcome)
		SELECT id, 1, 'rejected' FROM deliveries WHERE status = 'failed'`)

	page := api.listDeliveries(t, "?status=failed&channel=email")
	if len(page.Deliveries) != 1 || page.NextCursor != nil {
		t.Fatalf("failed emails = %+v", page)
	}
	failed := page.Deliveries[0]
	if failed.UserID != 7 || failed.FirstName != "Ayşe" || failed.City != "İstanbul" || failed.StatusReason == nil ||
		*failed.StatusReason != delivery.ReasonRejected || failed.AttemptCount != 1 || failed.HasConsent {
		t.Errorf("failed email = %+v", failed)
	}
	if page := api.listDeliveries(t, "?status=failed&channel=sms"); page.Deliveries == nil || len(page.Deliveries) != 0 {
		t.Errorf("failed sms = %+v, want an empty list", page)
	}
	for _, query := range []string{"?status=lost", "?channel=fax", "?cursor=1", "?cursor=1_1", "?cursor=9223372036854775807_" + testdatabase.ApprovedCampaignID} {
		api.expectError(t, http.MethodGet, approvedPath+"/deliveries"+query, "", http.StatusBadRequest, "requestInvalid")
	}
	api.expectError(t, http.MethodGet, missingCampaignPath+"/deliveries", "", http.StatusNotFound, "notFound")
	api.expectError(t, http.MethodGet, missingCampaignPath+"/events", "", http.StatusNotFound, "notFound")
}

func TestConsentIsChanged(t *testing.T) {
	api := newCampaignAPI(t)
	readConsents := func() string {
		var consents string
		err := api.pool.QueryRow(t.Context(), `
			SELECT string_agg(user_id || channel || is_granted || (changed_at > '2026-12-26 12:00Z'), ' ' ORDER BY user_id, channel)
			FROM channel_consents`).Scan(&consents)
		if err != nil {
			t.Fatalf("read consents: %v", err)
		}
		return consents
	}
	// The seed is from a fixed day; only a real change gets a new time.
	api.execute(t, "UPDATE channel_consents SET changed_at = '2026-12-01Z'")
	steps := []struct{ path, body, expected string }{
		{"/api/users/1/consents/email", `{"isGranted": true}`, "1emailtruefalse 1smstruefalse"},
		{"/api/users/1/consents/email", `{"isGranted": false}`, "1emailfalsetrue 1smstruefalse"},
		{"/api/users/2/consents/sms", `{"isGranted": true}`, "1emailfalsetrue 1smstruefalse 2smstruetrue"},
	}
	for _, step := range steps {
		recorder := api.request(http.MethodPut, step.path, step.body)
		if consents := readConsents(); recorder.Code != http.StatusOK || consents != step.expected {
			t.Errorf("%s %s = %d, consents %q, want %q", step.path, step.body, recorder.Code, consents, step.expected)
		}
	}

	before := readConsents()
	for _, body := range []string{`{}`, `{"isGranted": null}`, `{"isGranted": "no"}`} {
		api.expectError(t, http.MethodPut, "/api/users/1/consents/sms", body, http.StatusBadRequest, "requestInvalid")
	}
	api.expectError(t, http.MethodPut, "/api/users/1/consents/fax", `{"isGranted": false}`, http.StatusBadRequest, "requestInvalid")
	for _, person := range []string{"999", "ayse"} {
		api.expectError(t, http.MethodPut, "/api/users/"+person+"/consents/sms", `{"isGranted": false}`, http.StatusNotFound, "notFound")
	}
	if after := readConsents(); after != before {
		t.Errorf("refused requests changed the consents to %q", after)
	}
}
