package mockllm

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/composer"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
)

func TestStreamContentWritesValidTexts(t *testing.T) {
	testCases := []struct{ brief, expectedSMS, expectedSubject string }{
		{"Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder.",
			"Merhaba {{first_name}},\n\nSepetindeki ürünler seni bekliyor. %30 indirim fırsatını kaçırma!\n\nGörüşmek üzere!", "{{first_name}}, %30 indirim seni bekliyor"},
		{"Remind users in Istanbul who left items in their cart in the last 7 days but did not buy. Offer 20% off.",
			"Hi {{first_name}},\n\nThe items in your cart are waiting for you. Do not miss your 20% discount!\n\nSee you soon!", "{{first_name}}, your 20% discount is waiting"},
		{"Ankara'daki müşterilere 1.000 TL indirim kuponu",
			"Merhaba {{first_name}},\n\nSeni aramızda görmekten mutluyuz. 1.000 TL indirim fırsatını kaçırma!\n\nGörüşmek üzere!", "{{first_name}}, 1.000 TL indirim seni bekliyor"},
		{"İzmir'deki müşterilere yüzde 15 indirim",
			"Merhaba {{first_name}},\n\nSeni aramızda görmekten mutluyuz. %15 indirim fırsatını kaçırma!\n\nGörüşmek üzere!", "{{first_name}}, %15 indirim seni bekliyor"},
		{"Son 30 günde sepete ürün eklemeyen müşterilere %10 indirim",
			"Merhaba {{first_name}},\n\nSeni aramızda görmekten mutluyuz. %10 indirim fırsatını kaçırma!\n\nGörüşmek üzere!", "{{first_name}}, %10 indirim seni bekliyor"},
		{"Customers who never added items to their cart in the last 30 days", "Hi {{first_name}},\n\nWe are happy to have you with us.\n\nSee you soon!",
			"{{first_name}}, we have a message for you"},
		{"Son 30 günde sepete ürün ekleyenlere teşekkür et", "Merhaba {{first_name}},\n\nSeni aramızda görmekten mutluyuz.\n\nGörüşmek üzere!",
			"{{first_name}}, sana bir mesajımız var"},
		{"Bütün müşterilere yeni yıl mesajı", "Merhaba {{first_name}},\n\nSeni aramızda görmekten mutluyuz.\n\nGörüşmek üzere!", "{{first_name}}, sana bir mesajımız var"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.brief, func(t *testing.T) {
			var answer strings.Builder
			fragmentCount := 0
			err := NewModel(0).StreamContent(t.Context(), composer.ContentRequest{Brief: testCase.brief, Segment: proposeRule(t, testCase.brief)}, func(fragment string) {
				fragmentCount++
				answer.WriteString(fragment)
			})
			if err != nil || fragmentCount < 2 {
				t.Fatalf("StreamContent: %d fragments, %v", fragmentCount, err)
			}
			written, err := content.Parse([]byte(answer.String()))
			if err != nil {
				t.Fatalf("answer %s is invalid: %v", &answer, err)
			}
			if texts := written.Texts(); texts.SMSBody != testCase.expectedSMS || texts.EmailSubject != testCase.expectedSubject {
				t.Errorf("texts = %+v", texts)
			}
			channels := []delivery.Channel{delivery.ChannelSMS, delivery.ChannelEmail}
			if warnings := written.FindWarnings(testCase.brief, channels); len(warnings) > 0 {
				t.Errorf("the mock invented something: %+v", warnings)
			}
		})
	}
}

func TestStreamContentStopsWhenItIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err := NewModel(time.Hour).StreamContent(ctx, composer.ContentRequest{Brief: "brief"}, func(string) {
		t.Error("a cancelled request got text")
	})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}
