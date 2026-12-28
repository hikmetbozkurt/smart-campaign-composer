// Package mockllm stands in for the real LLM when there is no API key, and in tests.
package mockllm

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/composer"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

const maxPeriodDays = 365

var unitDays = map[string]int{
	"gun": 1, "hafta": 7, "ay": 30, "yil": 365,
	"day": 1, "week": 7, "month": 30, "year": 365,
}

// Model reads a brief with fixed rules. The same brief always gives the same answer.
// It knows cities, carts, purchases and periods. It asks a question about numbers, alternatives and
// places that it cannot turn into a condition, but it does not notice every word that it does not know.
type Model struct {
	fragmentDelay time.Duration
}

// NewModel creates a Model. fragmentDelay is the pause between two pieces of streamed text.
func NewModel(fragmentDelay time.Duration) *Model {
	return &Model{fragmentDelay: fragmentDelay}
}

type segmentAnswer struct {
	Outcome               segment.Outcome     `json:"outcome"`
	Conditions            []segment.Condition `json:"conditions"`
	UnsupportedRequests   []string            `json:"unsupportedRequests"`
	ClarificationQuestion *string             `json:"clarificationQuestion"`
	Phrases               segment.Phrases     `json:"phrases"`
	CampaignName          string              `json:"campaignName"`
}

// IdentifySegment implements composer.SegmentModel. Mock answers cost nothing, so they are not kept.
func (m *Model) IdentifySegment(composer.SegmentRequest) string { return "" }

// ProposeSegment implements composer.SegmentModel.
func (m *Model) ProposeSegment(_ context.Context, request composer.SegmentRequest) ([]byte, error) {
	original := newBriefText(request.Brief)
	brief := original.folded
	answer := segmentAnswer{Outcome: segment.OutcomeSegment, UnsupportedRequests: findUnsupportedRequests(brief), Phrases: findPhrases(original)}

	cityConditions, briefWithoutCities := findCityConditions(original, request.Cities)
	behaviorConditions, question := findBehaviorConditions(original)
	// A nil list would become null in the JSON, and that is not a valid answer.
	answer.Conditions = append(append([]segment.Condition{}, cityConditions...), behaviorConditions...)

	if unknownCity := findUnknownCity(request.Brief, request.Cities); unknownCity != "" {
		question = fmt.Sprintf(questionUnknownCity, unknownCity)
	} else if notUnderstoodPattern.MatchString(brief) {
		question = questionNotUnderstood
	} else if number := findUnknownNumber(brief); number != "" {
		question = fmt.Sprintf(questionUnknownNumber, number)
	} else if hasAlternatives(briefWithoutCities) {
		question = questionAlternatives
	}
	if question == "" && len(answer.Conditions) == 0 {
		// "All women" must not become "all users", so an unsupported request rules out everyone.
		if everyonePattern.MatchString(brief) && len(answer.UnsupportedRequests) == 0 {
			answer.Outcome = segment.OutcomeAllUsers
			answer.Phrases.Everyone = original.quoteAll(everyonePattern)
		} else {
			question = questionAudience
		}
	}
	if question != "" {
		answer.Outcome = segment.OutcomeNeedsClarification
		answer.Conditions = []segment.Condition{}
		answer.ClarificationQuestion = &question
	}
	answer.CampaignName = suggestName(answer.Conditions)
	return json.Marshal(answer)
}

func findUnsupportedRequests(brief string) []string {
	requests := []string{}
	if genderPattern.MatchString(brief) {
		requests = append(requests, unsupportedGender)
	}
	if agePattern.MatchString(brief) {
		requests = append(requests, unsupportedAge)
	}
	return requests
}

// findUnknownNumber returns the first number that could be a condition, such as "3 sipariş".
func findUnknownNumber(brief string) string {
	rest := periodPattern.ReplaceAllString(brief, " ")
	return numberPattern.FindString(explainedNumberPattern.ReplaceAllString(rest, " "))
}

// hasAlternatives expects a brief without its cities: "İstanbul or Ankara" is one condition.
func hasAlternatives(briefWithoutCities string) bool {
	return alternativePattern.MatchString(channelChoicePattern.ReplaceAllString(briefWithoutCities, " "))
}

// findCityConditions also returns the brief without the cities it has found.
func findCityConditions(original briefText, cities []string) ([]segment.Condition, string) {
	brief := original.folded
	if len(cities) == 0 {
		return nil, brief
	}
	foldedCities := make([]string, len(cities))
	for i, city := range cities {
		foldedCities[i] = foldText(city)
	}
	included, excluded := newCityCondition(segment.OperatorIn), newCityCondition(segment.OperatorNotIn)
	cityPattern := buildCityPattern(foldedCities)
	for _, match := range cityPattern.FindAllStringSubmatchIndex(brief, -1) {
		target := &included
		if readGroup(brief, match, 1) != "" || readGroup(brief, match, 3) != "" {
			target = &excluded
		}
		for i, city := range foldedCities {
			if strings.Contains(readGroup(brief, match, 2), city) && !slices.Contains(target.Values, cities[i]) {
				target.Values = append(target.Values, cities[i])
			}
		}
		target.Phrases = append(target.Phrases, cityEndingPattern.ReplaceAllString(original.quote(match[:2]), ""))
	}
	var conditions []segment.Condition
	for _, condition := range []segment.Condition{included, excluded} {
		if len(condition.Values) > 0 {
			conditions = append(conditions, condition)
		}
	}
	return conditions, cityPattern.ReplaceAllString(brief, " ")
}

func findUnknownCity(brief string, cities []string) string {
	isKnown := func(name string) bool {
		return slices.ContainsFunc(cities, func(city string) bool { return foldText(city) == foldText(name) })
	}
	for _, pattern := range placePatterns {
		for _, match := range pattern.FindAllStringSubmatch(brief, -1) {
			if !isKnown(match[1]) && !notPlacePattern.MatchString(foldText(match[1])) {
				return match[1]
			}
		}
	}
	// Next to a known city, the other name is a city too.
	for _, match := range placePairPattern.FindAllStringSubmatch(brief, -1) {
		if isKnown(match[1]) && !isKnown(match[2]) {
			return match[2]
		}
		if isKnown(match[2]) && !isKnown(match[1]) {
			return match[1]
		}
	}
	return ""
}

// findBehaviorConditions returns the cart and purchase conditions, or the question that must be answered first.
func findBehaviorConditions(original briefText) ([]segment.Condition, string) {
	brief := original.folded
	periods := findPeriods(brief)
	for _, period := range periods {
		if period.days < 1 || period.days > maxPeriodDays {
			return nil, fmt.Sprintf(questionPeriodTooLong, maxPeriodDays)
		}
	}

	noCart := noCartPattern.FindStringIndex(brief)
	cart := findOutside(cartPattern.FindAllStringIndex(brief, -1), noCart)
	noPurchase := noPurchasePattern.FindStringIndex(brief)
	purchase := findOutside(purchasePattern.FindAllStringIndex(brief, -1), noPurchase)
	if noPurchase == nil && cart != nil {
		noPurchase = bareNoPurchasePattern.FindStringIndex(brief)
	}
	abandonedCart := abandonedCartPattern.FindStringIndex(brief)
	// An abandoned cart can stand in two places: "added to the cart" and "did not buy".
	var withoutPurchase []int
	if abandonedCart == nil && cart != nil && noPurchase != nil && isSamePeriod(periods, cart, noPurchase) {
		abandonedCart, withoutPurchase = cart, noPurchase
	}
	if abandonedCart != nil {
		cart, noPurchase = nil, nil
	}

	if len(periods) == 0 && noPurchase != nil && cart == nil && noCart == nil && purchase == nil {
		if never := neverPattern.FindStringIndex(brief); never != nil {
			condition := newNeverPurchasedCondition()
			condition.Phrases = original.quoteTogether(never, noPurchase)
			return []segment.Condition{condition}, ""
		}
	}

	behaviors := []struct {
		position []int
		kind     segment.ConditionType
	}{
		{abandonedCart, segment.ConditionType{Event: segment.EventCartAdded,
			Operator: segment.OperatorLatestWithoutSubsequentEvent, SubsequentEvent: segment.EventPurchase}},
		{cart, segment.ConditionType{Event: segment.EventCartAdded, Operator: segment.OperatorWithinDays}},
		{noCart, segment.ConditionType{Event: segment.EventCartAdded, Operator: segment.OperatorNotWithinDays}},
		{purchase, segment.ConditionType{Event: segment.EventPurchase, Operator: segment.OperatorWithinDays}},
		{noPurchase, segment.ConditionType{Event: segment.EventPurchase, Operator: segment.OperatorNotWithinDays}},
	}
	var conditions []segment.Condition
	for _, behavior := range behaviors {
		if behavior.position == nil {
			continue
		}
		if len(periods) == 0 {
			return nil, questionPeriod
		}
		period := findPeriodFor(periods, behavior.position)
		condition := segment.Condition{ConditionType: behavior.kind, Days: &period.days}
		condition.Phrases = original.quoteTogether([]int{period.start, period.end}, behavior.position)
		if behavior.kind.SubsequentEvent != "" && withoutPurchase != nil {
			condition.Phrases = append(condition.Phrases, original.quote(withoutPurchase))
		}
		conditions = append(conditions, condition)
	}
	if len(conditions) == 0 && len(periods) > 0 {
		return nil, questionBehavior
	}
	return conditions, ""
}

type briefPeriod struct {
	start int
	end   int
	days  int
}

func findPeriods(brief string) []briefPeriod {
	var periods []briefPeriod
	for _, match := range periodPattern.FindAllStringSubmatchIndex(brief, -1) {
		// Groups 1 and 2 belong to "last 30 days", groups 3 and 4 to "30 gündür".
		count, unit := readGroup(brief, match, 1)+readGroup(brief, match, 3), readGroup(brief, match, 2)+readGroup(brief, match, 4)
		// "Last month" and "last one month" have no digits.
		number := 1
		if count != "" && count != "bir" && count != "one" {
			parsed, err := strconv.Atoi(count)
			if err != nil || parsed > maxPeriodDays {
				// Also prevents an overflow in the multiplication below.
				parsed = maxPeriodDays + 1
			}
			number = parsed
		}
		periods = append(periods, briefPeriod{start: match[0], end: match[1], days: number * unitDays[unit]})
	}
	return periods
}

func readGroup(text string, match []int, group int) string {
	if match[2*group] < 0 {
		return ""
	}
	return text[match[2*group]:match[2*group+1]]
}

// findPeriodFor returns the closest period before the behavior, or the first one after it. periods must not be empty.
func findPeriodFor(periods []briefPeriod, position []int) briefPeriod {
	closest := periods[0]
	for _, period := range periods {
		if period.start < position[1] {
			closest = period
		}
	}
	return closest
}

func isSamePeriod(periods []briefPeriod, first, second []int) bool {
	return len(periods) == 0 || findPeriodFor(periods, first) == findPeriodFor(periods, second)
}

// findOutside returns the first match that is not part of the excluded one: "did not buy" also contains "buy".
func findOutside(matches [][]int, excluded []int) []int {
	for _, match := range matches {
		if excluded == nil || match[1] <= excluded[0] || match[0] >= excluded[1] {
			return match
		}
	}
	return nil
}

func newCityCondition(operator segment.Operator) segment.Condition {
	return segment.Condition{ConditionType: segment.ConditionType{Field: segment.FieldCity, Operator: operator}}
}

func newNeverPurchasedCondition() segment.Condition {
	return segment.Condition{
		ConditionType: segment.ConditionType{Field: segment.FieldPurchaseCount, Operator: segment.OperatorAtMost},
		Value:         new(float64),
	}
}
