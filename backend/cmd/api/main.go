// Command api serves the campaign HTTP API.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/httpapi"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/mockllm"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/postgres"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/composer"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/config"
)

const readHeaderTimeout = 5 * time.Second

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := start(ctx); err != nil {
		slog.New(slog.NewJSONHandler(os.Stderr, nil)).Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func start(ctx context.Context) error {
	settings, err := config.Load(os.LookupEnv)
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

// serve answers requests until ctx is cancelled, then lets running requests finish.
func serve(ctx context.Context, settings config.Config, logger *slog.Logger, listener net.Listener) error {
	defer listener.Close()
	// The pool connects lazily: the api starts without the database and reports it on /readyz.
	pool, err := pgxpool.New(ctx, settings.DatabaseURL)
	if err != nil {
		return fmt.Errorf("create database pool: %w", err)
	}
	defer pool.Close()

	mux := http.NewServeMux()
	httpapi.NewHealthHandler(pool, settings.ReadinessTimeout, logger).RegisterRoutes(mux)
	model := mockllm.NewModel(settings.MockLLMFragmentDelay)
	service := composer.NewService(postgres.NewCampaignStore(pool), postgres.NewAudienceStore(pool),
		composer.NewSegmentGenerator(model, settings.LLMMaxAttempts, logger),
		composer.NewContentGenerator(model, settings.LLMMaxAttempts, logger), time.Now)
	httpapi.NewCampaignHandler(service, logger).RegisterRoutes(mux)
	server := &http.Server{Handler: mux, ReadHeaderTimeout: readHeaderTimeout}

	serveResult := make(chan error, 1)
	go func() { serveResult <- server.Serve(listener) }()
	logger.Info("api started", "address", listener.Addr().String())

	select {
	case err := <-serveResult:
		return fmt.Errorf("serve http: %w", err)
	case <-ctx.Done():
	}

	logger.Info("api is shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), settings.ShutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shut down http server: %w", err)
	}
	if err := <-serveResult; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve http: %w", err)
	}
	return nil
}
