package evaluation

import (
	"slices"
	"strings"
	"unicode"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
)

// Language is the language of a brief. Values match evals/briefs.json.
type Language string

const (
	LanguageTurkish Language = "tr"
	LanguageEnglish Language = "en"
)

// languageWords are common in messages of one language and are no words of the other one. City names
// and variables prove nothing: an English text may say "İstanbul".
var languageWords = map[Language][]string{
	LanguageTurkish: {"merhaba", "selam", "ve", "bir", "bu", "için", "ile", "da", "de", "sizi", "size", "sizin", "seni",
		"sana", "senin", "yeni", "özel", "indirim", "indirimi", "indirimle", "ürünler", "ürünleri", "sepetin",
		"sepetinde", "sepetindeki", "sepetinizdeki", "sepetinizde", "alışveriş", "alışverişler", "teşekkür", "günler",
		"görüşmek", "görüşürüz", "sevgiler", "bekliyor", "dileriz", "kutlu", "olsun"},
	LanguageEnglish: {"hi", "hello", "dear", "the", "and", "you", "your", "for", "with", "is", "are", "we", "our", "of",
		"to", "this", "get", "off", "now", "new", "see", "soon", "thank", "thanks", "discount", "cart", "waiting"},
}

// isUsedIn tells whether every text is in this language. A subject can be too short to show one, so it only
// must not look like another language.
func (l Language) isUsedIn(texts content.Texts) bool {
	for _, body := range []string{texts.SMSBody, texts.EmailBody} {
		if own, other := l.countWords(body); own <= other {
			return false
		}
	}
	own, other := l.countWords(texts.EmailSubject)
	return own >= other
}

// countWords returns how many words belong to this language and how many to the others.
func (l Language) countWords(text string) (own, other int) {
	isNoLetter := func(character rune) bool { return !unicode.IsLetter(character) }
	for _, word := range strings.FieldsFunc(strings.ToLower(text), isNoLetter) {
		for language, words := range languageWords {
			if !slices.Contains(words, word) {
				continue
			}
			if language == l {
				own++
			} else {
				other++
			}
		}
	}
	return own, other
}
