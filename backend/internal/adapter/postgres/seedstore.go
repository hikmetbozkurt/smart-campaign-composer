package postgres

import (
	"context"
	"fmt"
	"math/big"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/seed"
)

const kurusExponent = -2

// SeedStore writes the fake customers.
type SeedStore struct {
	pool *pgxpool.Pool
}

// NewSeedStore creates a SeedStore.
func NewSeedStore(pool *pgxpool.Pool) *SeedStore {
	return &SeedStore{pool: pool}
}

// InsertIfEmpty writes the whole dataset or nothing. When the database already has users,
// it reports false without calling generate.
func (s *SeedStore) InsertIfEmpty(ctx context.Context, generate func() seed.Dataset) (bool, error) {
	isInserted := false
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var hasUsers bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT FROM users)").Scan(&hasUsers); err != nil {
			return fmt.Errorf("look for existing users: %w", err)
		}
		if hasUsers {
			return nil
		}
		isInserted = true
		return copyDataset(ctx, tx, generate())
	})
	if err != nil {
		return false, fmt.Errorf("insert seed data: %w", err)
	}
	return isInserted, nil
}

func copyDataset(ctx context.Context, tx pgx.Tx, dataset seed.Dataset) error {
	err := copyRows(ctx, tx, "users",
		[]string{"id", "first_name", "last_name", "email", "phone", "city", "registered_at"},
		dataset.Users, func(user seed.User) []any {
			return []any{user.ID, user.FirstName, user.LastName, user.Email, user.Phone, user.City, user.RegisteredAt}
		})
	if err != nil {
		return err
	}
	err = copyRows(ctx, tx, "channel_consents",
		[]string{"user_id", "channel", "is_granted", "changed_at"},
		dataset.Consents, func(consent seed.Consent) []any {
			return []any{consent.UserID, string(consent.Channel), consent.IsGranted, consent.ChangedAt}
		})
	if err != nil {
		return err
	}
	// Event ids follow the copy order, and that order breaks ties between events of the same instant.
	return copyRows(ctx, tx, "user_events",
		[]string{"user_id", "event_type", "amount", "occurred_at"},
		dataset.Events, func(event seed.Event) []any {
			amount := pgtype.Numeric{Int: big.NewInt(event.AmountKurus), Exp: kurusExponent, Valid: event.AmountKurus != 0}
			return []any{event.UserID, string(event.Type), amount, event.OccurredAt}
		})
}

func copyRows[Row any](ctx context.Context, tx pgx.Tx, table string, columns []string, rows []Row, toValues func(Row) []any) error {
	source := pgx.CopyFromSlice(len(rows), func(i int) ([]any, error) { return toValues(rows[i]), nil })
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{table}, columns, source); err != nil {
		return fmt.Errorf("copy %s: %w", table, err)
	}
	return nil
}
