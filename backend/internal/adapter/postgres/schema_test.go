package postgres

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/testdatabase"
)

const existingRows = `
INSERT INTO users (id, first_name, last_name, email, phone, city, registered_at)
VALUES (1, 'Ayşe', 'Test', 'ayse@example.com', '+905000000001', 'İstanbul', now());
INSERT INTO campaigns (id, brief, segment, fingerprint, sms_body, email_subject, email_body)
VALUES ('00000000-0000-0000-0000-000000000001', 'brief', '{}', 'hash', 'text', 'subject', 'text');
INSERT INTO deliveries (campaign_id, user_id, channel, recipient_address, body)
VALUES ('00000000-0000-0000-0000-000000000001', 1, 'sms', '+905000000001', 'text')`

// The campaign of existingRows is complete, so approving it is valid unless a test case removes something.
const approveCampaign = `UPDATE campaigns SET approved_at = now(), status = 'approved'`

func createMigratedPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool, err := pgxpool.New(t.Context(), testdatabase.Create(t))
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	t.Cleanup(pool.Close)
	if _, err := Migrate(t.Context(), pool); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	return pool
}

func TestSchemaRejectsInvalidRows(t *testing.T) {
	pool := createMigratedPool(t)
	if _, err := pool.Exec(t.Context(), existingRows); err != nil {
		t.Fatalf("insert existing rows: %v", err)
	}

	testCases := []struct {
		name               string
		statement          string
		expectedConstraint string
	}{
		{
			"second message to the same person",
			`INSERT INTO deliveries (campaign_id, user_id, channel, recipient_address, body)
			 VALUES ('00000000-0000-0000-0000-000000000001', 1, 'sms', '+905000000001', 'other text')`,
			"deliveries_one_message_per_person",
		},
		{"sending without a lease", `UPDATE deliveries SET status = 'sending'`, "deliveries_lease_only_while_sending"},
		{"approval without a segment", approveCampaign + `, segment = NULL`, "campaigns_approval_is_complete"},
		{"approval without an SMS text", approveCampaign + `, sms_body = NULL`, "campaigns_approved_content_is_complete"},
		{"approval with a blank email subject", approveCampaign + `, email_subject = ' '`, "campaigns_approved_content_is_complete"},
		{"approval without an email text", approveCampaign + `, email_body = NULL`, "campaigns_approved_content_is_complete"},
		{"cancelling a campaign without a schedule", `UPDATE campaigns SET approved_at = now(), status = 'cancelled'`, "campaigns_only_scheduled_is_cancelled"},
		{"campaign without a channel", `UPDATE campaigns SET channels = '{}'`, "campaigns_channels_check"},
		{"campaign with a blank name", `UPDATE campaigns SET name = ' '`, "campaigns_name_check"},
		{"unknown channel", `INSERT INTO channel_consents VALUES (1, 'fax', true)`, "channel_consents_channel_check"},
		{
			"purchase without an amount",
			`INSERT INTO user_events (user_id, event_type, occurred_at) VALUES (1, 'purchase', now())`,
			"user_events_only_purchase_has_amount",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := pool.Exec(t.Context(), testCase.statement)
			var databaseError *pgconn.PgError
			if !errors.As(err, &databaseError) || databaseError.ConstraintName != testCase.expectedConstraint {
				t.Fatalf("error = %v, want a violation of %s", err, testCase.expectedConstraint)
			}
		})
	}
}

func TestSchemaAcceptsApprovalWithoutTextForClosedChannel(t *testing.T) {
	pool := createMigratedPool(t)
	if _, err := pool.Exec(t.Context(), existingRows); err != nil {
		t.Fatalf("insert existing rows: %v", err)
	}
	statement := approveCampaign + `, channels = '{sms}', email_subject = NULL, email_body = NULL`
	if _, err := pool.Exec(t.Context(), statement); err != nil {
		t.Fatalf("approve an SMS campaign: %v", err)
	}
}
