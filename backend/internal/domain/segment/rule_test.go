package segment

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

var knownCities = []string{"Ankara", "İstanbul"}

func segmentOf(conditions ...string) string {
	return `{"outcome": "segment", "conditions": [` + strings.Join(conditions, ",") + `]}`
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
		{`{"outcome": "allUsers", "conditions": []}`, "Bütün kullanıcılar."},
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
	if restored, err := ParseRule(stored, knownCities); err != nil || !reflect.DeepEqual(restored, rule) {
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
		"unknown JSON field":               `{"outcome": "allUsers", "conditions": [], "sql": "SELECT 1"}`,
		"unknown JSON field in condition":  segmentOf(`{"field": "city", "operator": "in", "values": ["Ankara"], "sql": "TRUE"}`),
		"unknown outcome":                  `{"outcome": "everyone", "conditions": []}`,
		"empty segment":                    segmentOf(),
		"all users with a condition":       `{"outcome": "allUsers", "conditions": [` + validCondition + `]}`,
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
