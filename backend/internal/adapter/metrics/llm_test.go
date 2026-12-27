package metrics

import (
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestLLMRecorderAddsUp(t *testing.T) {
	registry := prometheus.NewRegistry()
	recorder := NewLLMRecorder(registry)
	recorder.RecordAnswer("segment", time.Second, 100, 20)
	recorder.RecordAnswer("segment", time.Second, 50, 5)
	recorder.RecordFailure("content", time.Second)
	recorder.RecordInvalidAnswer("content")

	const expected = `
# HELP composer_llm_invalid_answers_total Answers of the LLM that the validation refused.
# TYPE composer_llm_invalid_answers_total counter
composer_llm_invalid_answers_total{call="content"} 1
# HELP composer_llm_tokens_total Tokens that Claude charged.
# TYPE composer_llm_tokens_total counter
composer_llm_tokens_total{call="segment",direction="input"} 150
composer_llm_tokens_total{call="segment",direction="output"} 25
`
	err := testutil.GatherAndCompare(registry, strings.NewReader(expected), "composer_llm_tokens_total", "composer_llm_invalid_answers_total")
	if err != nil {
		t.Error(err)
	}
	if count := testutil.CollectAndCount(recorder.durations); count != 2 {
		t.Errorf("duration series = %d, want one for the answers and one for the failure", count)
	}
}
