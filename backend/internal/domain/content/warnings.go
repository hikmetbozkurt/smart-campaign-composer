package content

import (
	"regexp"
	"slices"
	"strings"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
)

// WarningCode is something the marketer should look at. It never blocks the approval. Values match the API.
type WarningCode string

const (
	WarningNumberNotInBrief WarningCode = "numberNotInBrief"
	WarningLinkNotInBrief   WarningCode = "linkNotInBrief"
)

// Warning lists the suspicious values of one text.
type Warning struct {
	Code   WarningCode `json:"code"`
	Field  Field       `json:"field,omitempty"`
	Values []string    `json:"values,omitempty"`
}

var (
	numberPattern = regexp.MustCompile(`\d+(?:[.,]\d+)*`)
	// A name before the dot needs a letter, so "30.yıl" is not a link. The ending has one letter case,
	// so a missing space as in "bitti.Hemen" is not a link either.
	linkPattern = regexp.MustCompile(
		`(?i:https?://|www\.)[^\s'’"<>]+` +
			`|(?:[\p{L}\d-]*\p{L}[\p{L}\d-]*\.)+(?:\p{Ll}{2,}|\p{Lu}{2,})(?:/[^\s'’"<>]*)?`)
	linkPrefixPattern = regexp.MustCompile(`^(?i:https?://)?(?i:www\.)?`)
)

// FindWarnings looks for numbers and links that the brief does not mention, in the texts of the open channels.
func (c Content) FindWarnings(brief string, channels []delivery.Channel) []Warning {
	briefNumbers, briefLinks := findNumbersAndLinks(brief)
	warnings := []Warning{}
	for _, named := range c.texts.List() {
		channel := delivery.ChannelEmail
		if named.Field == FieldSMSBody {
			channel = delivery.ChannelSMS
		}
		if !slices.Contains(channels, channel) {
			continue
		}
		numbers, links := findNumbersAndLinks(named.Text)
		if values := findMissing(numbers, briefNumbers, normalizeNumber); len(values) > 0 {
			warnings = append(warnings, Warning{WarningNumberNotInBrief, named.Field, values})
		}
		if values := findMissing(links, briefLinks, normalizeLink); len(values) > 0 {
			warnings = append(warnings, Warning{WarningLinkNotInBrief, named.Field, values})
		}
	}
	return warnings
}

// findNumbersAndLinks does not count a number inside a link: the link itself is compared.
func findNumbersAndLinks(text string) (numbers, links []string) {
	text = removeVariables(text)
	for _, link := range linkPattern.FindAllString(text, -1) {
		links = append(links, strings.TrimRight(link, ".,;:!?)"))
	}
	return numberPattern.FindAllString(linkPattern.ReplaceAllString(text, " "), -1), links
}

// findMissing returns the values that are not known, each of them once and as it is written in the text.
func findMissing(values, knownValues []string, normalize func(string) string) []string {
	var seen, missing []string
	for _, known := range knownValues {
		seen = append(seen, normalize(known))
	}
	for _, value := range values {
		if normalized := normalize(value); !slices.Contains(seen, normalized) {
			seen = append(seen, normalized)
			missing = append(missing, value)
		}
	}
	return missing
}

// normalizeNumber makes "1.000", "1,000" and "1000" equal, and "1,5" and "1.5".
func normalizeNumber(number string) string {
	const thousandsGroupLength = 3
	var normalized strings.Builder
	for i, group := range strings.FieldsFunc(number, func(r rune) bool { return r == '.' || r == ',' }) {
		if i > 0 && len(group) != thousandsGroupLength {
			normalized.WriteByte('.')
		}
		normalized.WriteString(group)
	}
	return normalized.String()
}

// normalizeLink keeps the letter case of the path: "bit.ly/a" and "bit.ly/A" are different pages.
func normalizeLink(link string) string {
	host, path, _ := strings.Cut(linkPrefixPattern.ReplaceAllString(link, ""), "/")
	return strings.TrimRight(strings.ToLower(host)+"/"+path, "/")
}
