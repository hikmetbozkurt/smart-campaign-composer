package postgres

import (
	"testing"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/seed"
)

func TestInsertIfEmptyGeneratesOnlyForAnEmptyDatabase(t *testing.T) {
	store := NewSeedStore(createMigratedPool(t))
	user := seed.User{ID: 1, FirstName: "Ayşe", LastName: "Test", RegisteredAt: time.Now()}
	unknownUserID := user.ID + 1
	generateCount := 0
	insert := func(dataset seed.Dataset) (bool, error) {
		return store.InsertIfEmpty(t.Context(), func() seed.Dataset {
			generateCount++
			return dataset
		})
	}

	brokenDataset := seed.Dataset{Users: []seed.User{user}, Consents: []seed.Consent{{UserID: unknownUserID, Channel: "sms"}}}
	if _, err := insert(brokenDataset); err == nil {
		t.Fatal("a broken dataset was accepted")
	}
	// True only if the failed insert above left no users behind.
	if isInserted, err := insert(seed.Dataset{Users: []seed.User{user}}); err != nil || !isInserted {
		t.Fatalf("insert into an empty database = %t, %v", isInserted, err)
	}
	if isInserted, err := insert(seed.Dataset{}); err != nil || isInserted {
		t.Fatalf("insert into a filled database = %t, %v", isInserted, err)
	}
	if generateCount != 2 {
		t.Errorf("dataset was generated %d times, want 2", generateCount)
	}
}
