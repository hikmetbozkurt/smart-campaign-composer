package mockllm

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/composer"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

const fragmentCharacters = 8

// IdentifyContent implements composer.ContentModel.
func (m *Model) IdentifyContent(composer.ContentRequest) string { return "" }

// StreamContent implements composer.ContentModel. It repeats only the discount of the brief, so it invents nothing.
func (m *Model) StreamContent(ctx context.Context, request composer.ContentRequest, onFragment func(fragment string)) error {
	answer, err := json.Marshal(writeTexts(request))
	if err != nil {
		return fmt.Errorf("write mock content: %w", err)
	}
	for rest := []rune(string(answer)); len(rest) > 0; {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(m.fragmentDelay):
		}
		length := min(fragmentCharacters, len(rest))
		onFragment(string(rest[:length]))
		rest = rest[length:]
	}
	return nil
}

func writeTexts(request composer.ContentRequest) content.Texts {
	brief := foldText(request.Brief)
	texts := turkishTexts
	if englishPattern.MatchString(brief) {
		texts = englishTexts
	}
	message, subject := texts.generalReason, texts.otherSubject
	if hasWaitingCart(request.Segment) {
		message, subject = texts.cartReason, texts.cartSubject
	}
	if discount := findDiscount(brief, texts.percentFormat); discount != "" {
		message += fmt.Sprintf(texts.offer, discount)
		subject = fmt.Sprintf(texts.offerSubject, discount)
	}
	return content.Texts{
		SMSBody:      fmt.Sprintf(texts.smsFormat, message),
		EmailSubject: subject,
		EmailBody:    fmt.Sprintf(texts.emailFormat, message),
	}
}

// hasWaitingCart reads the rule, not the brief: "sepete ürün eklemeyenler" also mentions a cart.
// Only this condition proves that the items are still in the cart.
func hasWaitingCart(rule segment.Rule) bool {
	return slices.ContainsFunc(rule.Conditions(), func(condition segment.Condition) bool {
		return condition.Operator == segment.OperatorLatestWithoutSubsequentEvent
	})
}

// findDiscount returns the first discount, such as "%30" or "100 TL", or an empty text.
func findDiscount(brief, percentFormat string) string {
	if match := percentDiscountPattern.FindStringSubmatch(brief); match != nil {
		return fmt.Sprintf(percentFormat, cmp.Or(match[1], match[2], match[3]))
	}
	if match := amountDiscountPattern.FindStringSubmatch(brief); match != nil {
		return match[1] + " TL"
	}
	return ""
}
