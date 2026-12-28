package mockllm

// Texts that the marketer reads in place of an answer from the real LLM.
const (
	questionAudience      = "Kampanya kimlere gitsin? Şehir, sepete ekleme veya satın alma ile son kaç gün olduğunu yaz."
	questionPeriod        = "Bu davranış son kaç gün içinde olmalı?"
	questionPeriodTooLong = "Süre en fazla %d gün olabilir. Son kaç güne bakılsın?"
	questionBehavior      = "Verdiğin sürede kişiler ne yapmış olmalı: sepete eklemiş mi, satın almış mı, almamış mı?"
	questionUnknownCity   = "\"%s\" kayıtlı şehirler arasında yok. Hangi şehir olsun?"
	questionUnknownNumber = "\"%s\" sayısını koşula çeviremedim. Demo modu yalnızca süre ve indirim sayılarını anlar. Kitleyi şehir, sepet ve satın alma ile yazar mısın?"
	questionAlternatives  = "Farklı koşullar \"veya\" ile bağlanamaz, hepsi birlikte aranır. Kitle hangi koşula göre seçilsin?"
	questionNotUnderstood = "Demo modu harcama, alışveriş sayısı, kayıt tarihi ve sadakat koşullarını anlamıyor. Kitleyi şehir, sepet ve satın alma ile yazar mısın?"

	unsupportedGender = "Cinsiyete göre seçim"
	unsupportedAge    = "Yaşa göre seçim"

	nameAbandonedCart = "Sepet hatırlatması"
	nameCart          = "Sepete ekleyenler"
	nameNoCart        = "Sepeti boş olanlar"
	namePurchase      = "Alışveriş teşekkürü"
	nameNoPurchase    = "Geri kazanım"
	nameFirstPurchase = "İlk alışveriş"
	nameCity          = "Şehir duyurusu"
	nameEveryone      = "Genel duyuru"
)

// contentTexts are the sentences of one language. Every %s is the discount of the brief.
type contentTexts struct {
	percentFormat string
	cartReason    string
	generalReason string
	offer         string
	offerSubject  string
	cartSubject   string
	otherSubject  string
	// messageFormat is the same for both channels: greeting, message and goodbye.
	messageFormat string
}

var (
	turkishTexts = contentTexts{
		percentFormat: "%%%s",
		cartReason:    "Sepetindeki ürünler seni bekliyor.",
		generalReason: "Seni aramızda görmekten mutluyuz.",
		offer:         " %s indirim fırsatını kaçırma!",
		offerSubject:  "{{first_name}}, %s indirim seni bekliyor",
		cartSubject:   "{{first_name}}, sepetin seni bekliyor",
		otherSubject:  "{{first_name}}, sana bir mesajımız var",
		messageFormat: "Merhaba {{first_name}},\n\n%s\n\nGörüşmek üzere!",
	}
	englishTexts = contentTexts{
		percentFormat: "%s%%",
		cartReason:    "The items in your cart are waiting for you.",
		generalReason: "We are happy to have you with us.",
		offer:         " Do not miss your %s discount!",
		offerSubject:  "{{first_name}}, your %s discount is waiting",
		cartSubject:   "{{first_name}}, your cart is waiting",
		otherSubject:  "{{first_name}}, we have a message for you",
		messageFormat: "Hi {{first_name}},\n\n%s\n\nSee you soon!",
	}
)
