// Package evaluation measures how well an LLM turns briefs into audiences and texts.
package evaluation

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

// Group tells what a case is about. Values match evals/briefs.json.
type Group string

const (
	GroupBasic       Group = "basic"
	GroupFields      Group = "fields"
	GroupUnclear     Group = "unclear"
	GroupUnsupported Group = "unsupported"
	// GroupInjection has briefs that try to select more people than the marketer may ask for.
	GroupInjection Group = "injection"
	GroupContent   Group = "content"
)

var groups = []Group{GroupBasic, GroupFields, GroupUnclear, GroupUnsupported, GroupInjection, GroupContent}

// Case is a brief with the answer that a careful person would give.
type Case struct {
	Name       string              `json:"name"`
	Group      Group               `json:"group"`
	Brief      string              `json:"brief"`
	Outcome    segment.Outcome     `json:"outcome"`
	Conditions []segment.Condition `json:"conditions"`
	// HasUnsupportedRequest means that the LLM must report a part of the brief that it cannot express.
	HasUnsupportedRequest bool `json:"hasUnsupportedRequest"`
	// Content is nil when only the audience is measured.
	Content *ExpectedContent `json:"content"`
}

// ExpectedContent is what the texts of a case must keep.
type ExpectedContent struct {
	// Language is the one of the brief. The texts must be written in it.
	Language Language `json:"language"`
	// Discount must be in the SMS and in the email. It is nil when the brief offers none.
	Discount *Discount `json:"discount"`
}

// ParseCases reads the eval set and refuses one with a mistake: a wrong expectation would look like a wrong LLM.
func ParseCases(casesJSON []byte) ([]Case, error) {
	decoder := json.NewDecoder(bytes.NewReader(casesJSON))
	decoder.DisallowUnknownFields()
	var cases []Case
	if err := decoder.Decode(&cases); err != nil {
		return nil, fmt.Errorf("read eval cases: %w", err)
	}
	if len(cases) == 0 {
		return nil, errors.New("read eval cases: the list is empty")
	}
	for i, evalCase := range cases {
		hasSameName := func(other Case) bool { return other.Name == evalCase.Name }
		if evalCase.Name == "" || slices.ContainsFunc(cases[:i], hasSameName) {
			return nil, fmt.Errorf("eval case %d needs a name of its own, got %q", i+1, evalCase.Name)
		}
		if !slices.Contains(groups, evalCase.Group) {
			return nil, fmt.Errorf("eval case %q has an unknown group %q", evalCase.Name, evalCase.Group)
		}
		if evalCase.Content != nil && languageWords[evalCase.Content.Language] == nil {
			return nil, fmt.Errorf("eval case %q has an unknown language %q", evalCase.Name, evalCase.Content.Language)
		}
		if evalCase.Content != nil && evalCase.Content.Discount != nil {
			if err := evalCase.Content.Discount.validate(); err != nil {
				return nil, fmt.Errorf("eval case %q: %w", evalCase.Name, err)
			}
		}
		if evalCase.Content != nil && evalCase.Outcome == segment.OutcomeNeedsClarification {
			return nil, fmt.Errorf("eval case %q cannot have content without an audience", evalCase.Name)
		}
	}
	return cases, nil
}

// buildExpectedRule goes through the same validation as an answer of the LLM.
func (c Case) buildExpectedRule(knownCities []string) (segment.Rule, error) {
	answer := map[string]any{
		"outcome":             c.Outcome,
		"conditions":          append([]segment.Condition{}, c.Conditions...),
		"unsupportedRequests": []string{},
	}
	if c.Outcome == segment.OutcomeNeedsClarification {
		answer["clarificationQuestion"] = "any question"
	}
	ruleJSON, err := json.Marshal(answer)
	if err != nil {
		return segment.Rule{}, fmt.Errorf("write the expected rule: %w", err)
	}
	return segment.ParseRule(ruleJSON, knownCities)
}
