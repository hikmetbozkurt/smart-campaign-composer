// Package seed creates the fake customers that the application starts with.
package seed

import (
	"cmp"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

// UserCount is the number of users in a dataset, scenario users included.
const UserCount = 5000

const (
	// Fixed, so that every installation gets the same people.
	randomSeed = 20261225

	smsConsentRate    = 0.75
	emailConsentRate  = 0.85
	purchaseRate      = 0.5
	maxShoppingVisits = 6
	maxAccountAgeDays = 720
	maxHoursToBuy     = 48
	minPurchaseKurus  = 5_000
	maxPurchaseKurus  = 500_000
)

// Dataset is a complete set of fake customers.
type Dataset struct {
	Users    []User
	Consents []Consent
	// Events are in the order they happened.
	Events []Event
}

// User is a fake customer.
type User struct {
	ID           int64
	FirstName    string
	LastName     string
	Email        string
	Phone        string
	City         string
	RegisteredAt time.Time
}

// Consent is the permission of a user for one channel.
type Consent struct {
	UserID    int64
	Channel   delivery.Channel
	IsGranted bool
	ChangedAt time.Time
}

// Event is one shopping event of a user.
type Event struct {
	UserID int64
	Type   segment.EventType
	// AmountKurus is zero unless Type is a purchase.
	AmountKurus int64
	OccurredAt  time.Time
}

// Generate creates the same dataset for the same now. A different now only shifts the dates.
func Generate(now time.Time) Dataset {
	generator := generator{now: now, random: rand.New(rand.NewPCG(randomSeed, 0))}
	for _, scenario := range CartScenarios() {
		generator.addScenarioUser(scenario)
	}
	for len(generator.dataset.Users) < UserCount {
		generator.addRandomUser()
	}
	// Stable: events of the same instant keep the order their scenario defines.
	slices.SortStableFunc(generator.dataset.Events, func(a, b Event) int { return a.OccurredAt.Compare(b.OccurredAt) })
	return generator.dataset
}

type generator struct {
	now     time.Time
	random  *rand.Rand
	dataset Dataset
}

func (g *generator) addScenarioUser(scenario CartScenario) {
	registeredAt := g.now.Add(-maxAccountAgeDays * day)
	userID := g.addUser(scenario.FirstName, scenario.LastName, scenario.Email, scenarioCity, registeredAt)
	g.addConsents(userID, registeredAt, true, true)
	for _, event := range scenario.events {
		g.addEvent(userID, event.eventType, g.now.Add(-event.age))
	}
}

func (g *generator) addRandomUser() {
	accountAge := g.randomDuration(day, maxAccountAgeDays*day)
	registeredAt := g.now.Add(-accountAge)
	userID := g.addUser(g.pick(firstNames), g.pick(lastNames), "", g.pick(cities), registeredAt)
	g.addConsents(userID, registeredAt, g.random.Float64() < smsConsentRate, g.random.Float64() < emailConsentRate)

	for range g.random.IntN(maxShoppingVisits + 1) {
		// Cubed, so that most visits are recent and the example brief finds enough people to watch live.
		ageShare := g.random.Float64()
		cartAge := time.Duration(float64(accountAge) * ageShare * ageShare * ageShare)
		g.addEvent(userID, segment.EventCartAdded, g.now.Add(-cartAge))
		purchaseAge := cartAge - g.randomDuration(time.Minute, maxHoursToBuy*time.Hour)
		if g.random.Float64() < purchaseRate && purchaseAge >= 0 {
			g.addEvent(userID, segment.EventPurchase, g.now.Add(-purchaseAge))
		}
	}
}

// addUser returns the id of the new user. An empty email is built from the name.
func (g *generator) addUser(firstName, lastName, email, city string, registeredAt time.Time) int64 {
	userID := int64(len(g.dataset.Users) + 1)
	g.dataset.Users = append(g.dataset.Users, User{
		ID:           userID,
		FirstName:    firstName,
		LastName:     lastName,
		Email:        cmp.Or(email, buildEmail(firstName, lastName, userID)),
		Phone:        fmt.Sprintf("+90500%07d", userID),
		City:         city,
		RegisteredAt: registeredAt,
	})
	return userID
}

func (g *generator) addConsents(userID int64, changedAt time.Time, hasSMSConsent, hasEmailConsent bool) {
	g.dataset.Consents = append(g.dataset.Consents,
		Consent{userID, delivery.ChannelSMS, hasSMSConsent, changedAt},
		Consent{userID, delivery.ChannelEmail, hasEmailConsent, changedAt},
	)
}

func (g *generator) addEvent(userID int64, eventType segment.EventType, occurredAt time.Time) {
	event := Event{UserID: userID, Type: eventType, OccurredAt: occurredAt}
	if eventType == segment.EventPurchase {
		event.AmountKurus = minPurchaseKurus + g.random.Int64N(maxPurchaseKurus-minPurchaseKurus)
	}
	g.dataset.Events = append(g.dataset.Events, event)
}

func (g *generator) pick(values []string) string {
	return values[g.random.IntN(len(values))]
}

// randomDuration returns a duration in [shortest, longest).
func (g *generator) randomDuration(shortest, longest time.Duration) time.Duration {
	return shortest + time.Duration(g.random.Int64N(int64(longest-shortest)))
}

var turkishToASCII = strings.NewReplacer(
	"ç", "c", "ğ", "g", "ı", "i", "ö", "o", "ş", "s", "ü", "u",
	"Ç", "c", "Ğ", "g", "İ", "i", "Ö", "o", "Ş", "s", "Ü", "u", " ", ".",
)

// buildEmail uses example.com: that domain is reserved, so nobody real owns the address.
func buildEmail(firstName, lastName string, userID int64) string {
	name := strings.ToLower(turkishToASCII.Replace(firstName + "." + lastName))
	return fmt.Sprintf("%s.%d@example.com", name, userID)
}
