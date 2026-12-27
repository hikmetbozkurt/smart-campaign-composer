package evaluation

import (
	_ "embed"
	"fmt"
	"io"
	"strings"
	"text/template"
	"time"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/content"
)

//go:embed report.md.tmpl
var reportText string

var reportTemplate = template.Must(template.New("report").Funcs(template.FuncMap{
	"percent": formatPercent,
	"join":    func(values []string) string { return strings.Join(values, ", ") },
	"warning": func(warning content.Warning) string {
		return fmt.Sprintf("%s: %s", warning.Field, strings.Join(warning.Values, ", "))
	},
}).Parse(reportText))

// Report is everything that evals/results keeps of one run.
type Report struct {
	RunAt time.Time
	// Model is empty for the mock LLM.
	Model         string
	SegmentEffort string
	ContentEffort string
	Summary       Summary
	Results       []Result
}

// Write writes the report as Markdown.
func (r Report) Write(writer io.Writer) error {
	if err := reportTemplate.Execute(writer, r); err != nil {
		return fmt.Errorf("write eval report: %w", err)
	}
	return nil
}

// formatPercent rounds down, so that only a complete share reads as 100.
func formatPercent(share Share) string {
	if share.Total == 0 {
		return "-"
	}
	return fmt.Sprintf("%%%d", 100*share.Part/share.Total)
}
