// Command mockprovider imitates the SMS and email company that the worker sends to.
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
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/httpapi"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/mockprovider"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/config"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/httpserver"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := start(ctx); err != nil {
		slog.New(slog.NewJSONHandler(os.Stderr, nil)).Error("mock provider stopped", "error", err)
		os.Exit(1)
	}
}

func start(ctx context.Context) error {
	settings, err := config.LoadMockProvider(os.LookupEnv)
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

func serve(ctx context.Context, settings config.MockProviderConfig, logger *slog.Logger, listener net.Listener) error {
	defer listener.Close()
	pool, err := pgxpool.New(ctx, settings.DatabaseURL)
	if err != nil {
		return fmt.Errorf("create database pool: %w", err)
	}
	defer pool.Close()

	handler := mockprovider.NewHandler(mockprovider.NewMessageStore(pool),
		mockprovider.NewRateLimiter(settings.RateLimitPerSecond, time.Now),
		mockprovider.NewFaultSelector(mockprovider.FaultRates(settings.FaultRates), rand.Float64),
		mockprovider.Timing{FaultDelay: settings.FaultDelay, StoreTimeout: settings.StoreTimeout, Now: time.Now, Sleep: time.Sleep},
		logger)
	mux := http.NewServeMux()
	httpapi.NewHealthHandler(pool, settings.ReadinessTimeout, logger).RegisterRoutes(mux)
	handler.RegisterRoutes(mux)
	if settings.HasTestTools {
		handler.RegisterTestRoutes(mux)
	}
	logger.Info("mock provider started", "address", listener.Addr().String(), "hasTestTools", settings.HasTestTools)
	return httpserver.Serve(ctx, listener, mux, settings.ShutdownTimeout, logger)
}
