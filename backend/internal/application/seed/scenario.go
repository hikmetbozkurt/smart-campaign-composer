package seed

import (
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

const day = 24 * time.Hour

const scenarioCity = "İstanbul"

// CartScenario is a fixed user that proves one case of the abandoned cart rule
// (docs/architecture.md, section 4.1). Every scenario user lives in İstanbul and has both consents.
type CartScenario struct {
	FirstName       string
	Email           string
	IsCartAbandoned bool
	events          []pastEvent
}

type pastEvent struct {
	eventType segment.EventType
	age       time.Duration
}

// CartScenarios lists the scenario users. Events of the same instant are in the order they happened.
func CartScenarios() []CartScenario {
	return []CartScenario{
		{"Yeniden", "cart.after.old.purchase@example.com", true, []pastEvent{
			{segment.EventPurchase, 20 * day}, {segment.EventCartAdded, 5 * day}}},
		{"Alan", "cart.then.purchase@example.com", false, []pastEvent{
			{segment.EventCartAdded, 5 * day}, {segment.EventPurchase, 2 * day}}},
		{"Dönen", "cart.again.after.purchase@example.com", true, []pastEvent{
			{segment.EventCartAdded, 10 * day}, {segment.EventPurchase, 8 * day}, {segment.EventCartAdded, 3 * day}}},
		{"Eski", "cart.too.old@example.com", false, []pastEvent{
			{segment.EventCartAdded, 31 * day}}},
		{"Sepetsiz", "cart.never@example.com", false, nil},
		{"Eşzamanlı", "cart.same.time.purchase.last@example.com", false, []pastEvent{
			{segment.EventCartAdded, 4 * day}, {segment.EventPurchase, 4 * day}}},
		{"Eşzamanlı", "cart.same.time.cart.last@example.com", true, []pastEvent{
			{segment.EventPurchase, 4 * day}, {segment.EventCartAdded, 4 * day}}},
	}
}
