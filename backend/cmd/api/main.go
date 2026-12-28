// Command api serves the campaign HTTP API.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/claude"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/httpapi"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/metrics"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/mockllm"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/postgres"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/composer"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/config"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/httpserver"
)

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
	registry := metrics.NewRegistry()
	metrics.RegisterRoutes(mux, registry, logger)
	tracker := postgres.NewTrackingStore(pool)
	metrics.RegisterQueue(registry, tracker, settings.ReadinessTimeout)
	recorder := metrics.NewLLMRecorder(registry)
	model, llmMode, llmModel := chooseModel(settings, recorder, logger)
	httpapi.NewSystemHandler(llmMode, llmModel, logger).RegisterRoutes(mux)
	answers := postgres.NewAnswerStore(pool, settings.LLMAnswerLifetime)
	segmentLimits := composer.GenerationLimits{MaxAttempts: settings.LLMMaxAttempts, Timeout: settings.LLMSegmentTimeout}
	contentLimits := composer.GenerationLimits{MaxAttempts: settings.LLMMaxAttempts, Timeout: settings.LLMContentTimeout}
	service := composer.NewService(postgres.NewCampaignStore(pool, settings.SimilarCampaignPeriod),
		postgres.NewAudienceStore(pool, settings.SimilarCampaignPeriod),
		composer.NewSegmentGenerator(model, answers, segmentLimits, recorder, logger),
		composer.NewContentGenerator(model, answers, contentLimits, recorder, logger), time.Now)
	httpapi.NewCampaignHandler(service, logger).RegisterRoutes(mux)
	httpapi.NewTrackingHandler(tracker, settings.ProgressInterval, ctx.Done(), logger).RegisterRoutes(mux)
	logger.Info("api started", "address", listener.Addr().String(), "llmMode", llmMode, "llmModel", llmModel)
	return httpserver.Serve(ctx, listener, httpapi.AllowOnlyOwnPages(settings.AllowedHosts, logger, mux), settings.ShutdownTimeout, logger)
}

type languageModel interface {
	composer.SegmentModel
	composer.ContentModel
}

// chooseModel decides once, at the start. A failing Claude is reported to the marketer and never replaced
// by the mock: invented texts would look real.
func chooseModel(settings config.Config, recorder claude.UsageRecorder, logger *slog.Logger) (model languageModel, llmMode httpapi.LLMMode, llmModel string) {
	if settings.Claude.APIKey == "" {
		return mockllm.NewModel(settings.MockLLMFragmentDelay), httpapi.LLMModeMock, ""
	}
	return claude.NewModel(claude.Settings(settings.Claude), recorder, logger), httpapi.LLMModeClaude, settings.Claude.Model
}
