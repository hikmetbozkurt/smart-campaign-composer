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

var (
	// ErrInvalidRule means that a rule breaks the closed list of conditions or their limits.
	ErrInvalidRule = errors.New("invalid segment rule")
	// ErrChangeNotAllowed means that an edit does more than change values and remove conditions.
	ErrChangeNotAllowed = errors.New("segment rule change is not allowed")
)

// Outcome tells what kind of audience a rule selects. Values match the API.
type Outcome string

const (
	OutcomeSegment Outcome = "segment"
	// OutcomeAllUsers is explicit: a rule without conditions never means "everyone" by accident.
	OutcomeAllUsers Outcome = "allUsers"
	// OutcomeNeedsClarification selects nobody: the brief is not clear enough and the marketer has to answer a question.
	OutcomeNeedsClarification Outcome = "needsClarification"
)

// Rule selects the audience of a campaign. A person must meet every condition.
// A usable Rule comes only from ParseRule, or from RestoreRule and ChangeConditions, which build on it.
type Rule struct {
	content ruleContent
}

type ruleContent struct {
	Outcome    Outcome     `json:"outcome"`
	Conditions []Condition `json:"conditions"`
	// UnsupportedRequests are the parts of the brief that no condition can express.
	UnsupportedRequests   []string `json:"unsupportedRequests"`
	ClarificationQuestion *string  `json:"clarificationQuestion"`
}

// ParseRule reads untrusted JSON and gives every condition an id. It reports every invalid condition at once.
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
	// Silence is not an answer: a missing list could hide a part of the brief that was not understood.
	if content.Conditions == nil || content.UnsupportedRequests == nil {
		return Rule{}, fmt.Errorf("%w: conditions and unsupportedRequests are required", ErrInvalidRule)
	}
	if slices.ContainsFunc(content.Conditions, func(condition Condition) bool { return condition.ID != "" }) {
		return Rule{}, fmt.Errorf("%w: conditions must not have an id", ErrInvalidRule)
	}
	if err := content.validate(knownCities); err != nil {
		return Rule{}, fmt.Errorf("%w: %w", ErrInvalidRule, err)
	}
	for i := range content.Conditions {
		content.Conditions[i].ID = fmt.Sprintf("c%d", i+1)
	}
	return Rule{content: content}, nil
}

// RestoreRule reads the JSON of a Rule that was validated before it was stored.
func RestoreRule(storedJSON []byte) (Rule, error) {
	var content ruleContent
	if err := json.Unmarshal(storedJSON, &content); err != nil {
		return Rule{}, fmt.Errorf("restore segment rule: %w", err)
	}
	return Rule{content: content}, nil
}

// ChangeConditions returns the rule with only the given conditions. Their values may differ from the
// current ones. New conditions, other types and an empty list are rejected, so an edit never
// turns the rule into "everyone".
func (r Rule) ChangeConditions(conditions []Condition, knownCities []string) (Rule, error) {
	if len(conditions) == 0 {
		return Rule{}, fmt.Errorf("%w: at least one condition must remain", ErrChangeNotAllowed)
	}
	for i, condition := range conditions {
		hasSameID := func(other Condition) bool { return other.ID == condition.ID }
		current := slices.IndexFunc(r.content.Conditions, hasSameID)
		if current < 0 || r.content.Conditions[current].ConditionType != condition.ConditionType {
			return Rule{}, fmt.Errorf("%w: condition %q is new or has another type", ErrChangeNotAllowed, condition.ID)
		}
		if slices.ContainsFunc(conditions[:i], hasSameID) {
			return Rule{}, fmt.Errorf("%w: condition %q is given twice", ErrChangeNotAllowed, condition.ID)
		}
	}
	changed := r.content
	changed.Conditions = conditions
	if err := changed.validate(knownCities); err != nil {
		return Rule{}, fmt.Errorf("%w: %w", ErrInvalidRule, err)
	}
	// The caller keeps its slice, so the rule needs its own copy.
	changed.Conditions = Rule{content: changed}.Conditions()
	return Rule{content: changed}, nil
}

func (c ruleContent) validate(knownCities []string) error {
	if err := c.validateTexts(); err != nil {
		return err
	}
	switch c.Outcome {
	case OutcomeAllUsers, OutcomeNeedsClarification:
		if len(c.Conditions) > 0 {
			return fmt.Errorf("%s must not have conditions", c.Outcome)
		}
		// "Everyone who likes coffee" must not become "everyone".
		if c.Outcome == OutcomeAllUsers && len(c.UnsupportedRequests) > 0 {
			return fmt.Errorf("%s must not have unsupportedRequests, use %s with a question instead",
				OutcomeAllUsers, OutcomeNeedsClarification)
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
			// Two ids do not make the same condition different.
			earlier.ID = condition.ID
			return reflect.DeepEqual(earlier, condition)
		})
		if isRepeated {
			problems = append(problems, fmt.Errorf("condition %d is repeated", i+1))
		}
	}
	return errors.Join(problems...)
}

func (c ruleContent) validateTexts() error {
	if (c.ClarificationQuestion != nil) != (c.Outcome == OutcomeNeedsClarification) {
		return fmt.Errorf("clarificationQuestion must be set for %s and null for other outcomes", OutcomeNeedsClarification)
	}
	if c.ClarificationQuestion != nil && !isReadableText(*c.ClarificationQuestion) {
		return errors.New("clarificationQuestion must not be empty")
	}
	for _, request := range c.UnsupportedRequests {
		if !isReadableText(request) {
			return errors.New("unsupportedRequests must not contain an empty text")
		}
	}
	return nil
}

// isReadableText also rejects the zero character, which PostgreSQL cannot store.
func isReadableText(text string) bool {
	return strings.TrimSpace(text) != "" && !strings.ContainsRune(text, 0)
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

// UnsupportedRequests returns the parts of the brief that the rule does not cover.
func (r Rule) UnsupportedRequests() []string {
	return slices.Clone(r.content.UnsupportedRequests)
}

// ClarificationQuestion returns the question to the marketer, empty unless the outcome is OutcomeNeedsClarification.
func (r Rule) ClarificationQuestion() string {
	if r.content.ClarificationQuestion == nil {
		return ""
	}
	return *r.content.ClarificationQuestion
}

// MarshalJSON writes the form that RestoreRule reads.
func (r Rule) MarshalJSON() ([]byte, error) {
	return json.Marshal(r.content)
}

// BuildComparisonKey is equal for two rules that select the same people by the same conditions.
// The order of conditions and cities, the ids and the unsupported requests do not matter.
func (r Rule) BuildComparisonKey() (string, error) {
	conditions := r.Conditions()
	keys := make([]string, len(conditions))
	for i, condition := range conditions {
		condition.ID = ""
		slices.Sort(condition.Values)
		conditionJSON, err := json.Marshal(condition)
		if err != nil {
			return "", fmt.Errorf("build comparison key: %w", err)
		}
		keys[i] = string(conditionJSON)
	}
	slices.Sort(keys)
	return string(r.content.Outcome) + strings.Join(keys, ""), nil
}

// Describe explains the rule to the marketer. It comes from the rule itself, not from the LLM,
// so it always matches what the query selects. It is empty for a rule that needs clarification.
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
