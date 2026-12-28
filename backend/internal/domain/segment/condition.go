package segment

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Field is a customer property that a condition can test. Values match the API.
type Field string

const (
	FieldCity          Field = "city"
	FieldPurchaseCount Field = "purchaseCount"
	FieldTotalSpent    Field = "totalSpent"
	FieldRegisteredAt  Field = "registeredAt"
)

// Operator is a comparison that a condition can make. Values match the API.
type Operator string

const (
	OperatorIn            Operator = "in"
	OperatorNotIn         Operator = "notIn"
	OperatorAtLeast       Operator = "atLeast"
	OperatorAtMost        Operator = "atMost"
	OperatorWithinDays    Operator = "withinDays"
	OperatorNotWithinDays Operator = "notWithinDays"
	// OperatorLatestWithoutSubsequentEvent finds abandoned carts (docs/architecture.md, section 4.1).
	OperatorLatestWithoutSubsequentEvent Operator = "latestWithoutSubsequentEvent"
)

const (
	minDays = 1
	maxDays = 365
)

// ConditionType is what a condition tests, without the value it tests for. Either Field or Event is set.
type ConditionType struct {
	Field           Field     `json:"field,omitempty"`
	Event           EventType `json:"event,omitempty"`
	Operator        Operator  `json:"operator"`
	SubsequentEvent EventType `json:"subsequentEvent,omitempty"`
}

// Condition is one requirement of a rule. Only the value that its type needs is set.
type Condition struct {
	// ID stays the same while the marketer edits the rule. ParseRule sets it, the LLM never does.
	ID string `json:"id,omitempty"`
	ConditionType
	Values []string `json:"values,omitempty"`
	Value  *float64 `json:"value,omitempty"`
	Days   *int     `json:"days,omitempty"`
	// Phrases are the words of the brief that the condition comes from. They do not change what it selects.
	Phrases []string `json:"phrases,omitempty"`
}

type valueKind int

const (
	valueCities valueKind = iota
	valueDays
	valueCount
	valueAmount
)

type conditionDefinition struct {
	valueKind valueKind
	// descriptionFormat has one %s for the value.
	descriptionFormat string
}

func (c Condition) validate(knownCities []string) error {
	definition, isAllowed := conditionDefinitions[c.ConditionType]
	if !isAllowed {
		return fmt.Errorf("this combination of field, event and operator is not allowed: %+v", c.ConditionType)
	}
	kind := definition.valueKind
	needsNumber := kind == valueCount || kind == valueAmount
	if (c.Values != nil) != (kind == valueCities) || (c.Days != nil) != (kind == valueDays) || (c.Value != nil) != needsNumber {
		return fmt.Errorf("%s needs exactly one of values, value and days, matching its type", c.Operator)
	}
	switch kind {
	case valueCities:
		return validateCities(c.Values, knownCities)
	case valueDays:
		if *c.Days < minDays || *c.Days > maxDays {
			return fmt.Errorf("days must be between %d and %d, got %d", minDays, maxDays, *c.Days)
		}
	case valueCount, valueAmount:
		if *c.Value < 0 {
			return fmt.Errorf("value must not be negative, got %v", *c.Value)
		}
		if kind == valueCount && *c.Value != math.Trunc(*c.Value) {
			return fmt.Errorf("%s must be a whole number, got %v", c.Field, *c.Value)
		}
	}
	return nil
}

func validateCities(cities, knownCities []string) error {
	if len(cities) == 0 {
		return fmt.Errorf("values must contain at least one city")
	}
	for i, city := range cities {
		if !slices.Contains(knownCities, city) {
			return fmt.Errorf("unknown city %q", city)
		}
		if slices.Contains(cities[:i], city) {
			return fmt.Errorf("city %q is repeated", city)
		}
	}
	return nil
}

func (c Condition) clone() Condition {
	c.Values = slices.Clone(c.Values)
	c.Phrases = slices.Clone(c.Phrases)
	if c.Value != nil {
		c.Value = new(*c.Value)
	}
	if c.Days != nil {
		c.Days = new(*c.Days)
	}
	return c
}

func (c Condition) describe() string {
	definition := conditionDefinitions[c.ConditionType]
	var value string
	switch definition.valueKind {
	case valueCities:
		value = strings.Join(c.Values, ", ")
	case valueDays:
		value = strconv.Itoa(*c.Days)
	case valueCount, valueAmount:
		value = strings.Replace(strconv.FormatFloat(*c.Value, 'f', -1, 64), ".", decimalSeparator, 1)
	}
	return fmt.Sprintf(definition.descriptionFormat, value)
}
