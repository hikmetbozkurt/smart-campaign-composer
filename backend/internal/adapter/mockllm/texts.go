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
)
