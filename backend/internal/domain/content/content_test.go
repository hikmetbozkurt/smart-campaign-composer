package content

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
)

var bothChannels = []delivery.Channel{delivery.ChannelSMS, delivery.ChannelEmail}

func newContent(t *testing.T, smsBody, emailSubject, emailBody string) Content {
	t.Helper()
	created, err := New(Texts{SMSBody: smsBody, EmailSubject: emailSubject, EmailBody: emailBody})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return created
}

func TestParseReadsValidContent(t *testing.T) {
	parsed, err := Parse([]byte(`{"smsBody": "Selam {{first_name}} {{last_name}}", "emailSubject": "{{city}}", "emailBody": "a\nb"}`))
	expected := Texts{SMSBody: "Selam {{first_name}} {{last_name}}", EmailSubject: "{{city}}", EmailBody: "a\nb"}
	if err != nil || parsed.Texts() != expected {
		t.Errorf("Parse = %+v, %v", parsed.Texts(), err)
	}
}

func TestParseRejects(t *testing.T) {
	testCases := map[string]string{
		"broken JSON":                `{"smsBody": "a"`,
		"text after the JSON":        `{"smsBody": "a", "emailSubject": "b", "emailBody": "c"} d`,
		"unknown field":              `{"smsBody": "a", "emailSubject": "b", "emailBody": "c", "link": "d"}`,
		"missing field":              `{"smsBody": "a", "emailSubject": "b"}`,
		"blank text":                 `{"smsBody": " ", "emailSubject": "b", "emailBody": "c"}`,
		"line break in SMS":          `{"smsBody": "a\nb", "emailSubject": "b", "emailBody": "c"}`,
		"line break in subject":      `{"smsBody": "a", "emailSubject": "b\r\nBcc: x", "emailBody": "c"}`,
		"unknown variable":           `{"smsBody": "{{phone}}", "emailSubject": "b", "emailBody": "c"}`,
		"variable with spaces":       `{"smsBody": "{{ first_name }}", "emailSubject": "b", "emailBody": "c"}`,
		"unclosed variable":          `{"smsBody": "a", "emailSubject": "{{first_name", "emailBody": "c"}`,
		"unopened variable":          `{"smsBody": "a", "emailSubject": "first_name}}", "emailBody": "c"}`,
		"nested variable":            `{"smsBody": "{{{{city}}}}", "emailSubject": "b", "emailBody": "c"}`,
		"text that cannot be stored": `{"smsBody": "a", "emailSubject": "b", "emailBody": "c\u0000"}`,
		"too long email":             `{"smsBody": "a", "emailSubject": "b", "emailBody": "` + strings.Repeat("ş", MaxEmailBodyCharacters+1) + `"}`,
	}
	for name, contentJSON := range testCases {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse([]byte(contentJSON)); !errors.Is(err, ErrInvalid) {
				t.Errorf("error = %v, want ErrInvalid", err)
			}
		})
	}
}

func TestNewReportsEveryProblem(t *testing.T) {
	_, err := New(Texts{SMSBody: "", EmailSubject: "{{x}}", EmailBody: "a"})
	if err == nil || !strings.Contains(err.Error(), "smsBody") || !strings.Contains(err.Error(), "emailSubject") {
		t.Errorf("error = %v, want one that names both texts", err)
	}
}

func TestPersonalizeReadsTheTextOnce(t *testing.T) {
	template := newContent(t, "{{first_name}} {{last_name}}", "{{city}}", "{{first_name}}, {{first_name}}")
	personalized := template.Personalize(Recipient{FirstName: "{{city}}", LastName: "Işık", City: "İzmir"})
	expected := Texts{SMSBody: "{{city}} Işık", EmailSubject: "İzmir", EmailBody: "{{city}}, {{city}}"}
	if personalized != expected {
		t.Errorf("Personalize = %+v, want %+v", personalized, expected)
	}
}

func TestCheckLimitsCountsEveryRecipient(t *testing.T) {
	// 158 and 78 characters without the name.
	template := newContent(t, strings.Repeat("ş", 158)+"{{first_name}}", strings.Repeat("İ", 78)+"{{first_name}}", "a")
	recipients := []Recipient{
		{FirstName: "Su", Channels: bothChannels},
		{FirstName: "Gül", Channels: bothChannels},
		{FirstName: "Çağrı", Channels: []delivery.Channel{delivery.ChannelSMS}},
	}
	report := template.CheckLimits(bothChannels, recipients)
	expectedSMS := LimitCheck{Limit: 160, Checked: 3, Exceeding: 2, Longest: 163, Excess: 3}
	expectedSubject := LimitCheck{Limit: 80, Checked: 2, Exceeding: 1, Longest: 81, Excess: 1}
	if *report.SMS != expectedSMS || *report.EmailSubject != expectedSubject || !report.IsExceeded() {
		t.Errorf("report = %+v, %+v", *report.SMS, *report.EmailSubject)
	}

	exactFit := template.CheckLimits(bothChannels, recipients[:1])
	if exactFit.IsExceeded() || exactFit.SMS.Longest != 160 || exactFit.SMS.Excess != 0 {
		t.Errorf("text of exactly 160 characters = %+v", *exactFit.SMS)
	}
	smsOnly := template.CheckLimits([]delivery.Channel{delivery.ChannelSMS}, recipients)
	if smsOnly.EmailSubject != nil || smsOnly.SMS == nil {
		t.Errorf("report of an SMS campaign = %+v", smsOnly)
	}
}

func TestFindWarnings(t *testing.T) {
	const brief = "1.000 TL üzeri, son 30 günde, %1,5 iade. https://www.Ornek.com/Yaz sayfasına bak."
	numbers := func(values ...string) []Warning {
		return []Warning{{WarningNumberNotInBrief, FieldSMSBody, values}}
	}
	links := func(values ...string) []Warning {
		return []Warning{{WarningLinkNotInBrief, FieldSMSBody, values}}
	}
	testCases := []struct {
		smsBody  string
		expected []Warning
	}{
		{"%30 indirim, 1000 TL, 1.5 puan", []Warning{}},
		{"{{first_name}}, %50 indirim! %50, 3 gün", numbers("50", "3")},
		{"10.00 TL", numbers("10.00")},
		{"Tıkla: ornek.com/Yaz.", []Warning{}},
		{"Tıkla: ornek.com/yaz", links("ornek.com/yaz")},
		{"http://kotu.net/99'a git, WWW.KOTU.COM (kotu.com.tr)", links("http://kotu.net/99", "WWW.KOTU.COM", "kotu.com.tr")},
		{"30.yıl bitti.Hemen gel... vb.", []Warning{}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.smsBody, func(t *testing.T) {
			warnings := newContent(t, testCase.smsBody, "a", "b").FindWarnings(brief, bothChannels)
			if !reflect.DeepEqual(warnings, testCase.expected) {
				t.Errorf("warnings = %+v, want %+v", warnings, testCase.expected)
			}
		})
	}
	emailOnly := newContent(t, "%50", "%60", "%70").FindWarnings(brief, []delivery.Channel{delivery.ChannelEmail})
	if len(emailOnly) != 2 || emailOnly[0].Field != FieldEmailSubject || emailOnly[1].Field != FieldEmailBody {
		t.Errorf("warnings of an email campaign = %+v", emailOnly)
	}
}
