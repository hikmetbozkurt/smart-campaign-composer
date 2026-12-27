package content

import (
	"strings"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
)

// variables are the only placeholders a text may contain.
var variables = [...]string{"{{first_name}}", "{{last_name}}", "{{city}}"}

// Recipient is a person who can receive the campaign on at least one channel.
type Recipient struct {
	UserID    int64
	FirstName string
	LastName  string
	City      string
	// Channels are the ones the person gave consent for.
	Channels []delivery.Channel
}

// Personalize replaces the variables with the data of one person.
func (c Content) Personalize(recipient Recipient) Texts {
	replacer := newVariableReplacer(recipient.FirstName, recipient.LastName, recipient.City)
	return Texts{
		SMSBody:      replacer.Replace(c.texts.SMSBody),
		EmailSubject: replacer.Replace(c.texts.EmailSubject),
		EmailBody:    replacer.Replace(c.texts.EmailBody),
	}
}

// removeVariables leaves a space, so that the text around a variable does not grow together.
func removeVariables(text string) string {
	return newVariableReplacer(" ", " ", " ").Replace(text)
}

// newVariableReplacer reads a text once: a name that looks like a variable is not replaced again.
func newVariableReplacer(firstName, lastName, city string) *strings.Replacer {
	return strings.NewReplacer(variables[0], firstName, variables[1], lastName, variables[2], city)
}
