package httpapi

// Texts that the marketer reads. They contain no internal details.
const (
	messageInternalError             = "Beklenmeyen bir hata oluştu. Tekrar dene."
	messageRequestInvalid            = "İstek geçersiz. Alanları kontrol et."
	messageNotFound                  = "Kampanya bulunamadı."
	messagePersonNotFound            = "Kişi bulunamadı."
	messageVersionConflict           = "Kampanya başka bir yerde değişti. Sayfayı yenile."
	messageCampaignNotEditable       = "Bu kampanya artık değiştirilemez."
	messageBriefInvalid              = "Brief boş olamaz ve en fazla 1.000 karakter olabilir."
	messageNameInvalid               = "Kampanya adı boş olamaz, tek satır ve en fazla 80 karakter olabilir."
	messageSegmentRequired           = "Önce hedef kitle oluşturulmalı."
	messageConditionChangeNotAllowed = "Yalnızca koşulun değeri değiştirilebilir veya koşul silinebilir. En az bir koşul kalmalı."
	messageConditionInvalid          = "Koşulun değeri geçersiz. Gün 1 ile 365 arasında, şehir listede olmalı; sayı negatif olamaz, aynı koşul iki kez bulunamaz."
	messageContentInvalid            = "Metinler boş olamaz. E-posta konusu tek satır, e-posta en fazla 5.000 karakter olabilir. Yalnızca {{first_name}}, {{last_name}} ve {{city}} değişkenleri kullanılabilir."
	messageChannelsInvalid           = "SMS ve e-posta kanallarından en az biri açık kalmalı."
	messageApprovalBlocked           = "Kampanya onaylanamıyor. Engelleri gider ve tekrar dene."
	messageLLMRefused                = "Bu brief işlenemedi. Metni değiştirip tekrar dene."
	messageLLMOutputInvalid          = "Yapay zekadan geçerli bir cevap alınamadı. Tekrar dene."
	messageLLMUnavailable            = "Yapay zekaya şu anda ulaşılamıyor. Biraz sonra tekrar dene."
)
