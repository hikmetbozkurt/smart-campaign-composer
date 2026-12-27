package postgres

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/seed"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/campaign"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

const (
	campaignID      = "00000000-0000-0000-0000-000000000001"
	missingID       = "00000000-0000-0000-0000-000000000002"
	hostileCity     = "x'); DROP TABLE users; --"
	exampleRuleJSON = `{"outcome": "segment", "conditions": [
		{"field": "city", "operator": "in", "values": ["İstanbul"]},
		{"event": "cartAdded", "operator": "latestWithoutSubsequentEvent", "subsequentEvent": "purchase", "days": 30}],
		"unsupportedRequests": []}`
)

var installTime = time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)

// Everyone matched by the example brief on a clean installation (docs/architecture.md, section 9).
var exampleAudience = campaign.Audience{Matched: 791, SMS: 591, Email: 676, CalculatedAt: installTime}

func createCampaign(t *testing.T, pool *pgxpool.Pool, dataset seed.Dataset) *AudienceStore {
	t.Helper()
	if _, err := NewSeedStore(pool).InsertIfEmpty(t.Context(), func() seed.Dataset { return dataset }); err != nil {
		t.Fatalf("insert dataset: %v", err)
	}
	if _, err := pool.Exec(t.Context(), "INSERT INTO campaigns (id, brief) VALUES ($1, 'brief')", campaignID); err != nil {
		t.Fatalf("insert campaign: %v", err)
	}
	return NewAudienceStore(pool, day)
}

func parseRule(t *testing.T, ruleJSON string) segment.Rule {
	t.Helper()
	rule, err := segment.ParseRule([]byte(ruleJSON), []string{"İstanbul", "Ankara", hostileCity})
	if err != nil {
		t.Fatalf("ParseRule: %v", err)
	}
	return rule
}

func parseSingleConditionRule(t *testing.T, conditionJSON string) segment.Rule {
	t.Helper()
	return parseRule(t, `{"outcome": "segment", "conditions": [`+conditionJSON+`], "unsupportedRequests": []}`)
}

func selectUsers(t *testing.T, pool *pgxpool.Pool, conditionJSON string) []int64 {
	t.Helper()
	var arguments queryArguments
	filter, err := buildSegmentFilter(parseSingleConditionRule(t, conditionJSON), installTime, &arguments)
	if err != nil {
		t.Fatalf("buildSegmentFilter: %v", err)
	}
	return readColumn[int64](t, pool, "SELECT u.id FROM users u WHERE "+filter+" ORDER BY u.id", arguments...)
}

func readColumn[Value any](t *testing.T, pool *pgxpool.Pool, query string, arguments ...any) []Value {
	t.Helper()
	rows, _ := pool.Query(t.Context(), query, arguments...)
	values, err := pgx.CollectRows(rows, pgx.RowTo[Value])
	if err != nil {
		t.Fatalf("read column: %v", err)
	}
	return values
}

// audienceOf makes the audience comparable: the database returns the time in the local zone.
func audienceOf(stored campaign.Campaign) campaign.Audience {
	if stored.Audience == nil {
		return campaign.Audience{}
	}
	audience := *stored.Audience
	audience.CalculatedAt = audience.CalculatedAt.UTC()
	return audience
}

func TestSaveSegmentFindsAbandonedCarts(t *testing.T) {
	pool := createMigratedPool(t)
	store := createCampaign(t, pool, seed.Generate(installTime))
	saved, err := store.SaveSegment(t.Context(), campaignID, 1, parseRule(t, exampleRuleJSON), installTime)
	if err != nil {
		t.Fatalf("SaveSegment: %v", err)
	}
	audience := audienceOf(saved)
	if audience != exampleAudience {
		t.Errorf("audience = %+v, want %+v", audience, exampleAudience)
	}

	const savedPeopleQuery = `
		SELECT u.email FROM campaign_audience a JOIN users u ON u.id = a.user_id
		WHERE a.campaign_id = $1 AND a.channel = $2`
	for channel, expectedCount := range map[string]int{"sms": audience.SMS, "email": audience.Email} {
		emails := readColumn[string](t, pool, savedPeopleQuery, campaignID, channel)
		if len(emails) != expectedCount {
			t.Errorf("saved %s people = %d, want %d", channel, len(emails), expectedCount)
		}
		for _, scenario := range seed.CartScenarios() {
			if slices.Contains(emails, scenario.Email) != scenario.IsCartAbandoned {
				t.Errorf("%s: %s in the audience = %t, want %t", channel, scenario.Email, !scenario.IsCartAbandoned, scenario.IsCartAbandoned)
			}
		}
	}
}

// Nobody has consent here, so Matched also proves that consent does not change the rule.
func TestSaveSegmentSupportsEveryCondition(t *testing.T) {
	const (
		regular = iota + 1
		newcomer
		browser
	)
	daysAgo := func(days int) time.Time { return installTime.Add(-time.Duration(days) * day) }
	dataset := seed.Dataset{
		Users: []seed.User{
			{ID: regular, FirstName: "A", LastName: "A", Email: "a", Phone: "1", City: "Ankara", RegisteredAt: daysAgo(400)},
			{ID: newcomer, FirstName: "B", LastName: "B", Email: "b", Phone: "2", City: hostileCity, RegisteredAt: daysAgo(5)},
			{ID: browser, FirstName: "C", LastName: "C", Email: "c", Phone: "3", City: "İstanbul", RegisteredAt: daysAgo(30)},
		},
		Events: []seed.Event{
			{UserID: regular, Type: segment.EventPurchase, AmountKurus: 100_00, OccurredAt: daysAgo(100)},
			{UserID: regular, Type: segment.EventPurchase, AmountKurus: 50_50, OccurredAt: daysAgo(30)},
			{UserID: browser, Type: segment.EventCartAdded, OccurredAt: daysAgo(10)},
		},
	}
	testCases := []struct {
		condition string
		expected  []int64
	}{
		{`{"field": "city", "operator": "in", "values": ["Ankara", "İstanbul"]}`, []int64{regular, browser}},
		{`{"field": "city", "operator": "in", "values": ["x'); DROP TABLE users; --"]}`, []int64{newcomer}},
		{`{"field": "city", "operator": "notIn", "values": ["Ankara"]}`, []int64{newcomer, browser}},
		{`{"event": "cartAdded", "operator": "withinDays", "days": 10}`, []int64{browser}},
		{`{"event": "cartAdded", "operator": "withinDays", "days": 9}`, nil},
		{`{"event": "cartAdded", "operator": "notWithinDays", "days": 10}`, []int64{regular, newcomer}},
		{`{"event": "purchase", "operator": "withinDays", "days": 30}`, []int64{regular}},
		{`{"event": "purchase", "operator": "notWithinDays", "days": 29}`, []int64{regular, newcomer, browser}},
		{`{"event": "cartAdded", "operator": "latestWithoutSubsequentEvent", "subsequentEvent": "purchase", "days": 30}`, []int64{browser}},
		{`{"field": "purchaseCount", "operator": "atLeast", "value": 2}`, []int64{regular}},
		{`{"field": "purchaseCount", "operator": "atMost", "value": 0}`, []int64{newcomer, browser}},
		{`{"field": "totalSpent", "operator": "atLeast", "value": 150.5}`, []int64{regular}},
		{`{"field": "totalSpent", "operator": "atLeast", "value": 150.51}`, nil},
		{`{"field": "totalSpent", "operator": "atMost", "value": 150.49}`, []int64{newcomer, browser}},
		{`{"field": "registeredAt", "operator": "withinDays", "days": 30}`, []int64{newcomer, browser}},
		{`{"field": "registeredAt", "operator": "notWithinDays", "days": 30}`, []int64{regular}},
	}

	pool := createMigratedPool(t)
	store := createCampaign(t, pool, dataset)
	for i, testCase := range testCases {
		t.Run(testCase.condition, func(t *testing.T) {
			if userIDs := selectUsers(t, pool, testCase.condition); !slices.Equal(userIDs, testCase.expected) {
				t.Errorf("selected users = %v, want %v", userIDs, testCase.expected)
			}
			rule := parseSingleConditionRule(t, testCase.condition)
			saved, err := store.SaveSegment(t.Context(), campaignID, i+1, rule, installTime)
			expected := campaign.Audience{Matched: len(testCase.expected), CalculatedAt: installTime}
			if err != nil || audienceOf(saved) != expected {
				t.Errorf("SaveSegment = %+v, %v, want %+v", saved.Audience, err, expected)
			}
		})
	}
}

// Imported data or a wrong clock can put an event after now. A rule describes the past, so it must not count.
func TestSegmentFilterIgnoresTheFuture(t *testing.T) {
	const (
		cartOnly = iota + 1
		boughtBeforeFutureCart
		unregistered
	)
	past, future := installTime.Add(-5*day), installTime.Add(day)
	pool := createMigratedPool(t)
	createCampaign(t, pool, seed.Dataset{
		Users: []seed.User{
			{ID: cartOnly, FirstName: "A", LastName: "A", Email: "a", Phone: "1", RegisteredAt: past},
			{ID: boughtBeforeFutureCart, FirstName: "B", LastName: "B", Email: "b", Phone: "2", RegisteredAt: past},
			{ID: unregistered, FirstName: "C", LastName: "C", Email: "c", Phone: "3", RegisteredAt: future},
		},
		Events: []seed.Event{
			{UserID: cartOnly, Type: segment.EventCartAdded, OccurredAt: past},
			{UserID: boughtBeforeFutureCart, Type: segment.EventCartAdded, OccurredAt: past},
			{UserID: boughtBeforeFutureCart, Type: segment.EventPurchase, AmountKurus: 100_00, OccurredAt: past},
			{UserID: cartOnly, Type: segment.EventPurchase, AmountKurus: 100_00, OccurredAt: future},
			{UserID: boughtBeforeFutureCart, Type: segment.EventCartAdded, OccurredAt: future},
			{UserID: unregistered, Type: segment.EventCartAdded, OccurredAt: future},
		},
	})
	testCases := []struct {
		condition string
		expected  []int64
	}{
		{`{"event": "cartAdded", "operator": "withinDays", "days": 30}`, []int64{cartOnly, boughtBeforeFutureCart}},
		{`{"event": "purchase", "operator": "notWithinDays", "days": 30}`, []int64{cartOnly, unregistered}},
		{`{"event": "cartAdded", "operator": "latestWithoutSubsequentEvent", "subsequentEvent": "purchase", "days": 30}`, []int64{cartOnly}},
		{`{"field": "purchaseCount", "operator": "atLeast", "value": 1}`, []int64{boughtBeforeFutureCart}},
		{`{"field": "totalSpent", "operator": "atMost", "value": 0}`, []int64{cartOnly, unregistered}},
		{`{"field": "registeredAt", "operator": "withinDays", "days": 30}`, []int64{cartOnly, boughtBeforeFutureCart}},
		{`{"field": "registeredAt", "operator": "notWithinDays", "days": 1}`, []int64{cartOnly, boughtBeforeFutureCart}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.condition, func(t *testing.T) {
			if userIDs := selectUsers(t, pool, testCase.condition); !slices.Equal(userIDs, testCase.expected) {
				t.Errorf("selected users = %v, want %v", userIDs, testCase.expected)
			}
		})
	}
}

func TestSaveSegmentSelectsEveryoneOnlyWhenAskedTo(t *testing.T) {
	store := createCampaign(t, createMigratedPool(t), seed.Generate(installTime))
	if _, err := store.SaveSegment(t.Context(), campaignID, 1, segment.Rule{}, installTime); !errors.Is(err, segment.ErrInvalidRule) {
		t.Errorf("error for an empty rule = %v, want ErrInvalidRule", err)
	}
	allUsers := parseRule(t, `{"outcome": "allUsers", "conditions": [], "unsupportedRequests": []}`)
	saved, err := store.SaveSegment(t.Context(), campaignID, 1, allUsers, installTime)
	if err != nil || saved.Audience.Matched != seed.UserCount {
		t.Errorf("audience of everyone = %+v, %v", saved.Audience, err)
	}
}

func TestRefreshAudienceUsesCurrentData(t *testing.T) {
	pool := createMigratedPool(t)
	store := createCampaign(t, pool, seed.Generate(installTime))
	if _, err := store.SaveSegment(t.Context(), campaignID, 1, parseRule(t, exampleRuleJSON), installTime); err != nil {
		t.Fatalf("SaveSegment: %v", err)
	}
	refreshTime := installTime.Add(time.Minute)
	abandonedCart := seed.CartScenarios()[0]
	_, err := pool.Exec(t.Context(), `
		INSERT INTO user_events (user_id, event_type, amount, occurred_at)
		SELECT id, 'purchase', 10, $2 FROM users WHERE email = $1`, abandonedCart.Email, refreshTime)
	if err != nil {
		t.Fatalf("insert purchase: %v", err)
	}

	refreshed, err := store.RefreshAudience(t.Context(), campaignID, 2, refreshTime)
	if err != nil {
		t.Fatalf("RefreshAudience: %v", err)
	}
	expected := campaign.Audience{
		Matched: exampleAudience.Matched - 1, SMS: exampleAudience.SMS - 1, Email: exampleAudience.Email - 1, CalculatedAt: refreshTime,
	}
	if audience := audienceOf(refreshed); audience != expected {
		t.Errorf("audience = %+v, want %+v", audience, expected)
	}
	savedCount := readColumn[int](t, pool, "SELECT count(*) FROM campaign_audience WHERE campaign_id = $1", campaignID)[0]
	if savedCount != expected.SMS+expected.Email {
		t.Errorf("saved rows = %d, want %d", savedCount, expected.SMS+expected.Email)
	}
	if version := readColumn[int](t, pool, "SELECT version FROM campaigns")[0]; version != 3 {
		t.Errorf("version = %d, want 3", version)
	}
}

func TestAudienceChangeIsRejected(t *testing.T) {
	pool := createMigratedPool(t)
	store := createCampaign(t, pool, seed.Generate(installTime))
	rule := parseRule(t, exampleRuleJSON)
	expectError := func(operation string, err, expected error) {
		t.Helper()
		if !errors.Is(err, expected) {
			t.Errorf("%s: error = %v, want %v", operation, err, expected)
		}
	}

	_, err := store.RefreshAudience(t.Context(), campaignID, 1, installTime)
	expectError("refresh without a segment", err, campaign.ErrSegmentMissing)
	_, err = store.SaveSegment(t.Context(), missingID, 1, rule, installTime)
	expectError("save for a missing campaign", err, campaign.ErrNotFound)
	if _, err := store.SaveSegment(t.Context(), campaignID, 1, rule, installTime); err != nil {
		t.Fatalf("SaveSegment: %v", err)
	}
	_, err = store.SaveSegment(t.Context(), campaignID, 1, rule, installTime)
	expectError("save with an old version", err, campaign.ErrVersionConflict)
	_, err = store.RefreshAudience(t.Context(), campaignID, 1, installTime)
	expectError("refresh with an old version", err, campaign.ErrVersionConflict)

	approval := approveCampaign + `, fingerprint = 'hash', sms_body = 'text', email_subject = 'subject', email_body = 'text'`
	if _, err := pool.Exec(t.Context(), approval); err != nil {
		t.Fatalf("approve campaign: %v", err)
	}
	_, err = store.SaveSegment(t.Context(), campaignID, 2, rule, installTime)
	expectError("save after approval", err, campaign.ErrNotEditable)
	savedCount := readColumn[int](t, pool, "SELECT count(*) FROM campaign_audience")[0]
	if savedCount != exampleAudience.SMS+exampleAudience.Email {
		t.Errorf("rejected changes left %d saved rows, want %d", savedCount, exampleAudience.SMS+exampleAudience.Email)
	}
}
