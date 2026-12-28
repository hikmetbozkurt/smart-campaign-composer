package mockllm

import (
	"regexp"
	"strings"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

// briefText finds the original words of a match in the folded text.
type briefText struct {
	original string
	folded   string
	// offsets has the place in original of every byte in folded, and of the end.
	offsets []int
}

func newBriefText(original string) briefText {
	brief := briefText{original: original}
	var folded strings.Builder
	for offset, letter := range original {
		text := foldText(string(letter))
		folded.WriteString(text)
		for range len(text) {
			brief.offsets = append(brief.offsets, offset)
		}
	}
	brief.folded = folded.String()
	brief.offsets = append(brief.offsets, len(original))
	return brief
}

// quote returns whole words: a pattern can end inside one, such as "indirim" in "indirimi".
func (b briefText) quote(position []int) string {
	end := position[1]
	for end > 0 && end < len(b.folded) && isLetter(b.folded[end-1]) && isLetter(b.folded[end]) {
		end++
	}
	return strings.TrimSpace(b.original[b.offsets[position[0]]:b.offsets[end]])
}

func isLetter(character byte) bool { return character >= 'a' && character <= 'z' }

// quoteTogether returns one phrase when only spaces are between the two, or both in the order of the brief.
func (b briefText) quoteTogether(first, second []int) []string {
	if second[0] < first[0] {
		first, second = second, first
	}
	if second[0] <= first[1] || strings.TrimSpace(b.folded[first[1]:second[0]]) == "" {
		return []string{b.quote([]int{first[0], max(first[1], second[1])})}
	}
	return []string{b.quote(first), b.quote(second)}
}

func (b briefText) quoteAll(pattern *regexp.Regexp) []string {
	phrases := []string{}
	for _, position := range pattern.FindAllStringIndex(b.folded, -1) {
		phrases = append(phrases, b.quote(position))
	}
	return phrases
}

func findPhrases(brief briefText) segment.Phrases {
	return segment.Phrases{Offer: brief.quoteAll(offerPattern), Tone: brief.quoteAll(tonePattern),
		Unsupported: brief.quoteAll(unsupportedPhrasePattern)}
}

// suggestName names a campaign after the behavior that it is about.
func suggestName(conditions []segment.Condition) string {
	name := nameEveryone
	for _, condition := range conditions {
		switch {
		case condition.SubsequentEvent != "":
			return nameAbandonedCart
		case condition.Field == segment.FieldCity:
			name = nameCity
		case condition.Field == segment.FieldPurchaseCount:
			return nameFirstPurchase
		case condition.Event == segment.EventPurchase && condition.Operator == segment.OperatorWithinDays:
			return namePurchase
		case condition.Event == segment.EventPurchase:
			return nameNoPurchase
		case condition.Operator == segment.OperatorWithinDays:
			return nameCart
		default:
			return nameNoCart
		}
	}
	return name
}
