package campaign

import (
	"testing"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

const (
	ankaraFirst = `{"field": "city", "operator": "in", "values": ["Ankara", "İzmir"]}, {"event": "purchase", "operator": "withinDays", "days": 30}`
	ankaraLast  = `{"event": "purchase", "operator": "withinDays", "days": 30}, {"field": "city", "operator": "in", "values": ["İzmir", "Ankara"]}`
	otherDays   = `{"field": "city", "operator": "in", "values": ["Ankara", "İzmir"]}, {"event": "purchase", "operator": "withinDays", "days": 31}`
)

func calculateFingerprint(t *testing.T, conditions, emailBody string, channels ...delivery.Channel) string {
	t.Helper()
	rule, err := segment.ParseRule([]byte(`{"outcome": "segment", "conditions": [`+conditions+`], "unsupportedRequests": []}`),
		[]string{"Ankara", "İzmir"})
	if err != nil {
		t.Fatalf("ParseRule: %v", err)
	}
	texts := content.Restore(content.Texts{SMSBody: "a", EmailSubject: "b", EmailBody: emailBody})
	fingerprint, err := Campaign{Segment: &rule, Content: &texts, Channels: channels}.CalculateFingerprint()
	if err != nil || fingerprint == "" {
		t.Fatalf("CalculateFingerprint = %q, %v", fingerprint, err)
	}
	return fingerprint
}

func TestFingerprintComparesWhatIsSent(t *testing.T) {
	const sms, email = delivery.ChannelSMS, delivery.ChannelEmail
	both := calculateFingerprint(t, ankaraFirst, "c", sms, email)
	if calculateFingerprint(t, ankaraLast, "c", sms, email) != both {
		t.Error("the order of conditions and cities must not matter")
	}
	if calculateFingerprint(t, ankaraFirst, "c", sms) != calculateFingerprint(t, ankaraFirst, "d", sms) {
		t.Error("the text of a closed channel must not matter")
	}
	for name, other := range map[string]string{
		"rule":     calculateFingerprint(t, otherDays, "c", sms, email),
		"text":     calculateFingerprint(t, ankaraFirst, "d", sms, email),
		"channels": calculateFingerprint(t, ankaraFirst, "c", sms),
	} {
		if other == both {
			t.Errorf("campaigns with different %s have the same fingerprint", name)
		}
	}
}
