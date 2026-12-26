package seed

import (
	"reflect"
	"regexp"
	"testing"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/segment"
)

var installTime = time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)

func TestGenerateIsRepeatable(t *testing.T) {
	if !reflect.DeepEqual(Generate(installTime), Generate(installTime)) {
		t.Error("two datasets for the same time differ")
	}
}

func TestGenerateOnlyShiftsDatesWithInstallTime(t *testing.T) {
	const delay = 100 * day
	original, shifted := Generate(installTime), Generate(installTime.Add(delay))
	for i := range shifted.Users {
		shifted.Users[i].RegisteredAt = shifted.Users[i].RegisteredAt.Add(-delay)
	}
	for i := range shifted.Consents {
		shifted.Consents[i].ChangedAt = shifted.Consents[i].ChangedAt.Add(-delay)
	}
	for i := range shifted.Events {
		shifted.Events[i].OccurredAt = shifted.Events[i].OccurredAt.Add(-delay)
	}
	if !reflect.DeepEqual(original, shifted) {
		t.Error("install time changed more than the dates")
	}
}

func TestGenerateCreatesConsistentCustomers(t *testing.T) {
	dataset := Generate(installTime)
	if len(dataset.Users) != UserCount {
		t.Fatalf("users = %d, want %d", len(dataset.Users), UserCount)
	}
	validEmail := regexp.MustCompile(`^[a-z0-9.]+@example\.com$`)
	registeredAt := make(map[int64]time.Time, UserCount)
	for _, user := range dataset.Users {
		registeredAt[user.ID] = user.RegisteredAt
		if !validEmail.MatchString(user.Email) {
			t.Errorf("user %d has an invalid email: %s", user.ID, user.Email)
		}
	}
	for i, event := range dataset.Events {
		if event.OccurredAt.Before(registeredAt[event.UserID]) || event.OccurredAt.After(installTime) {
			t.Fatalf("event %d is outside the life of its account: %+v", i, event)
		}
		if i > 0 && event.OccurredAt.Before(dataset.Events[i-1].OccurredAt) {
			t.Fatalf("event %d is not in time order", i)
		}
		if (event.Type == segment.EventPurchase) != (event.AmountKurus > 0) {
			t.Fatalf("event %d has a wrong amount: %+v", i, event)
		}
	}
}
