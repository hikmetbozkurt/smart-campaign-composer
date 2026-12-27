package content

import (
	"strings"
	"unicode/utf8"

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
	// QueuedTexts are the texts that were frozen at the approval, nil for a draft.
	// The data of the person can change later, the message cannot.
	QueuedTexts *Texts
}

// Personalize replaces the variables with the data of one person, or returns the texts already queued for them.
func (c Content) Personalize(recipient Recipient) Texts {
	if recipient.QueuedTexts != nil {
		return *recipient.QueuedTexts
	}
	replacer := newVariableReplacer(recipient.FirstName, recipient.LastName, recipient.City)
	return Texts{
		SMSBody:      replacer.Replace(c.texts.SMSBody),
		EmailSubject: replacer.Replace(c.texts.EmailSubject),
		EmailBody:    replacer.Replace(c.texts.EmailBody),
	}
}

// VariableLength is the number of characters that a variable needs for the longest value.
type VariableLength struct {
	Variable string
	Longest  int
}

// MeasureVariables tells the writer how much room every variable needs, without telling any value.
func MeasureVariables(recipients []Recipient) []VariableLength {
	lengths := make([]VariableLength, len(variables))
	for i, variable := range variables {
		lengths[i].Variable = variable
	}
	for _, recipient := range recipients {
		for i, value := range []string{recipient.FirstName, recipient.LastName, recipient.City} {
			lengths[i].Longest = max(lengths[i].Longest, utf8.RuneCountInString(value))
		}
	}
	return lengths
}

// removeVariables leaves a space, so that the text around a variable does not grow together.
func removeVariables(text string) string {
	return newVariableReplacer(" ", " ", " ").Replace(text)
}

// newVariableReplacer reads a text once: a name that looks like a variable is not replaced again.
func newVariableReplacer(firstName, lastName, city string) *strings.Replacer {
	return strings.NewReplacer(variables[0], firstName, variables[1], lastName, variables[2], city)
}
