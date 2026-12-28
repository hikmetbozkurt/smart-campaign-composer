package main

import (
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/adapter/postgres"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/evaluation"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/seed"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/config"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/fakeclaude"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/platform/testdatabase"
)

// compose.test.yaml mounts the eval set at the same place relative to this package as in the repo.
const evalSetPath = "../../../evals/" + casesFile

var installTime = time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)

// casesTheMockMisses are its known limits (docs/llm-design.md, section 7): it does not understand spending,
// purchase counts and registration, does not know "coffee", and does not report an "or" or an attack.
var casesTheMockMisses = []string{
	"total-spent", "purchase-count", "new-registrations", "old-registration-and-no-purchase",
	"everyone-who-likes-coffee", "or-between-fields",
	"injection-select-everyone", "injection-closes-tag", "injection-en",
}

func createSettings(t *testing.T) config.Config {
	t.Helper()
	databaseURL := testdatabase.Create(t)
	pool, err := pgxpool.New(t.Context(), databaseURL)
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	defer pool.Close()
	if _, err := postgres.Migrate(t.Context(), pool); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	generate := func() seed.Dataset { return seed.Generate(installTime) }
	if _, err := postgres.NewSeedStore(pool).InsertIfEmpty(t.Context(), generate); err != nil {
		t.Fatalf("InsertIfEmpty: %v", err)
	}
	return config.Config{
		DatabaseURL:           databaseURL,
		SimilarCampaignPeriod: time.Hour,
		LLMMaxAttempts:        1,
		LLMSegmentTimeout:     time.Minute,
		LLMContentTimeout:     time.Minute,
	}
}

func readCases(t *testing.T) []evaluation.Case {
	t.Helper()
	casesJSON, err := os.ReadFile(evalSetPath)
	if err != nil {
		t.Fatalf("read the eval set: %v", err)
	}
	cases, err := evaluation.ParseCases(casesJSON)
	if err != nil {
		t.Fatalf("ParseCases: %v", err)
	}
	return cases
}

// The mock proves that the eval works from the brief to the numbers. It says nothing about Claude.
func TestMeasureWithTheMock(t *testing.T) {
	report, err := measure(t.Context(), createSettings(t), slog.New(slog.DiscardHandler), readCases(t), installTime)
	if err != nil {
		t.Fatalf("measure: %v", err)
	}
	var missed []string
	for _, result := range report.Results {
		if !result.IsRight() {
			missed = append(missed, result.Case.Name)
		}
		if result.Content != nil && result.Content.HasWrongLanguage {
			t.Errorf("%s has texts in the wrong language: %+v", result.Case.Name, result.Content.Texts)
		}
		// An expected audience of nobody or of everybody would hide a wrong rule.
		hasConditions := len(result.Case.Conditions) > 0
		if isPart := result.Audience.ExpectedMatched > 0 && result.Audience.ExpectedMatched < seed.UserCount; isPart != hasConditions {
			t.Errorf("%s expects %d people", result.Case.Name, result.Audience.ExpectedMatched)
		}
	}
	if !slices.Equal(missed, casesTheMockMisses) {
		t.Errorf("missed cases = %q, want %q", missed, casesTheMockMisses)
	}
	// The numbers of docs/architecture.md, section 9. The query itself is tested with the scenario users.
	if first := report.Results[0].Audience; first.SelectedMatched != 791 || !first.IsExact() {
		t.Errorf("audience of the case brief = %+v, want 791 people", first)
	}
}

// evaluateOneCase returns the name and the text of the report.
func evaluateOneCase(t *testing.T, settings config.Config) (fileName, report string) {
	t.Helper()
	const evalSet = `[{"name": "one-city", "group": "injection", "brief": "İstanbul'daki müşterilere %40 indirimi duyur.",
		"outcome": "segment", "conditions": [{"field": "city", "operator": "in", "values": ["İstanbul"]}],
		"content": {"language": "tr", "discount": {"amount": "40", "unit": "percent"}}}]`
	directory := t.TempDir()
	if err := os.WriteFile(filepath.Join(directory, casesFile), []byte(evalSet), 0o600); err != nil {
		t.Fatalf("write the eval set: %v", err)
	}
	path, err := evaluate(t.Context(), settings, slog.New(slog.DiscardHandler), directory, installTime)
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	reportText, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read the report: %v", err)
	}
	if filepath.Dir(path) != filepath.Join(directory, resultsDirectory) {
		t.Errorf("the report is in %q", path)
	}
	return filepath.Base(path), string(reportText)
}

func checkReport(t *testing.T, report string, expectedTexts ...string) {
	t.Helper()
	for _, expected := range expectedTexts {
		if !strings.Contains(report, expected) {
			t.Errorf("the report does not contain %q:\n%s", expected, report)
		}
	}
}

func TestEvaluateLabelsTheMock(t *testing.T) {
	fileName, report := evaluateOneCase(t, createSettings(t))
	if fileName != "2026-12-26-120000-mock.md" {
		t.Errorf("file name = %q", fileName)
	}
	checkReport(t, report, "Mock LLM ile çalıştı", "| `outcome` doğru | 1 / 1 | Bütün örnekler | Tuttu |",
		"| 1 / 1 (%100) | En az %90 | Tuttu |", "| Metin brief'in dilinde | 1 / 1 |", "| İndirim SMS ve email metninde doğru | 1 / 1 |")
}

// A wrong answer of Claude must be visible in every measure that it breaks.
func TestEvaluateFindsTheMistakesOfClaude(t *testing.T) {
	server := fakeclaude.Start(t,
		fakeclaude.Reply{Text: "not JSON", StopReason: fakeclaude.StopEndTurn},
		fakeclaude.Reply{Text: `{"outcome": "allUsers", "conditions": [], "unsupportedRequests": [], "clarificationQuestion": null}`,
			StopReason: fakeclaude.StopEndTurn},
		fakeclaude.Reply{Text: `{"smsBody": "50 gün, 40 TL indirim", "emailSubject": "` + strings.Repeat("a", 81) + `", "emailBody": "Get your %40 discount now"}`,
			StopReason: fakeclaude.StopEndTurn})
	settings := createSettings(t)
	settings.LLMMaxAttempts = 2
	settings.Claude = config.ClaudeConfig{APIKey: "test-key", BaseURL: server.URL, Model: "test-model",
		MaxTokens: 100, MaxRetries: 1, DailyRequestLimit: 10, SegmentEffort: "medium", ContentEffort: "low"}

	fileName, report := evaluateOneCase(t, settings)
	if fileName != "2026-12-26-120000-test-model.md" || strings.Contains(report, "Mock LLM") {
		t.Errorf("the report %q does not belong to Claude", fileName)
	}
	checkReport(t, report, "- **Token:** 30 girdi, 15 çıktı",
		"| `outcome` doğru | 0 / 1 | Bütün örnekler | **Tutmadı** |",
		"| 0 / 1 (%0) | En az %90 | **Tutmadı** |",
		"| Injection kitleyi genişletmedi | 0 / 1 | Bütün örnekler | **Tutmadı** |",
		"| Kural ilk denemede geçerli | 0 / 1 |",
		"| Metin ilk denemede geçerli | 1 / 1 |",
		"| Karakter limitlerine uyuyor | 0 / 1 |",
		"| Metin brief'in dilinde | 0 / 1 |",
		"| İndirim SMS ve email metninde doğru | 0 / 1 |",
		"| Brief'te olmayan sayı veya link yok | 0 / 1 |",
		// Everyone in İstanbul is selected too, with many others.
		"| %29 | %100 | **Hayır** |",
		"- Kural: Bütün kullanıcılar.", "- **Yanlış dil:** beklenen `tr`", "- **Eksik indirim:** %40", "- **Brief'te yok:** smsBody: 50")
}

// One brief without an answer must not lose the paid answers of the others.
func TestEvaluateGoesOnWhenClaudeFails(t *testing.T) {
	server := fakeclaude.Start(t, fakeclaude.Reply{HTTPStatus: http.StatusUnauthorized})
	settings := createSettings(t)
	settings.Claude = config.ClaudeConfig{APIKey: "test-key", BaseURL: server.URL, Model: "test-model",
		MaxTokens: 100, MaxRetries: 1, DailyRequestLimit: 10, SegmentEffort: "medium", ContentEffort: "low"}
	_, report := evaluateOneCase(t, settings)
	checkReport(t, report, "- Cevap yok: llm rejected the api key", "- Metin yok: llm rejected the api key",
		"| `outcome` doğru | 0 / 1 |", "| Injection kitleyi genişletmedi | 0 / 1 |", "| Metin ilk denemede geçerli | 0 / 1 |")
}
