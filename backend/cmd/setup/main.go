// Command setup prepares the database: it applies the migrations, adds the seed data and exits.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/postgres"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/seed"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/config"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := start(ctx); err != nil {
		slog.New(slog.NewJSONHandler(os.Stderr, nil)).Error("setup failed", "error", err)
		os.Exit(1)
	}
}

func start(ctx context.Context) error {
	settings, err := config.LoadSetup(os.LookupEnv)
	if err != nil {
		return err
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: settings.LogLevel}))
	ctx, cancel := context.WithTimeout(ctx, settings.Timeout)
	defer cancel()
	return prepareDatabase(ctx, settings.DatabaseURL, logger, time.Now())
}

// prepareDatabase is safe to run again: it only adds what is missing.
func prepareDatabase(ctx context.Context, databaseURL string, logger *slog.Logger, now time.Time) error {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return fmt.Errorf("create database pool: %w", err)
	}
	defer pool.Close()

	appliedCount, err := postgres.Migrate(ctx, pool)
	if err != nil {
		return err
	}
	logger.Info("migrations are up to date", "applied", appliedCount)

	generate := func() seed.Dataset { return seed.Generate(now) }
	isInserted, err := postgres.NewSeedStore(pool).InsertIfEmpty(ctx, generate)
	if err != nil {
		return err
	}
	logger.Info("seed data is ready", "inserted", isInserted)
	return nil
}
