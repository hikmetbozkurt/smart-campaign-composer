package postgres

import (
	"fmt"
	"strings"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

const day = 24 * time.Hour

// queryArguments collects the values of a query. Values never become part of the SQL text.
type queryArguments []any

// add returns the placeholder that stands for value.
func (a *queryArguments) add(value any) string {
	*a = append(*a, value)
	return fmt.Sprintf("$%d", len(*a))
}

// buildSegmentFilter turns a rule into a WHERE expression over "users u".
// The rule describes the past: imported events and registrations that are later than now do not count.
func buildSegmentFilter(rule segment.Rule, now time.Time, arguments *queryArguments) (string, error) {
	if rule.Outcome() == segment.OutcomeAllUsers {
		return "TRUE", nil
	}
	conditions := rule.Conditions()
	if len(conditions) == 0 {
		return "", fmt.Errorf("%w: no conditions", segment.ErrInvalidRule)
	}
	filters := make([]string, len(conditions))
	for i, condition := range conditions {
		filter, err := buildConditionFilter(condition, now, arguments)
		if err != nil {
			return "", err
		}
		filters[i] = "(" + filter + ")"
	}
	return strings.Join(filters, " AND "), nil
}

func buildConditionFilter(condition segment.Condition, now time.Time, arguments *queryArguments) (string, error) {
	switch {
	case condition.Field == segment.FieldCity:
		return buildCityFilter(condition, arguments)
	case condition.Field == segment.FieldPurchaseCount:
		return buildPurchaseTotalFilter("count(*)", condition, now, arguments)
	case condition.Field == segment.FieldTotalSpent:
		return buildPurchaseTotalFilter("coalesce(sum(e.amount), 0)", condition, now, arguments)
	case condition.Field == segment.FieldRegisteredAt:
		return buildRegistrationFilter(condition, now, arguments)
	case condition.Operator == segment.OperatorLatestWithoutSubsequentEvent:
		return buildLatestEventFilter(condition, now, arguments), nil
	case condition.Event != "":
		return buildEventFilter(condition, now, arguments)
	}
	return "", unsupportedCondition(condition)
}

func buildCityFilter(condition segment.Condition, arguments *queryArguments) (string, error) {
	switch condition.Operator {
	case segment.OperatorIn:
		return "u.city = ANY (" + arguments.add(condition.Values) + ")", nil
	case segment.OperatorNotIn:
		return "u.city <> ALL (" + arguments.add(condition.Values) + ")", nil
	}
	return "", unsupportedCondition(condition)
}

// buildPurchaseTotalFilter compares a total over all purchases of a person, however old they are.
// TODO(Admin): make the period adjustable, so that the marketer can give an exact date or a date range.
// Until then the whole history counts.
func buildPurchaseTotalFilter(total string, condition segment.Condition, now time.Time, arguments *queryArguments) (string, error) {
	var comparison string
	switch condition.Operator {
	case segment.OperatorAtLeast:
		comparison = ">="
	case segment.OperatorAtMost:
		comparison = "<="
	default:
		return "", unsupportedCondition(condition)
	}
	return fmt.Sprintf(`(
		SELECT %s FROM user_events e
		WHERE e.user_id = u.id AND e.event_type = %s AND e.occurred_at <= %s) %s %s::numeric`,
		total, arguments.add(segment.EventPurchase), arguments.add(now), comparison, arguments.add(*condition.Value)), nil
}

func buildRegistrationFilter(condition segment.Condition, now time.Time, arguments *queryArguments) (string, error) {
	periodStart := arguments.add(findPeriodStart(condition, now))
	switch condition.Operator {
	case segment.OperatorWithinDays:
		return "u.registered_at BETWEEN " + periodStart + " AND " + arguments.add(now), nil
	case segment.OperatorNotWithinDays:
		return "u.registered_at < " + periodStart, nil
	}
	return "", unsupportedCondition(condition)
}

// buildEventFilter treats "not within" as the exact opposite of "within",
// so it also covers people for whom the event never happened.
func buildEventFilter(condition segment.Condition, now time.Time, arguments *queryArguments) (string, error) {
	filter := fmt.Sprintf(`EXISTS (
		SELECT FROM user_events e
		WHERE e.user_id = u.id AND e.event_type = %s AND e.occurred_at BETWEEN %s AND %s)`,
		arguments.add(condition.Event), arguments.add(findPeriodStart(condition, now)), arguments.add(now))
	switch condition.Operator {
	case segment.OperatorWithinDays:
		return filter, nil
	case segment.OperatorNotWithinDays:
		return "NOT " + filter, nil
	}
	return "", unsupportedCondition(condition)
}

// buildLatestEventFilter looks at the latest event only: an older one that was followed by a
// purchase does not matter. The id decides the order of two events of the same instant.
func buildLatestEventFilter(condition segment.Condition, now time.Time, arguments *queryArguments) string {
	nowPlaceholder := arguments.add(now)
	return fmt.Sprintf(`EXISTS (
		SELECT FROM (
			SELECT e.occurred_at, e.id FROM user_events e
			WHERE e.user_id = u.id AND e.event_type = %s AND e.occurred_at <= %s
			ORDER BY e.occurred_at DESC, e.id DESC LIMIT 1
		) latest
		WHERE latest.occurred_at >= %s AND NOT EXISTS (
			SELECT FROM user_events s
			WHERE s.user_id = u.id AND s.event_type = %s AND s.occurred_at <= %s
			  AND (s.occurred_at, s.id) > (latest.occurred_at, latest.id)))`,
		arguments.add(condition.Event), nowPlaceholder, arguments.add(findPeriodStart(condition, now)),
		arguments.add(condition.SubsequentEvent), nowPlaceholder)
}

func findPeriodStart(condition segment.Condition, now time.Time) time.Time {
	return now.Add(-time.Duration(*condition.Days) * day)
}

func unsupportedCondition(condition segment.Condition) error {
	return fmt.Errorf("%w: no query for %+v", segment.ErrInvalidRule, condition.ConditionType)
}
