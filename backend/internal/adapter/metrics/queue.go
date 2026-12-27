package metrics

import (
	"context"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/hikmetbozkurt/smart-campaign-composer/backend/internal/domain/delivery"
)

// QueueMeter reads the state of the whole queue.
type QueueMeter interface {
	MeasureQueue(ctx context.Context) ([]delivery.QueueSize, error)
}

// queueCollector asks the database only when Prometheus asks. Only one process may have it: all workers share the queue.
type queueCollector struct {
	meter      QueueMeter
	timeout    time.Duration
	waiting    *prometheus.Desc
	oldestWait *prometheus.Desc
}

// RegisterQueue adds the length of the queue and its oldest wait to registry.
func RegisterQueue(registry *prometheus.Registry, meter QueueMeter, timeout time.Duration) {
	registry.MustRegister(&queueCollector{
		meter: meter, timeout: timeout,
		waiting:    prometheus.NewDesc(namespace+"_queue_waiting", "Messages in the queue.", []string{"channel"}, nil),
		oldestWait: prometheus.NewDesc(namespace+"_queue_oldest_wait_seconds", "How long the oldest due message has waited.", []string{"channel"}, nil),
	})
}

// Describe implements prometheus.Collector.
func (c *queueCollector) Describe(descriptions chan<- *prometheus.Desc) {
	descriptions <- c.waiting
	descriptions <- c.oldestWait
}

// Collect implements prometheus.Collector.
func (c *queueCollector) Collect(measured chan<- prometheus.Metric) {
	ctx, cancel := context.WithTimeout(context.Background(), c.timeout)
	defer cancel()
	sizes, err := c.meter.MeasureQueue(ctx)
	if err != nil {
		measured <- prometheus.NewInvalidMetric(c.waiting, err)
		return
	}
	for _, size := range sizes {
		channel := string(size.Channel)
		measured <- prometheus.MustNewConstMetric(c.waiting, prometheus.GaugeValue, float64(size.Waiting), channel)
		measured <- prometheus.MustNewConstMetric(c.oldestWait, prometheus.GaugeValue, size.OldestWait.Seconds(), channel)
	}
}
