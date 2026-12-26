package main

import (
	"log/slog"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/seed"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/testdatabase"
)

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
}
