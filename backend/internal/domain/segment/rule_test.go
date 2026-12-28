package segment

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

var knownCities = []string{"Ankara", "İstanbul"}

func segmentOf(conditions ...string) string {
	return `{"outcome": "segment", "conditions": [` + strings.Join(conditions, ",") + `], "unsupportedRequests": []}`
}

func TestDescribe(t *testing.T) {
	testCases := []struct {
		ruleJSON, expected string
	}{
		{
			segmentOf(
				`{"field": "city", "operator": "in", "values": ["İstanbul"]}`,
				`{"event": "cartAdded", "operator": "latestWithoutSubsequentEvent", "subsequentEvent": "purchase", "days": 30}`),
			"Şehir: İstanbul. Son 30 günde sepete ekledi, sonrasında satın almadı.",
		},
		{segmentOf(`{"field": "city", "operator": "notIn", "values": ["İstanbul", "Ankara"]}`), "Şu şehirler hariç: İstanbul, Ankara."},
		{segmentOf(`{"field": "purchaseCount", "operator": "atLeast", "value": 1000000}`), "En az 1000000 kez satın aldı."},
		{segmentOf(`{"field": "totalSpent", "operator": "atMost", "value": 1500.5}`), "Toplam harcaması en fazla 1500,5 TL."},
		{`{"outcome": "allUsers", "conditions": [], "unsupportedRequests": []}`, "Bütün kullanıcılar."},
	}
	for _, testCase := range testCases {
		t.Run(testCase.expected, func(t *testing.T) {
			rule, err := ParseRule([]byte(testCase.ruleJSON), knownCities)
			if err != nil {
				t.Fatalf("ParseRule: %v", err)
			}
			if rule.Describe() != testCase.expected {
				t.Errorf("Describe = %q", rule.Describe())
			}
		})
	}
}

func TestStoredRuleIsReadBackUnchanged(t *testing.T) {
	rule, err := ParseRule([]byte(segmentOf(
		`{"field": "city", "operator": "in", "values": ["Ankara"]}`,
		`{"field": "totalSpent", "operator": "atMost", "value": 0}`)), knownCities)
	if err != nil {
		t.Fatalf("ParseRule: %v", err)
	}
	stored, err := json.Marshal(rule)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if restored, err := RestoreRule(stored); err != nil || !reflect.DeepEqual(restored, rule) {
		t.Errorf("restored %s as %+v, %v", stored, restored, err)
	}
}

func TestConditionsCannotChangeTheRule(t *testing.T) {
	rule, err := ParseRule([]byte(segmentOf(
		`{"field": "city", "operator": "in", "values": ["Ankara"]}`,
		`{"event": "purchase", "operator": "withinDays", "days": 30}`,
		`{"field": "purchaseCount", "operator": "atLeast", "value": 1}`)), knownCities)
	if err != nil {
		t.Fatalf("ParseRule: %v", err)
	}
	original := rule.Describe()
	conditions := rule.Conditions()
	conditions[0].Values[0] = "Paris"
	*conditions[1].Days = -1
	*conditions[2].Value = -1
	if rule.Describe() != original {
		t.Errorf("rule changed from %q to %q", original, rule.Describe())
	}
}

func TestParseRuleRejects(t *testing.T) {
	const validCondition = `{"field": "city", "operator": "in", "values": ["Ankara"]}`
	testCases := map[string]string{
		"broken JSON":                      `{"outcome": "segment"`,
		"text after the JSON":              segmentOf(validCondition) + ` DROP TABLE users`,
		"unknown JSON field":               `{"outcome": "allUsers", "conditions": [], "unsupportedRequests": [], "sql": "SELECT 1"}`,
		"unknown JSON field in condition":  segmentOf(`{"field": "city", "operator": "in", "values": ["Ankara"], "sql": "TRUE"}`),
		"unknown outcome":                  `{"outcome": "everyone", "conditions": [], "unsupportedRequests": []}`,
		"empty segment":                    segmentOf(),
		"all users with a condition":       `{"outcome": "allUsers", "conditions": [` + validCondition + `], "unsupportedRequests": []}`,
		"repeated condition":               segmentOf(validCondition, validCondition),
		"unknown field":                    segmentOf(`{"field": "email", "operator": "in", "values": ["Ankara"]}`),
		"consent as a field":               segmentOf(`{"field": "smsConsent", "operator": "in", "values": ["Ankara"]}`),
		"unknown operator":                 segmentOf(`{"field": "city", "operator": "like", "values": ["Ankara"]}`),
		"operator of another field":        segmentOf(`{"field": "city", "operator": "atLeast", "value": 1}`),
		"unknown event":                    segmentOf(`{"event": "login", "operator": "withinDays", "days": 30}`),
		"field and event together":         segmentOf(`{"field": "city", "event": "purchase", "operator": "withinDays", "days": 30}`),
		"abandoned cart without purchase":  segmentOf(`{"event": "cartAdded", "operator": "latestWithoutSubsequentEvent", "days": 30}`),
		"unknown city":                     segmentOf(`{"field": "city", "operator": "in", "values": ["Ankara", "Paris"]}`),
		"SQL as a city":                    segmentOf(`{"field": "city", "operator": "in", "values": ["Ankara'); DROP TABLE users; --"]}`),
		"repeated city":                    segmentOf(`{"field": "city", "operator": "in", "values": ["Ankara", "Ankara"]}`),
		"no city":                          segmentOf(`{"field": "city", "operator": "in", "values": []}`),
		"missing value":                    segmentOf(`{"field": "purchaseCount", "operator": "atLeast"}`),
		"value of another condition":       segmentOf(`{"field": "city", "operator": "in", "values": ["Ankara"], "days": 30}`),
		"zero days":                        segmentOf(`{"event": "purchase", "operator": "withinDays", "days": 0}`),
		"more than a year":                 segmentOf(`{"event": "purchase", "operator": "withinDays", "days": 366}`),
		"negative amount":                  segmentOf(`{"field": "totalSpent", "operator": "atLeast", "value": -1}`),
		"part of a purchase":               segmentOf(`{"field": "purchaseCount", "operator": "atLeast", "value": 1.5}`),
		"text where a number is expected":  segmentOf(`{"field": "purchaseCount", "operator": "atLeast", "value": "1"}`),
		"id chosen by the LLM":             segmentOf(`{"id": "c1", "field": "city", "operator": "in", "values": ["Ankara"]}`),
		"clarification without a question": `{"outcome": "needsClarification", "conditions": [], "unsupportedRequests": [], "clarificationQuestion": null}`,
		"clarification with a condition":   `{"outcome": "needsClarification", "conditions": [` + validCondition + `], "unsupportedRequests": [], "clarificationQuestion": "Hangi şehir?"}`,
		"blank question":                   `{"outcome": "needsClarification", "conditions": [], "unsupportedRequests": [], "clarificationQuestion": " "}`,
		"question for a clear brief":       `{"outcome": "allUsers", "conditions": [], "unsupportedRequests": [], "clarificationQuestion": "Hangi şehir?"}`,
		"all users with a part left out":   `{"outcome": "allUsers", "conditions": [], "unsupportedRequests": ["kahve sevenler"]}`,
		"blank unsupported request":        `{"outcome": "segment", "conditions": [` + validCondition + `], "unsupportedRequests": [""]}`,
		"text that cannot be stored":       `{"outcome": "segment", "conditions": [` + validCondition + `], "unsupportedRequests": ["a\u0000"]}`,
		"missing conditions":               `{"outcome": "allUsers", "unsupportedRequests": []}`,
		"missing unsupported requests":     `{"outcome": "allUsers", "conditions": []}`,
		"null unsupported requests":        `{"outcome": "allUsers", "conditions": [], "unsupportedRequests": null}`,
		"more conditions than the maximum": segmentOf(strings.Split(strings.Repeat(validCondition+"|", maxConditions)+validCondition, "|")...),
	}
	for name, ruleJSON := range testCases {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseRule([]byte(ruleJSON), knownCities); !errors.Is(err, ErrInvalidRule) {
				t.Errorf("error = %v, want ErrInvalidRule", err)
			}
		})
	}
}

func TestParseRuleReportsEveryInvalidCondition(t *testing.T) {
	_, err := ParseRule([]byte(segmentOf(
		`{"field": "city", "operator": "in", "values": ["Paris"]}`,
		`{"event": "purchase", "operator": "withinDays", "days": 0}`)), knownCities)
	if err == nil || !strings.Contains(err.Error(), "condition 1") || !strings.Contains(err.Error(), "condition 2") {
		t.Errorf("error = %v, want one that names both conditions", err)
	}
}

func TestChangeConditions(t *testing.T) {
	rule, err := ParseRule([]byte(`{"outcome": "segment", "conditions": [
		{"field": "city", "operator": "in", "values": ["Ankara"]},
		{"event": "purchase", "operator": "withinDays", "days": 30},
		{"event": "purchase", "operator": "withinDays", "days": 60}], "unsupportedRequests": ["Yaş"]}`), knownCities)
	if err != nil {
		t.Fatalf("ParseRule: %v", err)
	}
	original := rule.Describe()

	const (
		city     = `{"id": "c1", "field": "city", "operator": "in", "values": ["İstanbul"]}`
		purchase = `{"id": "c2", "event": "purchase", "operator": "withinDays", "days": 7}`
	)
	testCases := map[string]struct {
		conditions          string
		expectedDescription string
		expectedError       error
	}{
		"new values, one condition removed": {`[` + city + `,` + purchase + `]`, "Şehir: İstanbul. Son 7 günde satın aldı.", nil},
		"every condition removed":           {`[]`, "", ErrChangeNotAllowed},
		"new condition":                     {`[` + city + `, {"id": "c9", "event": "cartAdded", "operator": "withinDays", "days": 7}]`, "", ErrChangeNotAllowed},
		"condition without an id":           {`[{"field": "city", "operator": "in", "values": ["İstanbul"]}]`, "", ErrChangeNotAllowed},
		"condition given twice":             {`[` + city + `,` + city + `]`, "", ErrChangeNotAllowed},
		"other operator":                    {`[{"id": "c1", "field": "city", "operator": "notIn", "values": ["Ankara"]}]`, "", ErrChangeNotAllowed},
		"unknown city":                      {`[{"id": "c1", "field": "city", "operator": "in", "values": ["Paris"]}]`, "", ErrInvalidRule},
		"days out of range":                 {`[{"id": "c2", "event": "purchase", "operator": "withinDays", "days": 366}]`, "", ErrInvalidRule},
		"missing value":                     {`[{"id": "c2", "event": "purchase", "operator": "withinDays"}]`, "", ErrInvalidRule},
		"two conditions become equal":       {`[` + purchase + `, {"id": "c3", "event": "purchase", "operator": "withinDays", "days": 7}]`, "", ErrInvalidRule},
	}
	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			var conditions []Condition
			if err := json.Unmarshal([]byte(testCase.conditions), &conditions); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}
			changed, err := rule.ChangeConditions(conditions, knownCities)
			if !errors.Is(err, testCase.expectedError) || changed.Describe() != testCase.expectedDescription {
				t.Errorf("changed = %q, %v", changed.Describe(), err)
			}
			if err == nil && len(changed.UnsupportedRequests()) != 1 {
				t.Errorf("unsupported requests = %q, want them unchanged", changed.UnsupportedRequests())
			}
			if rule.Describe() != original {
				t.Errorf("the original rule changed to %q", rule.Describe())
			}
		})
	}
}

const phrasesRule = `{"outcome": "segment", "conditions": [
	{"field": "city", "operator": "in", "values": ["Ankara"], "phrases": ["Ankara", "ankaralı", " "]}],
	"unsupportedRequests": [], "clarificationQuestion": null, "campaignName": " Bahar indirimi ",
	"phrases": {"everyone": [], "offer": ["%30 indirim"], "tone": ["samimi", "Kısa"], "unsupported": []}}`

func TestKeepPhrasesOfDropsWhatIsNotInTheBrief(t *testing.T) {
	parsed, err := ParseRule([]byte(phrasesRule), knownCities)
	if err != nil {
		t.Fatalf("ParseRule: %v", err)
	}
	rule := parsed.KeepPhrasesOf("Ankara'ya %30 indirim duyur. Kısa olsun.")
	if phrases := rule.Conditions()[0].Phrases; !slices.Equal(phrases, []string{"Ankara"}) {
		t.Errorf("phrases of the condition = %q", phrases)
	}
	if phrases := rule.Phrases(); !slices.Equal(phrases.Offer, []string{"%30 indirim"}) || !slices.Equal(phrases.Tone, []string{"Kısa"}) {
		t.Errorf("phrases = %+v", phrases)
	}
	if len(parsed.Conditions()[0].Phrases) != 3 {
		t.Error("the original rule has changed")
	}
}

func TestPhrasesDoNotChangeTheCondition(t *testing.T) {
	const sameCondition = `{"id": "c1", "field": "city", "operator": "in", "values": ["Ankara"], "phrases": ["other words"]}`
	rule, err := ParseRule([]byte(phrasesRule), knownCities)
	if err != nil {
		t.Fatalf("ParseRule: %v", err)
	}
	var conditions []Condition
	if err := json.Unmarshal([]byte("["+sameCondition+"]"), &conditions); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	changed, err := rule.ChangeConditions(conditions, knownCities)
	if err != nil || !slices.Equal(changed.Conditions()[0].Phrases, rule.Conditions()[0].Phrases) || changed.CampaignName() != "Bahar indirimi" {
		t.Errorf("changed rule = %+v, %v", changed, err)
	}
	withoutPhrases, err := ParseRule([]byte(segmentOf(`{"field": "city", "operator": "in", "values": ["Ankara"]}`)), knownCities)
	if err != nil {
		t.Fatalf("ParseRule: %v", err)
	}
	key, _ := rule.BuildComparisonKey()
	if otherKey, _ := withoutPhrases.BuildComparisonKey(); key != otherKey {
		t.Errorf("keys differ: %s and %s", key, otherKey)
	}
	_, err = ParseRule([]byte(segmentOf(
		`{"field": "city", "operator": "in", "values": ["Ankara"], "phrases": ["a"]}`,
		`{"field": "city", "operator": "in", "values": ["Ankara"], "phrases": ["b"]}`)), knownCities)
	if !errors.Is(err, ErrInvalidRule) {
		t.Errorf("repeated condition with other phrases: error = %v", err)
	}
}

func TestParseName(t *testing.T) {
	longest := strings.Repeat("ş", maxNameCharacters)
	for text, expected := range map[string]string{
		"  Sepet hatırlatması ": "Sepet hatırlatması", longest: longest, longest + "a": "", " ": "", "two\nlines": "", "a\x00": "",
	} {
		if name, isValid := ParseName(text); name != expected || isValid != (expected != "") {
			t.Errorf("ParseName(%q) = %q, %t", text, name, isValid)
		}
	}
}
