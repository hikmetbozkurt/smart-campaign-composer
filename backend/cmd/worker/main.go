// Command worker sends the approved messages from the queue to the provider.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/httpapi"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/metrics"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/postgres"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/provider"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/dispatch"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/config"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/httpserver"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := start(ctx); err != nil {
		slog.New(slog.NewJSONHandler(os.Stderr, nil)).Error("worker stopped", "error", err)
		os.Exit(1)
	}
}

func start(ctx context.Context) error {
	settings, err := config.LoadWorker(os.LookupEnv)
	if err != nil {
		return err
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: settings.LogLevel}))
	listener, err := net.Listen("tcp", settings.HTTPAddress)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", settings.HTTPAddress, err)
	}
	return serve(ctx, settings, logger, listener)
}

// serve sends messages until ctx is cancelled, then finishes the requests that have begun.
func serve(ctx context.Context, settings config.WorkerConfig, logger *slog.Logger, listener net.Listener) error {
	defer listener.Close()
	pool, err := pgxpool.New(ctx, settings.DatabaseURL)
	if err != nil {
		return fmt.Errorf("create database pool: %w", err)
	}
	defer pool.Close()

	registry := metrics.NewRegistry()
	retry := delivery.RetryPolicy(settings.Retry)
	store := postgres.NewDeliveryStore(pool, postgres.DeliverySettings{
		LeaseDuration: settings.LeaseDuration,
		SlotInterval:  time.Second / time.Duration(settings.SendRatePerSecond),
		SlotTolerance: settings.SlotTolerance,
		Retry:         retry,
	})
	dispatcher := dispatch.NewDispatcher(metrics.NewMeasuredQueue(store, registry), provider.NewClient(settings.ProviderURL, settings.ProviderTimeout, logger),
		dispatch.Settings{
			Channels:          []delivery.Channel{delivery.ChannelSMS, delivery.ChannelEmail},
			BatchSize:         settings.ClaimBatchSize,
			PollInterval:      settings.PollInterval,
			StoreTimeout:      settings.StoreTimeout,
			FinalCheckTimeout: settings.FinalCheckTimeout,
			Retry:             retry,
		}, rand.Float64, logger)
	mux := http.NewServeMux()
	httpapi.NewHealthHandler(pool, settings.ReadinessTimeout, logger).RegisterRoutes(mux)
	metrics.RegisterRoutes(mux, registry, logger)

	// A failing health server stops the sending too, otherwise the process would wait forever.
	ctx, stop := context.WithCancel(ctx)
	var sending sync.WaitGroup
	defer sending.Wait()
	defer stop()
	sending.Go(func() { dispatcher.Run(ctx) })
	logger.Info("worker started", "address", listener.Addr().String(), "sendRatePerSecond", settings.SendRatePerSecond)
	return httpserver.Serve(ctx, listener, mux, settings.ShutdownTimeout, logger)
}
