// Command eval measures the LLM with the briefs of the eval set and writes a report.
// It needs a database of its own with fresh seed data: it adds a campaign for every brief.
package main

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/claude"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/mockllm"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/postgres"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/composer"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/evaluation"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/config"
)

const (
	casesFile        = "briefs.json"
	resultsDirectory = "results"
	mockName         = "mock"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := start(ctx, logger); err != nil {
		logger.Error("eval stopped", "error", err)
		os.Exit(1)
	}
}

func start(ctx context.Context, logger *slog.Logger) error {
	if len(os.Args) != 2 {
		return errors.New("usage: eval <directory of the eval set>")
	}
	settings, err := config.Load(os.LookupEnv)
	if err != nil {
		return err
	}
	reportPath, err := evaluate(ctx, settings, logger, os.Args[1], time.Now())
	if err != nil {
		return err
	}
	logger.Info("eval report is written", "path", reportPath)
	return nil
}

// evaluate runs every case of evalDirectory and returns the path of the report.
func evaluate(ctx context.Context, settings config.Config, logger *slog.Logger, evalDirectory string, now time.Time) (string, error) {
	casesJSON, err := os.ReadFile(filepath.Join(evalDirectory, casesFile))
	if err != nil {
		return "", fmt.Errorf("open eval cases: %w", err)
	}
	cases, err := evaluation.ParseCases(casesJSON)
	if err != nil {
		return "", err
	}
	report, err := measure(ctx, settings, logger, cases, now)
	if err != nil {
		return "", err
	}
	return saveReport(report, filepath.Join(evalDirectory, resultsDirectory))
}

func measure(ctx context.Context, settings config.Config, logger *slog.Logger, cases []evaluation.Case, now time.Time) (evaluation.Report, error) {
	pool, err := pgxpool.New(ctx, settings.DatabaseURL)
	if err != nil {
		return evaluation.Report{}, fmt.Errorf("create database pool: %w", err)
	}
	defer pool.Close()

	recorder := &evaluation.Recorder{}
	report := evaluation.Report{RunAt: now}
	var model interface {
		composer.SegmentModel
		composer.ContentModel
	} = mockllm.NewModel(0)
	if settings.Claude.APIKey != "" {
		model = claude.NewModel(claude.Settings(settings.Claude), recorder, logger)
		report.Model = settings.Claude.Model
		report.SegmentEffort, report.ContentEffort = settings.Claude.SegmentEffort, settings.Claude.ContentEffort
	}
	audiences := postgres.NewAudienceStore(pool, settings.SimilarCampaignPeriod)
	segmentLimits := composer.GenerationLimits{MaxAttempts: settings.LLMMaxAttempts, Timeout: settings.LLMSegmentTimeout}
	contentLimits := composer.GenerationLimits{MaxAttempts: settings.LLMMaxAttempts, Timeout: settings.LLMContentTimeout}
	service := composer.NewService(postgres.NewCampaignStore(pool, settings.SimilarCampaignPeriod), audiences,
		composer.NewSegmentGenerator(model, evaluation.NoAnswers{}, segmentLimits, recorder, logger),
		composer.NewContentGenerator(model, evaluation.NoAnswers{}, contentLimits, recorder, logger),
		func() time.Time { return now })
	if report.Results, err = evaluation.NewEvaluator(service, audiences, recorder, now).Run(ctx, cases); err != nil {
		return evaluation.Report{}, err
	}
	report.Summary = evaluation.Summarize(report.Results, recorder)
	return report, nil
}

// saveReport never replaces an older report: a run with Claude is paid.
func saveReport(report evaluation.Report, directory string) (string, error) {
	var text bytes.Buffer
	if err := report.Write(&text); err != nil {
		return "", err
	}
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return "", fmt.Errorf("create results directory: %w", err)
	}
	fileName := fmt.Sprintf("%s-%s.md", report.RunAt.Format("2006-01-02-150405"), cmp.Or(report.Model, mockName))
	path := filepath.Join(directory, fileName)
	if err := os.WriteFile(path, text.Bytes(), 0o644); err != nil {
		return "", fmt.Errorf("save eval report: %w", err)
	}
	return path, nil
}
