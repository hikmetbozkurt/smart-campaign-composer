package main

import (
	"log/slog"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/seed"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/testdatabase"
)

const abandonedCartDays = 30

type tableCounts struct {
	Users, IstanbulUsers, SMSConsents, EmailConsents, CartEvents, PurchaseEvents, ChannelLimits int
}

// Every clean installation must show these numbers. A deliberate change of the seed updates them.
var expectedCounts = tableCounts{
	Users:          seed.UserCount,
	IstanbulUsers:  1488,
	SMSConsents:    3787,
	EmailConsents:  4249,
	CartEvents:     14912,
	PurchaseEvents: 6256,
	ChannelLimits:  2,
}

const countQuery = `
SELECT (SELECT count(*) FROM users),
       (SELECT count(*) FROM users WHERE city = 'İstanbul'),
       (SELECT count(*) FROM channel_consents WHERE channel = 'sms' AND is_granted),
       (SELECT count(*) FROM channel_consents WHERE channel = 'email' AND is_granted),
       (SELECT count(*) FROM user_events WHERE event_type = 'cartAdded'),
       (SELECT count(*) FROM user_events WHERE event_type = 'purchase'),
       (SELECT count(*) FROM channel_limits)`

const abandonedCartScenarioQuery = `
SELECT u.email
FROM users u
JOIN LATERAL (
    SELECT id, occurred_at FROM user_events
    WHERE user_id = u.id AND event_type = 'cartAdded'
    ORDER BY occurred_at DESC, id DESC LIMIT 1
) cart ON cart.occurred_at >= $1::timestamptz - make_interval(days => $2)
WHERE u.email = ANY ($3)
  AND NOT EXISTS (
    SELECT FROM user_events p
    WHERE p.user_id = u.id AND p.event_type = 'purchase'
      AND (p.occurred_at, p.id) > (cart.occurred_at, cart.id))`

func TestPrepareDatabaseTwiceGivesTheSameSeed(t *testing.T) {
	databaseURL := testdatabase.Create(t)
	installTime := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	connection, err := pgx.Connect(t.Context(), databaseURL)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer connection.Close(t.Context())

	for _, runTime := range []time.Time{installTime, installTime.Add(time.Hour)} {
		if err := prepareDatabase(t.Context(), databaseURL, slog.New(slog.DiscardHandler), runTime); err != nil {
			t.Fatalf("prepareDatabase: %v", err)
		}
		rows, _ := connection.Query(t.Context(), countQuery)
		counts, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[tableCounts])
		if err != nil {
			t.Fatalf("count rows: %v", err)
		}
		if counts != expectedCounts {
			t.Errorf("counts = %+v, want %+v", counts, expectedCounts)
		}
	}

	var scenarioEmails, expectedEmails []string
	for _, scenario := range seed.CartScenarios() {
		scenarioEmails = append(scenarioEmails, scenario.Email)
		if scenario.IsCartAbandoned {
			expectedEmails = append(expectedEmails, scenario.Email)
		}
	}
	rows, _ := connection.Query(t.Context(), abandonedCartScenarioQuery, installTime, abandonedCartDays, scenarioEmails)
	abandonedEmails, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("find abandoned carts: %v", err)
	}
	slices.Sort(expectedEmails)
	slices.Sort(abandonedEmails)
	if !slices.Equal(abandonedEmails, expectedEmails) {
		t.Errorf("abandoned carts = %v, want %v", abandonedEmails, expectedEmails)
	}
}
