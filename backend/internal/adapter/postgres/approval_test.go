package postgres

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/seed"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/campaign"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
)

// The customers change between preview and approval, then eight approvals arrive at the same moment.
func TestSimultaneousApprovalsQueueEveryMessageOnce(t *testing.T) {
	const approvalCount = 8
	pool := createMigratedPool(t)
	audiences := createCampaign(t, pool, seed.Generate(installTime))
	// The default pool can be smaller, and approvals that wait for a connection are not simultaneous.
	approvalConfig := pool.Config()
	approvalConfig.MaxConns = approvalCount
	approvalPool, err := pgxpool.NewWithConfig(t.Context(), approvalConfig)
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	defer approvalPool.Close()
	campaigns := NewCampaignStore(approvalPool, day)
	if _, err := audiences.SaveSegment(t.Context(), campaignID, 1, parseRule(t, exampleRuleJSON), installTime); err != nil {
		t.Fatalf("SaveSegment: %v", err)
	}
	texts := content.Texts{SMSBody: "Selam {{first_name}}", EmailSubject: "Konu {{first_name}}", EmailBody: "Merhaba {{last_name}}, {{city}}"}
	if _, err := campaigns.SaveContent(t.Context(), campaignID, 2, texts); err != nil {
		t.Fatalf("SaveContent: %v", err)
	}

	var abandonedCarts []string
	for _, scenario := range seed.CartScenarios() {
		if scenario.IsCartAbandoned {
			abandonedCarts = append(abandonedCarts, scenario.Email)
		}
	}
	buyer, withdrawer := abandonedCarts[0], abandonedCarts[1]
	// Matched by the rule, but the preview did not show an SMS to this person.
	lateConsent := readColumn[int64](t, pool, `
		SELECT c.user_id FROM channel_consents c JOIN campaign_audience a ON a.user_id = c.user_id
		WHERE c.channel = 'sms' AND NOT c.is_granted ORDER BY c.user_id LIMIT 1`)[0]
	approvalTime := installTime.Add(time.Minute)
	changes := []struct {
		statement string
		arguments []any
	}{
		{`INSERT INTO user_events (user_id, event_type, amount, occurred_at)
		  SELECT id, 'purchase', 10, $2 FROM users WHERE email = $1`, []any{buyer, approvalTime}},
		{`UPDATE channel_consents SET is_granted = false
		  WHERE channel = 'sms' AND user_id = (SELECT id FROM users WHERE email = $1)`, []any{withdrawer}},
		{`UPDATE channel_consents SET is_granted = true WHERE channel = 'sms' AND user_id = $1`, []any{lateConsent}},
	}
	for _, change := range changes {
		if tag, err := pool.Exec(t.Context(), change.statement, change.arguments...); err != nil || tag.RowsAffected() != 1 {
			t.Fatalf("%s: %v, %v", change.statement, tag, err)
		}
	}

	var (
		approved [approvalCount]campaign.Campaign
		errs     [approvalCount]error
		group    sync.WaitGroup
	)
	for i := range approvalCount {
		group.Go(func() {
			approved[i], errs[i] = campaigns.Approve(t.Context(), campaignID, 3, func() time.Time { return approvalTime })
		})
	}
	group.Wait()
	for i, result := range approved {
		if errs[i] != nil {
			t.Fatalf("approval %d: %v", i, errs[i])
		}
		// The buyer loses both messages, the withdrawer only the SMS.
		if result.Audience.SMS != exampleAudience.SMS-2 || result.Audience.Email != exampleAudience.Email-1 ||
			*result.Audience.RemovedAtApproval != 2 || result.Status != campaign.StatusSending || result.Version != 3 ||
			!result.ApprovedAt.Equal(*approved[0].ApprovedAt) {
			t.Errorf("approval %d = %+v, audience %+v", i, result, result.Audience)
		}
	}

	if count := readColumn[int](t, pool, "SELECT count(*) FROM deliveries")[0]; count != exampleAudience.SMS+exampleAudience.Email-3 {
		t.Errorf("deliveries = %d, want %d", count, exampleAudience.SMS+exampleAudience.Email-3)
	}
	if left := readColumn[int](t, pool, "SELECT count(*) FROM campaign_audience")[0]; left != 0 {
		t.Errorf("saved audience after the approval = %d, want 0", left)
	}
	const channelsQuery = "SELECT channel FROM deliveries d JOIN users u ON u.id = d.user_id WHERE u.email = $1 ORDER BY channel"
	if channels := readColumn[string](t, pool, channelsQuery, buyer); len(channels) != 0 {
		t.Errorf("the person who bought gets %v", channels)
	}
	if channels := readColumn[string](t, pool, channelsQuery, withdrawer); !slices.Equal(channels, []string{"email"}) {
		t.Errorf("the person who withdrew the SMS consent gets %v", channels)
	}
	if added := readColumn[int](t, pool, "SELECT count(*) FROM deliveries WHERE channel = 'sms' AND user_id = $1", lateConsent)[0]; added != 0 {
		t.Error("a person who was not in the preview gets an SMS")
	}
	// Every row has the right address and the personalized text.
	const wrongRowsQuery = `
		SELECT count(*) FROM deliveries d JOIN users u ON u.id = d.user_id
		WHERE d.status <> 'queued' OR (d.recipient_address, d.subject, d.body) IS DISTINCT FROM (
			CASE d.channel WHEN 'sms' THEN u.phone ELSE u.email END,
			CASE d.channel WHEN 'email' THEN 'Konu ' || u.first_name END,
			CASE d.channel WHEN 'sms' THEN 'Selam ' || u.first_name ELSE 'Merhaba ' || u.last_name || ', ' || u.city END)`
	if wrong := readColumn[int](t, pool, wrongRowsQuery)[0]; wrong != 0 {
		t.Errorf("deliveries with a wrong address or text = %d", wrong)
	}
}

// The approval waits behind another change of the campaign, and a customer buys in the meantime.
func TestApprovalSeesAPurchaseMadeWhileItWaited(t *testing.T) {
	pool := createMigratedPool(t)
	audiences := createCampaign(t, pool, seed.Generate(installTime))
	campaigns := NewCampaignStore(pool, day)
	if _, err := audiences.SaveSegment(t.Context(), campaignID, 1, parseRule(t, exampleRuleJSON), installTime); err != nil {
		t.Fatalf("SaveSegment: %v", err)
	}
	if _, err := campaigns.SaveContent(t.Context(), campaignID, 2, content.Texts{SMSBody: "a", EmailSubject: "b", EmailBody: "c"}); err != nil {
		t.Fatalf("SaveContent: %v", err)
	}

	otherChange, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	defer otherChange.Rollback(t.Context())
	if _, err := otherChange.Exec(t.Context(), "SELECT FROM campaigns WHERE id = $1 FOR UPDATE", campaignID); err != nil {
		t.Fatalf("lock campaign: %v", err)
	}

	var minutesPassed atomic.Int64
	readClock := func() time.Time { return installTime.Add(time.Duration(minutesPassed.Load()) * time.Minute) }
	approvalResult := make(chan error, 1)
	go func() {
		_, err := campaigns.Approve(t.Context(), campaignID, 3, readClock)
		approvalResult <- err
	}()
	const waitingQuery = "SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'"
	for deadline := time.Now().Add(10 * time.Second); readColumn[int](t, pool, waitingQuery)[0] == 0; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the approval does not wait for the lock")
		}
	}

	buyer := seed.CartScenarios()[0].Email
	minutesPassed.Store(1)
	_, err = pool.Exec(t.Context(), `
		INSERT INTO user_events (user_id, event_type, amount, occurred_at)
		SELECT id, 'purchase', 10, $2 FROM users WHERE email = $1`, buyer, readClock())
	if err != nil {
		t.Fatalf("insert purchase: %v", err)
	}
	if err := otherChange.Commit(t.Context()); err != nil {
		t.Fatalf("release the campaign: %v", err)
	}
	if err := <-approvalResult; err != nil {
		t.Fatalf("Approve: %v", err)
	}
	const deliveriesQuery = "SELECT count(*) FROM deliveries d JOIN users u ON u.id = d.user_id WHERE u.email = $1"
	if count := readColumn[int](t, pool, deliveriesQuery, buyer)[0]; count != 0 {
		t.Errorf("the person who bought gets %d messages", count)
	}
}
