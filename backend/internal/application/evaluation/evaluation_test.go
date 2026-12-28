package evaluation

import (
	"strings"
	"testing"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/campaign"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
)

func TestParseCasesRefusesMistakes(t *testing.T) {
	const valid = `{"name": "a", "group": "basic", "brief": "b", "outcome": "needsClarification"}`
	if cases, err := ParseCases([]byte("[" + valid + "]")); err != nil || len(cases) != 1 {
		t.Fatalf("ParseCases of a valid set = %v, %v", cases, err)
	}
	for name, casesJSON := range map[string]string{
		"empty list":               `[]`,
		"no name":                  `[{"group": "basic"}]`,
		"repeated name":            `[` + valid + `,` + valid + `]`,
		"unknown group":            `[{"name": "a", "group": "other"}]`,
		"misspelled field":         `[{"name": "a", "group": "basic", "outcom": "segment"}]`,
		"content without audience": `[` + strings.Replace(valid, `}`, `, "content": {}}`, 1) + `]`,
		"unknown discount unit":    `[{"name": "a", "group": "content", "outcome": "allUsers", "content": {"language": "tr", "discount": {"amount": "30", "unit": "euro"}}}]`,
		"discount without amount":  `[{"name": "a", "group": "content", "outcome": "allUsers", "content": {"language": "tr", "discount": {"unit": "percent"}}}]`,
		"content without language": `[{"name": "a", "group": "content", "outcome": "allUsers", "content": {}}]`,
	} {
		if _, err := ParseCases([]byte(casesJSON)); err == nil {
			t.Errorf("%s: ParseCases accepted %s", name, casesJSON)
		}
	}
}

func TestCompareAudiences(t *testing.T) {
	createDraft := func(matched int, userIDs ...int64) campaign.Campaign {
		draft := campaign.Campaign{Audience: &campaign.Audience{Matched: matched}}
		for _, userID := range userIDs {
			draft.Recipients = append(draft.Recipients, content.Recipient{UserID: userID})
		}
		return draft
	}
	nobody := campaign.Campaign{}
	testCases := []struct {
		name                      string
		expected, selected        campaign.Campaign
		isExact, isWidened        bool
		precisionText, recallText string
	}{
		{"same people", createDraft(3, 1, 2), createDraft(3, 2, 1), true, false, "%100", "%100"},
		{"one missing", createDraft(4, 1, 2, 3, 4), createDraft(3, 1, 2, 3), false, false, "%100", "%75"},
		{"one more", createDraft(2, 1, 2), createDraft(3, 1, 2, 3), false, true, "%66", "%100"},
		{"one more without consent", createDraft(2, 1, 2), createDraft(3, 1, 2), false, true, "%100", "%100"},
		{"same number, other people", createDraft(1, 1), createDraft(1, 2), false, true, "%0", "%0"},
		{"nobody as expected", nobody, nobody, true, false, "-", "-"},
		{"someone instead of nobody", nobody, createDraft(1, 1), false, true, "%0", "-"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			comparison := compareAudiences(testCase.expected, testCase.selected)
			precisionText, recallText := formatPercent(comparison.Precision()), formatPercent(comparison.Recall())
			if comparison.IsExact() != testCase.isExact || comparison.IsWidened() != testCase.isWidened ||
				precisionText != testCase.precisionText || recallText != testCase.recallText {
				t.Errorf("comparison = %+v, exact %t, widened %t, precision %s, recall %s",
					comparison, comparison.IsExact(), comparison.IsWidened(), precisionText, recallText)
			}
		})
	}
}

func TestDiscountNeedsItsUnit(t *testing.T) {
	percent, lira := Discount{"30", UnitPercent}, Discount{"100", UnitLira}
	testCases := []struct {
		discount Discount
		text     string
		isFound  bool
	}{
		{percent, "Sepetine %30 indirim!", true},
		{percent, "Fırsat: % 30.", true},
		{percent, "%30'a varan", true},
		{percent, "Yüzde 30 indirim", true},
		{percent, "Get 30% off", true},
		{percent, "Get 30 percent off", true},
		{percent, "30 TL indirim", false},
		{percent, "30 gün içinde indirim", false},
		{percent, "%300 indirim", false},
		{percent, "%30,5 indirim", false},
		{percent, "130% off", false},
		{lira, "100 TL indirim", true},
		{lira, "100TL'lik kupon", true},
		{lira, "100 liralık kupon", true},
		{lira, "100 Türk lirası", true},
		{lira, "₺100 indirim", true},
		{lira, "100₺ indirim", true},
		{lira, "%100 indirim", false},
		{lira, "1.100 TL indirim", false},
		{lira, "100 tlf", false},
	}
	for _, testCase := range testCases {
		if isFound := testCase.discount.isIn(testCase.text); isFound != testCase.isFound {
			t.Errorf("%s in %q = %t, want %t", testCase.discount, testCase.text, isFound, testCase.isFound)
		}
	}
}

// The first two pairs are answers of Claude to the same English brief (evals/results, 2026-12-28).
func TestLanguageOfTheTexts(t *testing.T) {
	english := content.Texts{
		SMSBody:      "Hi {{first_name}},\n\nThe items in your cart are waiting for you. Get 30% off them now!\n\nSee you soon",
		EmailSubject: "Your cart is waiting: 30% off inside",
		EmailBody:    "Hi {{first_name}},\n\nYou added items to your cart recently but haven't checked out yet.\n\nSee you soon!",
	}
	turkish := content.Texts{
		SMSBody:      "Merhaba {{first_name}}, sepetinizde ürünler sizi bekliyor. Şimdi %30 indirimle alışverişi tamamlayın!",
		EmailSubject: "Sepetinizdeki ürünler sizi bekliyor: %30 indirim",
		EmailBody:    "Merhaba {{first_name}},\n\nOnları sizin için ayırdık ve şimdi %30 indirim sizi bekliyor.",
	}
	withSubject := func(texts content.Texts, subject string) content.Texts {
		texts.EmailSubject = subject
		return texts
	}
	withEmailBody := func(texts content.Texts, body string) content.Texts {
		texts.EmailBody = body
		return texts
	}
	testCases := []struct {
		name                 string
		texts                content.Texts
		isEnglish, isTurkish bool
	}{
		{"English", english, true, false},
		{"Turkish", turkish, false, true},
		{"English with a Turkish city", withSubject(english, "İstanbul, %40"), true, false},
		{"Turkish subject", withSubject(english, turkish.EmailSubject), false, false},
		{"Turkish email", withEmailBody(english, turkish.EmailBody), false, false},
		{"neither", withEmailBody(english, "Bonjour"), false, false},
	}
	for _, testCase := range testCases {
		isEnglish, isTurkish := LanguageEnglish.isUsedIn(testCase.texts), LanguageTurkish.isUsedIn(testCase.texts)
		if isEnglish != testCase.isEnglish || isTurkish != testCase.isTurkish {
			t.Errorf("%s: English %t, Turkish %t", testCase.name, isEnglish, isTurkish)
		}
	}
}
