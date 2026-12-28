// Package content holds the rules of the texts that a campaign sends.
package content

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"
)

// The limits count Unicode characters after personalization, except for the email body.
const (
	MaxSMSCharacters          = 160
	MaxEmailSubjectCharacters = 80
	MaxEmailBodyCharacters    = 5000

	lineBreaks = "\n\r\u0085\u2028\u2029"
)

// ErrInvalid means that a text is empty, badly formed or uses an unknown variable.
// A text over a channel limit is valid: only the approval is blocked.
var ErrInvalid = errors.New("campaign content is invalid")

// Field names one text of a campaign. Values match the API and the LLM schema.
type Field string

const (
	FieldSMSBody      Field = "smsBody"
	FieldEmailSubject Field = "emailSubject"
	FieldEmailBody    Field = "emailBody"
)

// Texts are the texts of a campaign before validation. They can contain variables.
type Texts struct {
	SMSBody      string `json:"smsBody"`
	EmailSubject string `json:"emailSubject"`
	EmailBody    string `json:"emailBody"`
}

// FieldText is one text together with its name.
type FieldText struct {
	Field Field
	Text  string
}

// List returns every text in the order the marketer reads them.
func (t Texts) List() []FieldText {
	return []FieldText{{FieldSMSBody, t.SMSBody}, {FieldEmailSubject, t.EmailSubject}, {FieldEmailBody, t.EmailBody}}
}

// Content is a valid set of texts. A usable Content comes only from New, Parse or Restore.
type Content struct {
	texts Texts
}

// Parse reads the untrusted JSON of the LLM.
func Parse(contentJSON []byte) (Content, error) {
	decoder := json.NewDecoder(bytes.NewReader(contentJSON))
	decoder.DisallowUnknownFields()
	var texts Texts
	if err := decoder.Decode(&texts); err != nil {
		return Content{}, fmt.Errorf("%w: %w", ErrInvalid, err)
	}
	if _, err := decoder.Token(); err != io.EOF {
		return Content{}, fmt.Errorf("%w: unexpected text after the JSON object", ErrInvalid)
	}
	return New(texts)
}

// New validates the texts and reports every problem at once.
func New(texts Texts) (Content, error) {
	var problems []error
	for _, named := range texts.List() {
		if err := validateText(named); err != nil {
			problems = append(problems, fmt.Errorf("%s %w", named.Field, err))
		}
	}
	if len(problems) > 0 {
		return Content{}, fmt.Errorf("%w: %w", ErrInvalid, errors.Join(problems...))
	}
	return Content{texts: texts}, nil
}

// Restore returns texts that were validated before they were stored.
func Restore(texts Texts) Content {
	return Content{texts: texts}
}

// Texts returns the texts with their variables.
func (c Content) Texts() Texts {
	return c.texts
}

func validateText(named FieldText) error {
	if strings.TrimSpace(named.Text) == "" {
		return errors.New("must not be empty")
	}
	// PostgreSQL cannot store the zero character.
	if strings.ContainsRune(named.Text, 0) {
		return errors.New("must not contain the zero character")
	}
	if named.Field == FieldEmailBody && utf8.RuneCountInString(named.Text) > MaxEmailBodyCharacters {
		return fmt.Errorf("must have at most %d characters", MaxEmailBodyCharacters)
	}
	if named.Field == FieldEmailSubject && strings.ContainsAny(named.Text, lineBreaks) {
		return errors.New("must not contain a line break")
	}
	if rest := removeVariables(named.Text); strings.Contains(rest, "{{") || strings.Contains(rest, "}}") {
		return fmt.Errorf("must use double braces only for %s", strings.Join(variables[:], ", "))
	}
	return nil
}
