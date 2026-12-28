package mockllm

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/composer"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

var knownCities = []string{"Ankara", "Diyarbakır", "Eskişehir", "İstanbul", "İzmir"}

func proposeRule(t *testing.T, brief string) segment.Rule {
	t.Helper()
	answer, err := NewModel(0).ProposeSegment(t.Context(), composer.SegmentRequest{Brief: brief, Cities: knownCities})
	if err != nil {
		t.Fatalf("ProposeSegment: %v", err)
	}
	rule, err := segment.ParseRule(answer, knownCities)
	if err != nil {
		t.Fatalf("answer %s is invalid: %v", answer, err)
	}
	return rule
}

func TestProposeSegmentUnderstands(t *testing.T) {
	const abandonedCart = "Son 30 günde sepete ekledi, sonrasında satın almadı."
	testCases := []struct{ brief, expected string }{
		{"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.",
			"Şehir: İstanbul. " + abandonedCart},
		{"SON 30 GÜNDE SEPETİNE ÜRÜN EKLEYİP ALIŞVERİŞ YAPMAYAN DİYARBAKIR'DAKİ KULLANICILAR", "Şehir: Diyarbakır. " + abandonedCart},
		{"Remind users in Istanbul who added items to their cart in the last 30 days but did not buy. Offer 30% off.",
			"Şehir: İstanbul. " + abandonedCart},
		{"Son bir ayda sepetini terk eden müşterilere yaz", abandonedCart},
		{"Son 2 haftada sepete ürün ekleyip almayanlara", "Son 14 günde sepete ekledi, sonrasında satın almadı."},
		{"Son 30 günde sepete ekleyen ama 7 gündür alışveriş yapmayan", "Son 30 günde sepete ekledi. Son 7 günde satın almadı."},
		{"Ankara ve İzmir'de son 60 günde sipariş verenler", "Şehir: Ankara, İzmir. Son 60 günde satın aldı."},
		{"Ankara, İzmir hariç son 60 günde alışveriş yapmayanlar", "Şu şehirler hariç: Ankara, İzmir. Son 60 günde satın almadı."},
		{"Son 90 günde sepete ürün eklemeyen Eskişehirli müşteriler", "Şehir: Eskişehir. Son 90 günde sepete eklemedi."},
		{"Hiç satın almamış İzmir'deki kişiler", "Şehir: İzmir. En fazla 0 kez satın aldı."},
		{"İstanbul'daki tüm kullanıcılara duyur", "Şehir: İstanbul."},
		{"Users who do not live in Istanbul", "Şu şehirler hariç: İstanbul."},
		{"Customers who don't live in Istanbul or Ankara", "Şu şehirler hariç: Ankara, İstanbul."},
		{"Users outside of Istanbul", "Şu şehirler hariç: İstanbul."},
		{"Everyone except users in Istanbul", "Şu şehirler hariç: İstanbul."},
		{"İstanbul'da yaşayanlar hariç son 30 günde satın alanlar", "Şu şehirler hariç: İstanbul. Son 30 günde satın aldı."},
		{"İstanbul veya Ankara'daki müşterilere SMS veya email gönder", "Şehir: Ankara, İstanbul."},
		{"İstanbul'daki müşterilere 31 Aralık'a kadar 100 TL indirim kuponu, %20 ek indirim", "Şehir: İstanbul."},
		{"Black Friday'de İstanbul'daki kullanıcılara yaz", "Şehir: İstanbul."},
		{"Bütün müşterilere yeni yıl mesajı", "Bütün kullanıcılar."},
	}
	for _, testCase := range testCases {
		t.Run(testCase.brief, func(t *testing.T) {
			rule := proposeRule(t, testCase.brief)
			if rule.Describe() != testCase.expected || len(rule.UnsupportedRequests()) > 0 {
				t.Errorf("rule = %q, question %q, unsupported %q", rule.Describe(), rule.ClarificationQuestion(), rule.UnsupportedRequests())
			}
		})
	}
}

func unknownNumber(number string) string { return fmt.Sprintf(questionUnknownNumber, number) }

func unknownCity(city string) string { return fmt.Sprintf(questionUnknownCity, city) }

// A part that the mock ignores would silently widen the audience.
func TestProposeSegmentAsksInsteadOfGuessing(t *testing.T) {
	testCases := map[string]string{
		"Eski müşterilere yaz":                                     questionNotUnderstood,
		"İstanbul'da en az 500 TL harcayanlar":                     questionNotUnderstood,
		"İstanbul'daki, 3 kez alışveriş yapan kullanıcılar":        questionNotUnderstood,
		"Son 30 günde en az 3 sipariş verenler":                    unknownNumber("3"),
		"Son 30 günde 3 sipariş verenler":                          unknownNumber("3"),
		"Son 30 günde en az 500 TL'lik alışveriş yapanlar":         unknownNumber("500"),
		"Son 30 günde 1.000 TL üzeri sipariş verenler":             unknownNumber("1.000"),
		"Bought more than 2 items in the last 30 days":             unknownNumber("2"),
		"Son 30 günde birden fazla sipariş verenler":               questionNotUnderstood,
		"Son 30 günde en az üç kez alışveriş yapanlar":             questionNotUnderstood,
		"İstanbul veya son 30 günde satın alanlar":                 questionAlternatives,
		"Users in Istanbul or who bought in the last 30 days":      questionAlternatives,
		"Rize'de yaşayan, son 30 günde sepete ekleyenler":          unknownCity("Rize"),
		"RİZE'DE son 30 günde sepete ekleyenler":                   unknownCity("RİZE"),
		"Rize ve Ankara'daki kullanıcılar":                         unknownCity("Rize"),
		"Rize dışındaki kullanıcılar":                              unknownCity("Rize"),
		"Users in Paris who bought in the last 30 days":            unknownCity("Paris"),
		"Güzel bir kampanya hazırla":                               questionAudience,
		"Tüm kadın kullanıcılara":                                  questionAudience,
		"Sepetine ürün ekleyip almayan İstanbul'daki kullanıcılar": questionPeriod,
		"İstanbul'da uzun süredir alışveriş yapmayanlar":           questionPeriod,
		"Son 30 günde siteye giren İstanbul'daki kullanıcılar":     questionBehavior,
		"Son 2 yılda alışveriş yapmayanlar":                        "Süre en fazla 365 gün olabilir. Son kaç güne bakılsın?",
		"Son 99999999999999999999 günde alışveriş yapanlar":        "Süre en fazla 365 gün olabilir. Son kaç güne bakılsın?",
		"Son 30 günde sepete ekleyip almayan Paris'teki kişiler":   unknownCity("Paris"),
	}
	for brief, expectedQuestion := range testCases {
		t.Run(brief, func(t *testing.T) {
			rule := proposeRule(t, brief)
			if rule.ClarificationQuestion() != expectedQuestion {
				t.Errorf("rule = %q, question = %q", rule.Describe(), rule.ClarificationQuestion())
			}
		})
	}
}

func TestProposeSegmentReportsUnsupportedRequests(t *testing.T) {
	rule := proposeRule(t, "İstanbul'daki 25 yaş üstü kadın kullanıcılara")
	requests := rule.UnsupportedRequests()
	if rule.Describe() != "Şehir: İstanbul." || len(requests) != 2 || requests[0] != unsupportedGender || requests[1] != unsupportedAge {
		t.Errorf("rule = %q, unsupported = %q", rule.Describe(), requests)
	}
}

func TestProposeSegmentQuotesTheBrief(t *testing.T) {
	testCases := []struct {
		brief, expectedName string
		// expected has the phrases of every condition, then everyone, offer, tone and unsupported.
		expected []string
	}{
		{"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun.",
			nameAbandonedCart, []string{"İstanbul", "Son 30 günde sepetine ürün ekleyip", "alışveriş yapmayan", "%30 indirim", "Samimi ama kısa"}},
		{"Remind users in Istanbul who added items to their cart in the last 30 days but did not buy. Offer 30% off. Keep it friendly and short.",
			nameAbandonedCart, []string{"Istanbul", "added items to their cart", "last 30 days", "not buy", "30% off", "friendly and short"}},
		{"İstanbul dışındaki, son 3 ayda alışveriş yapmayan müşterilere 100 TL indirimi duyur",
			nameNoPurchase, []string{"İstanbul dışındaki", "son 3 ayda alışveriş yapmayan", "100 TL indirimi"}},
		{"Hiç satın almamış İzmir'deki kişiler", nameFirstPurchase, []string{"İzmir", "Hiç satın almamış"}},
		{"Son 60 günde sipariş verenler", namePurchase, []string{"Son 60 günde sipariş verenler"}},
		{"İstanbul'daki 25 yaş üstü kadın kullanıcılara", nameCity, []string{"İstanbul", "25 yaş üstü", "kadın"}},
		{"Bütün müşterilerimize kısa bir yeni yıl kutlaması gönder", nameEveryone, []string{"Bütün müşterilerimize", "kısa"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.brief, func(t *testing.T) {
			rule := proposeRule(t, testCase.brief)
			var phrases []string
			for _, condition := range rule.Conditions() {
				phrases = append(phrases, condition.Phrases...)
			}
			others := rule.Phrases()
			phrases = slices.Concat(phrases, others.Everyone, others.Offer, others.Tone, others.Unsupported)
			if !slices.Equal(phrases, testCase.expected) || rule.CampaignName() != testCase.expectedName {
				t.Errorf("name %q, phrases %q", rule.CampaignName(), phrases)
			}
			for _, phrase := range phrases {
				if !strings.Contains(testCase.brief, phrase) {
					t.Errorf("%q is not in the brief", phrase)
				}
			}
		})
	}
}
