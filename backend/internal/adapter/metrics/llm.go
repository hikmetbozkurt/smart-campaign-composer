package metrics

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// LLMRecorder measures the requests to Claude and the answers that were refused.
type LLMRecorder struct {
	durations      *prometheus.HistogramVec
	tokens         *prometheus.CounterVec
	invalidAnswers *prometheus.CounterVec
}

// NewLLMRecorder creates an LLMRecorder. The label "call" is segment or content.
func NewLLMRecorder(registry *prometheus.Registry) *LLMRecorder {
	recorder := &LLMRecorder{
		durations: prometheus.NewHistogramVec(prometheus.HistogramOpts{Namespace: namespace, Name: "llm_request_duration_seconds",
			Help: "Time until the whole answer of Claude, with the retries of its client.", Buckets: []float64{0.5, 1, 2, 5, 10, 20, 30, 60, 120},
		}, []string{"call", "result"}),
		tokens: prometheus.NewCounterVec(prometheus.CounterOpts{Namespace: namespace, Name: "llm_tokens_total",
			Help: "Tokens that Claude charged."}, []string{"call", "direction"}),
		invalidAnswers: prometheus.NewCounterVec(prometheus.CounterOpts{Namespace: namespace, Name: "llm_invalid_answers_total",
			Help: "Answers of the LLM that the validation refused."}, []string{"call"}),
	}
	registry.MustRegister(recorder.durations, recorder.tokens, recorder.invalidAnswers)
	return recorder
}

// RecordAnswer implements claude.UsageRecorder.
func (r *LLMRecorder) RecordAnswer(call string, duration time.Duration, inputTokens, outputTokens int64) {
	r.durations.WithLabelValues(call, "answered").Observe(duration.Seconds())
	r.tokens.WithLabelValues(call, "input").Add(float64(inputTokens))
	r.tokens.WithLabelValues(call, "output").Add(float64(outputTokens))
}

// RecordFailure implements claude.UsageRecorder.
func (r *LLMRecorder) RecordFailure(call string, duration time.Duration) {
	r.durations.WithLabelValues(call, "failed").Observe(duration.Seconds())
}

// RecordInvalidAnswer implements composer.AnswerRecorder.
func (r *LLMRecorder) RecordInvalidAnswer(call string) {
	r.invalidAnswers.WithLabelValues(call).Inc()
}
