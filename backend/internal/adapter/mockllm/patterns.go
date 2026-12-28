package mockllm

import (
	"regexp"
	"strings"
	"unicode"
)

// The patterns read text from foldText: lower case, without Turkish letters.
var (
	periodPattern = regexp.MustCompile(
		`\b(?:son|last|past)\s+(?:(\d+|bir|one)\s*)?(gun|hafta|ay|yil|day|week|month|year)` + unitEnding +
			`|\b(\d+|bir)\s*(gun|hafta|ay|yil)d[iu]r\b`)

	cartPattern = regexp.MustCompile(
		`\bsepet\w*\s+(?:\w+\s+){0,3}?(?:ekle(?:yen|yip|mis|di)|birak(?:an|ip|mis|ti)|at(?:an|ip|mis|ti))\w*` +
			`|\b(?:add|added|adding|put|left)\s+(?:\w+\s+){0,4}?(?:cart|basket)\b`)
	noCartPattern = regexp.MustCompile(
		`\bsepet\w*\s+(?:\w+\s+){0,3}?ekleme(?:yen|mis|di)\w*` +
			`|` + englishNegation + `(?:add|added)\s+(?:\w+\s+){0,4}?(?:cart|basket)\b`)
	abandonedCartPattern = regexp.MustCompile(
		`\bsepet\w*\s+(?:\w+\s+){0,2}?terk\s+e[dt]\w*|\bterk\s+edil\w+\s+sepet` +
			`|\babandon\w*\s+(?:\w+\s+){0,2}?(?:cart|basket)|\b(?:cart|basket)\s+abandon`)

	purchasePattern = regexp.MustCompile(
		purchaseNoun + `(?:(?:al|yap|ver)(?:an|en|mis|di|ti|ip)|tamamla(?:yan|yip|mis|di))\w*` +
			`|\b(?:bought|purchased|ordered)\b`)
	noPurchasePattern = regexp.MustCompile(
		purchaseNoun + `(?:alma|yapma|verme|tamamlama)(?:yan|yen|yip|mis|di|dan|den)\w*` +
			`|` + englishNegation + `(?:buy|bought|buying|purchas\w*|order\w*)\b`)
	// Without a noun, "almayan" means a purchase only next to a cart.
	bareNoPurchasePattern = regexp.MustCompile(`\balma(?:yan|mis|di|dan)\w*`)
	neverPattern          = regexp.MustCompile(`\bhic\b|\bnever\b`)

	everyonePattern = regexp.MustCompile(
		`\bherkes\w*|\b(?:tum|butun)\s+(?:kullanici|musteri)\w*|\beveryone\b|\ball\s+(?:our\s+)?(?:users|customers)\b`)
	genderPattern = regexp.MustCompile(`\b(?:kadin|erkek)|\b(?:women|men|female|male)\b`)
	agePattern    = regexp.MustCompile(`\d+\s*yas|\byears?\s+old\b`)
	// Audience requests that the mock cannot turn into a condition. Ignoring them would widen the audience.
	notUnderstoodPattern = regexp.MustCompile(
		`\bharca(?:yan|mis|di|ma)|\b(?:kayit|uye)\s+ol|\bkaydol|\b\d+\s*(?:kez|kere|defa|times)\b|\d+['a-z]*\s+(?:fazla|az)\s+(?:satin|alisveris|siparis)` +
			`|\bbirden\s+(?:fazla|cok)\b|\b` + numberWord + `\s+(?:kez|kere|defa|times|siparis|alisveris)|\btwice\b|\bsik\s` +
			`|\beski\s+(?:musteri|kullanici)|\bsadik|\bpasif|\baktif|\b(?:spent|spending|registered|loyal|inactive)\b|\bsigned\s+up\b`)

	// explainedNumberPattern finds the numbers of an offer, a date or an age. Every other number that
	// is not a period could be a condition.
	explainedNumberPattern = regexp.MustCompile(
		`%\s*\d+(?:[.,]\d+)?|\d+(?:[.,]\d+)?\s*(?:%|percent\b)|\byuzde\s+\d+` +
			`|\d[\d.,]*\s*(?:tl|lira|₺)?(?:'\w+)?\s+(?:degerinde\s+)?(?:indirim|kupon|hediye|cek\b|off\b|discount|coupon)` +
			`|\b\d{1,2}\s+` + monthName + `|\b` + monthName + `\s+\d{1,2}\b` +
			`|\d+(?:\s*-\s*\d+)?\s*(?:yas|years?\s+old\b)`)
	numberPattern = regexp.MustCompile(`\d+(?:[.,]\d+)*`)

	englishPattern         = regexp.MustCompile(`\b(?:the|who|users|customers|everyone|send|with|off)\b`)
	percentDiscountPattern = regexp.MustCompile(`%\s*(\d+(?:[.,]\d+)?)|(\d+(?:[.,]\d+)?)\s*(?:%|percent\b)|\byuzde\s+(\d+)`)
	amountDiscountPattern  = regexp.MustCompile(`(\d+(?:[.,]\d+)*)\s*(?:tl|lira)\w*\s+(?:degerinde\s+)?(?:indirim|kupon)`)

	// The phrases of the brief that shape the messages, and the ones that no condition can express.
	offerPattern = regexp.MustCompile(
		`(?:%\s*\d+(?:[.,]\d+)?|\byuzde\s+\d+|\b\d+(?:[.,]\d+)*\s*(?:%|percent\b))(?:\s+` + discountNoun + `)?` +
			`|\b\d+(?:[.,]\d+)*\s*(?:tl|lira)\w*\s+` + discountNoun)
	tonePattern = regexp.MustCompile(
		`\b` + toneWord + `(?:(?:\s*,\s*|\s+(?:ama|ve|but|and)\s+)` + toneWord + `)*`)
	unsupportedPhrasePattern = regexp.MustCompile(
		`\b(?:kadin|erkek)\w*|\b(?:women|men|female|male)\b|\d+(?:\s*-\s*\d+)?\s*(?:yas\w*|years?\s+old\b)(?:\s+(?:ustu|alti)\b)?`)

	channelChoicePattern = regexp.MustCompile(
		`\b(?:sms|e-?mail|e-?posta|mail)\w*\s+(?:veya|ya da|or)\s+(?:sms|e-?mail|e-?posta|mail)`)
	alternativePattern = regexp.MustCompile(`\b(?:veya|ya da|yahut|or)\b`)

	// The place patterns read the original text, because only a name starts with a capital letter.
	placePatterns = []*regexp.Regexp{
		regexp.MustCompile(`(\p{Lu}\p{L}+)['’](?i:[dt][ae](?:n|ki\p{L}*)?)(?:[^\p{L}]|$)`),
		regexp.MustCompile(`(\p{Lu}\p{L}+)(?:['’]\p{L}+)?\s+(?:hariç|dışında)`),
		regexp.MustCompile(`\b(?:in|from|outside|of)\s+(\p{Lu}\p{L}+)`),
	}
	// cityEndingPattern finds the ending after the apostrophe in the original text, such as "'daki".
	cityEndingPattern = regexp.MustCompile(`['’]\p{L}+$`)
	placePairPattern  = regexp.MustCompile(`(\p{Lu}\p{L}+)(?:['’]\p{L}+)?\s+(?:ve|veya|ya da|and|or)\s+(\p{Lu}\p{L}+)`)
	notPlacePattern   = regexp.MustCompile(`^(?:friday|cuma|` + monthName + `)$`)
)

const (
	numberWord = `(?:iki|uc|dort|bes|alti|yedi|sekiz|dokuz|on|two|three|four|five|six|seven|eight|nine|ten)`
	monthName  = `(?:ocak|subat|mart|nisan|mayis|haziran|temmuz|agustos|eylul|ekim|kasim|aralik` +
		`|january|february|march|april|may|june|july|august|september|october|november|december)`

	discountNoun = `(?:degerinde\s+|ek\s+)?(?:indirim|kupon|off\b|discount|coupon)`

	toneWord = `(?:samimi|kisa|resmi|eglenceli|sicak|sade|nazik|enerjik|friendly|short|formal|funny|warm|simple|polite)\b`

	unitEnding      = `(?:s|de|da|dur|dir|luk|lik|un|in|deki|daki)?\b`
	purchaseNoun    = `\b(?:satin|alisveris\w*|siparis\w*|odeme\w*)\s+(?:\w+\s+){0,2}?`
	englishNegation = `(?:\bnot|n't|\bnever|\bwithout|\bno)\s+(?:\w+\s+){0,2}?`
	cityEnding      = `(?:'\w+|[dt][ae]\w*|l[iu]\w*)?`
	citySeparator   = `(?:\s*,\s*|\s+(?:ve|veya|ya da|ile|and|or)\s+)`
)

var foldedLetters = strings.NewReplacer("ı", "i", "ş", "s", "ğ", "g", "ü", "u", "ö", "o", "ç", "c", "â", "a", "’", "'", "\u0307", "")

// foldText makes "İSTANBUL", "Istanbul" and "istanbul" equal.
func foldText(text string) string {
	return foldedLetters.Replace(strings.ToLowerSpecial(unicode.TurkishCase, text))
}

// buildCityPattern finds a list of cities, with the word before or after it that excludes them.
func buildCityPattern(foldedCities []string) *regexp.Regexp {
	names := make([]string, len(foldedCities))
	for i, city := range foldedCities {
		names[i] = regexp.QuoteMeta(city)
	}
	city := `\b(?:` + strings.Join(names, "|") + `)` + cityEnding + `\b`
	return regexp.MustCompile(
		`((?:\b(?:except|excluding|outside|other than)\s+(?:of\s+|for\s+)?(?:\w+\s+){0,2}?` +
			`|(?:\bnot|n't)\s+(?:(?:live|living|located|based|reside|residing|be)\s+){0,2}(?:in|from)\s+))?(` + city + `(?:` + citySeparator + city + `)*)` +
			`(\s+(?:(?:yasayan|oturan|bulunan|olan|kullanici|musteri|kisi)\w*\s+){0,2}(?:haric|disinda)` +
			`|\s+(?:olmayan|yasamayan|oturmayan|bulunmayan|degil))?`)
}
