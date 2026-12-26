package segment

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strings"
)

const maxConditions = 10

// ErrInvalidRule means that a rule breaks the closed list of conditions or their limits.
var ErrInvalidRule = errors.New("invalid segment rule")

// Outcome tells what kind of audience a rule selects. Values match the API.
type Outcome string

const (
	OutcomeSegment Outcome = "segment"
	// OutcomeAllUsers is explicit: a rule without conditions never means "everyone" by accident.
	OutcomeAllUsers Outcome = "allUsers"
)

// Rule selects the audience of a campaign. A person must meet every condition.
// ParseRule is the only way to get a usable Rule.
type Rule struct {
	content ruleContent
}

type ruleContent struct {
	Outcome    Outcome     `json:"outcome"`
	Conditions []Condition `json:"conditions"`
}

// ParseRule reads untrusted JSON. It reports every invalid condition at once.
func ParseRule(ruleJSON []byte, knownCities []string) (Rule, error) {
	decoder := json.NewDecoder(bytes.NewReader(ruleJSON))
	decoder.DisallowUnknownFields()
	var content ruleContent
	if err := decoder.Decode(&content); err != nil {
		return Rule{}, fmt.Errorf("%w: %w", ErrInvalidRule, err)
	}
	if _, err := decoder.Token(); err != io.EOF {
		return Rule{}, fmt.Errorf("%w: unexpected text after the JSON object", ErrInvalidRule)
	}
	if err := content.validate(knownCities); err != nil {
		return Rule{}, fmt.Errorf("%w: %w", ErrInvalidRule, err)
	}
	return Rule{content: content}, nil
}

func (c ruleContent) validate(knownCities []string) error {
	switch c.Outcome {
	case OutcomeAllUsers:
		if len(c.Conditions) > 0 {
			return fmt.Errorf("%s must not have conditions", OutcomeAllUsers)
		}
		return nil
	case OutcomeSegment:
		if len(c.Conditions) == 0 || len(c.Conditions) > maxConditions {
			return fmt.Errorf("%s needs 1 to %d conditions, got %d", OutcomeSegment, maxConditions, len(c.Conditions))
		}
	default:
		return fmt.Errorf("unknown outcome %q", c.Outcome)
	}

	var problems []error
	for i, condition := range c.Conditions {
		if err := condition.validate(knownCities); err != nil {
			problems = append(problems, fmt.Errorf("condition %d: %w", i+1, err))
		}
		isRepeated := slices.ContainsFunc(c.Conditions[:i], func(earlier Condition) bool {
			return reflect.DeepEqual(earlier, condition)
		})
		if isRepeated {
			problems = append(problems, fmt.Errorf("condition %d is repeated", i+1))
		}
	}
	return errors.Join(problems...)
}

// Outcome returns the kind of audience. It is empty for a Rule that did not come from ParseRule.
func (r Rule) Outcome() Outcome {
	return r.content.Outcome
}

// Conditions returns copies in the order they were given: changing them does not change the validated rule.
func (r Rule) Conditions() []Condition {
	conditions := make([]Condition, len(r.content.Conditions))
	for i, condition := range r.content.Conditions {
		conditions[i] = condition.clone()
	}
	return conditions
}

// MarshalJSON writes the form that ParseRule reads.
func (r Rule) MarshalJSON() ([]byte, error) {
	return json.Marshal(r.content)
}

// Describe explains the rule to the marketer. It comes from the rule itself, not from the LLM,
// so it always matches what the query selects.
func (r Rule) Describe() string {
	if r.content.Outcome == OutcomeAllUsers {
		return allUsersDescription
	}
	descriptions := make([]string, len(r.content.Conditions))
	for i, condition := range r.content.Conditions {
		descriptions[i] = condition.describe()
	}
	return strings.Join(descriptions, " ")
}
