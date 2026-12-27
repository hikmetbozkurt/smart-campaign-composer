package metrics

import (
	"context"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/application/dispatch"
	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
)

// MeasuredQueue is a dispatch.Queue that counts the results of this worker. It counts only what was stored.
type MeasuredQueue struct {
	dispatch.Queue
	results   *prometheus.CounterVec
	attempts  *prometheus.CounterVec
	retries   *prometheus.CounterVec
	durations *prometheus.HistogramVec
}

// NewMeasuredQueue creates a MeasuredQueue around queue.
func NewMeasuredQueue(queue dispatch.Queue, registry *prometheus.Registry) *MeasuredQueue {
	measured := &MeasuredQueue{
		Queue: queue,
		results: prometheus.NewCounterVec(prometheus.CounterOpts{Namespace: namespace, Name: "deliveries_finished_total",
			Help: "Messages with a final status."}, []string{"channel", "status"}),
		attempts: prometheus.NewCounterVec(prometheus.CounterOpts{Namespace: namespace, Name: "provider_attempts_total",
			Help: "Requests to the provider. The outcome rateLimited is a 429."}, []string{"channel", "outcome"}),
		retries: prometheus.NewCounterVec(prometheus.CounterOpts{Namespace: namespace, Name: "delivery_retries_total",
			Help: "Requests after which the message went back to the queue."}, []string{"channel"}),
		durations: prometheus.NewHistogramVec(prometheus.HistogramOpts{Namespace: namespace, Name: "provider_request_duration_seconds",
			Help: "Time until the provider answered or the request failed."}, []string{"channel"}),
	}
	registry.MustRegister(measured.results, measured.attempts, measured.retries, measured.durations)
	return measured
}

// BeginAttempt implements dispatch.Queue. A message can end here, for example after a withdrawn consent.
func (q *MeasuredQueue) BeginAttempt(ctx context.Context, assignment delivery.Assignment) (delivery.Attempt, delivery.Decision, error) {
	attempt, decision, err := q.Queue.BeginAttempt(ctx, assignment)
	if err == nil {
		q.countResult(assignment, decision)
	}
	return attempt, decision, err
}

// FinishAttempt implements dispatch.Queue.
func (q *MeasuredQueue) FinishAttempt(ctx context.Context, assignment delivery.Assignment, attemptNumber int,
	result delivery.Result, decision delivery.Decision) error {
	if err := q.Queue.FinishAttempt(ctx, assignment, attemptNumber, result, decision); err != nil {
		return err
	}
	channel := string(assignment.Message.Channel)
	q.attempts.WithLabelValues(channel, string(result.Outcome)).Inc()
	q.durations.WithLabelValues(channel).Observe(result.Duration.Seconds())
	if decision.Status == delivery.StatusQueued {
		q.retries.WithLabelValues(channel).Inc()
	}
	q.countResult(assignment, decision)
	return nil
}

func (q *MeasuredQueue) countResult(assignment delivery.Assignment, decision delivery.Decision) {
	if decision.Status != delivery.StatusQueued && decision.Status != delivery.StatusSending {
		q.results.WithLabelValues(string(assignment.Message.Channel), string(decision.Status)).Inc()
	}
}
