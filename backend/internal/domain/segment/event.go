// Package segment holds the rules that select the audience of a campaign.
package segment

// EventType is a kind of shopping event. Values match the database and the API.
type EventType string

const (
	EventCartAdded EventType = "cartAdded"
	EventPurchase  EventType = "purchase"
)
