package testdatabase

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ApprovedCampaignID is the campaign of InsertDeliveries.
const ApprovedCampaignID = "0198c0de-0000-7000-8000-00000000000a"

// InsertDeliveries adds people with consent for both channels, numbered from 1, and an approved campaign
// with one queued message for each person on each of the channels.
func InsertDeliveries(t *testing.T, pool *pgxpool.Pool, peopleCount int, channels ...string) {
	t.Helper()
	statements := []struct {
		text      string
		arguments []any
	}{
		{`INSERT INTO users (id, first_name, last_name, email, phone, city, registered_at)
		  SELECT i, 'Ayşe', 'Yılmaz', 'person' || i || '@example.com', '+90500' || lpad(i::text, 7, '0'), 'İstanbul', now()
		  FROM generate_series(1, $1::integer) AS i`, []any{peopleCount}},
		{`INSERT INTO channel_consents (user_id, channel, is_granted)
		  SELECT id, channel, true FROM users CROSS JOIN unnest('{sms,email}'::text[]) AS channel`, nil},
		{`INSERT INTO campaigns (id, status, brief, segment, fingerprint, sms_body, email_subject, email_body, approved_at)
		  VALUES ($1, 'approved', 'brief', '{}', 'fingerprint', 'Merhaba', 'Konu', 'Merhaba', now())`, []any{ApprovedCampaignID}},
		{`INSERT INTO deliveries (campaign_id, user_id, channel, recipient_address, subject, body)
		  SELECT $1, u.id, channel, CASE channel WHEN 'sms' THEN u.phone ELSE u.email END,
		         CASE channel WHEN 'email' THEN 'Konu' END, 'Merhaba'
		  FROM users u CROSS JOIN unnest($2::text[]) AS channel`, []any{ApprovedCampaignID, channels}},
	}
	for _, statement := range statements {
		if _, err := pool.Exec(t.Context(), statement.text, statement.arguments...); err != nil {
			t.Fatalf("insert deliveries: %v", err)
		}
	}
}
