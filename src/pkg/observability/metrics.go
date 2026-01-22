package observability

import (
	"sync"
	"time"
)

// MetricsRegistry holds all metrics and provides thread-safe operations
type MetricsRegistry struct {
	mu     sync.RWMutex
	counters   map[string]*Counter
	gauges     map[string]*Gauge
	histograms map[string]*Histogram
}

// NewMetricsRegistry creates a new metrics registry
func NewMetricsRegistry() *MetricsRegistry {
	return &MetricsRegistry{
		counters:   make(map[string]*Counter),
		gauges:     make(map[string]*Gauge),
		histograms: make(map[string]*Histogram),
	}
}

// Counter is a monotonically increasing counter
type Counter struct {
	mu    sync.Mutex
	name  string
	value uint64
	tags  map[string]string
}

// NewCounter creates a new counter
func (r *MetricsRegistry) NewCounter(name string, tags map[string]string) *Counter {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.counters[name]; !exists {
		r.counters[name] = &Counter{
			name: name,
			tags: tags,
		}
	}
	return r.counters[name]
}

// Inc increments the counter by 1
func (c *Counter) Inc() {
	c.Add(1)
}

// Add adds the given value to the counter
func (c *Counter) Add(delta uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value += delta
}

// Get returns the current counter value
func (c *Counter) Get() uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

// GetName returns the counter name
func (c *Counter) GetName() string {
	return c.name
}

// GetTags returns the counter tags
func (c *Counter) GetTags() map[string]string {
	return c.tags
}

// Gauge is a metric that can go up or down
type Gauge struct {
	mu    sync.RWMutex
	name  string
	value float64
	tags  map[string]string
}

// NewGauge creates a new gauge
func (r *MetricsRegistry) NewGauge(name string, tags map[string]string) *Gauge {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.gauges[name]; !exists {
		r.gauges[name] = &Gauge{
			name: name,
			tags: tags,
		}
	}
	return r.gauges[name]
}

// Set sets the gauge value
func (g *Gauge) Set(value float64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.value = value
}

// Inc increments the gauge by 1
func (g *Gauge) Inc() {
	g.Add(1)
}

// Dec decrements the gauge by 1
func (g *Gauge) Dec() {
	g.Add(-1)
}

// Add adds the given value to the gauge
func (g *Gauge) Add(delta float64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.value += delta
}

// Get returns the current gauge value
func (g *Gauge) Get() float64 {
	g.mu.RLock()
	defer g.mu.RUnlock()
	return g.value
}

// GetName returns the gauge name
func (g *Gauge) GetName() string {
	return g.name
}

// GetTags returns the gauge tags
func (g *Gauge) GetTags() map[string]string {
	return g.tags
}

// Histogram tracks distributions of values
type Histogram struct {
	mu         sync.Mutex
	name       string
	tags       map[string]string
	observations []float64
	sum        float64
	count      uint64
}

// NewHistogram creates a new histogram
func (r *MetricsRegistry) NewHistogram(name string, tags map[string]string) *Histogram {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.histograms[name]; !exists {
		r.histograms[name] = &Histogram{
			name: name,
			tags: tags,
			observations: make([]float64, 0, 1000),
		}
	}
	return r.histograms[name]
}

// Observe records a value
func (h *Histogram) Observe(value float64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.observations = append(h.observations, value)
	h.sum += value
	h.count++
}

// GetCount returns the number of observations
func (h *Histogram) GetCount() uint64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.count
}

// GetSum returns the sum of all observations
func (h *Histogram) GetSum() float64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.sum
}

// GetAverage returns the average of all observations
func (h *Histogram) GetAverage() float64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.count == 0 {
		return 0
	}
	return h.sum / float64(h.count)
}

// GetName returns the histogram name
func (h *Histogram) GetName() string {
	return h.name
}

// GetTags returns the histogram tags
func (h *Histogram) GetTags() map[string]string {
	return h.tags
}

// GetSnapshot returns a snapshot of the histogram data
func (h *Histogram) GetSnapshot() HistogramSnapshot {
	h.mu.Lock()
	defer h.mu.Unlock()

	// Calculate percentiles on the sorted observations
	sorted := make([]float64, len(h.observations))
	copy(sorted, h.observations)

	return HistogramSnapshot{
		Name:  h.name,
		Tags:  h.tags,
		Count: h.count,
		Sum:   h.sum,
		Avg:   h.GetAverage(),
	}
}

// HistogramSnapshot represents a point-in-time view of a histogram
type HistogramSnapshot struct {
	Name  string
	Tags  map[string]string
	Count uint64
	Sum   float64
	Avg   float64
	P50   float64
	P95   float64
	P99   float64
}

// OperationTimer tracks the duration of an operation
type OperationTimer struct {
	registry *MetricsRegistry
	histogram *Histogram
	startTime time.Time
}

// StartOperationTimer starts a timer for an operation
func (r *MetricsRegistry) StartOperationTimer(name string, tags map[string]string) *OperationTimer {
	return &OperationTimer{
		registry: r,
		histogram: r.NewHistogram(name+"_duration_ms", tags),
		startTime: time.Now(),
	}
}

// Stop stops the timer and records the duration
func (t *OperationTimer) Stop() time.Duration {
	duration := time.Since(t.startTime)
	t.histogram.Observe(float64(duration.Milliseconds()))
	return duration
}

// ObserveDuration records the duration without stopping
func (t *OperationTimer) ObserveDuration() time.Duration {
	duration := time.Since(t.startTime)
	t.histogram.Observe(float64(duration.Milliseconds()))
	return duration
}

// GetCounters returns all counters
func (r *MetricsRegistry) GetCounters() map[string]*Counter {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make(map[string]*Counter, len(r.counters))
	for k, v := range r.counters {
		result[k] = v
	}
	return result
}

// GetGauges returns all gauges
func (r *MetricsRegistry) GetGauges() map[string]*Gauge {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make(map[string]*Gauge, len(r.gauges))
	for k, v := range r.gauges {
		result[k] = v
	}
	return result
}

// GetHistograms returns all histograms
func (r *MetricsRegistry) GetHistograms() map[string]*Histogram {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make(map[string]*Histogram, len(r.histograms))
	for k, v := range r.histograms {
		result[k] = v
	}
	return result
}

// Reset clears all metrics
func (r *MetricsRegistry) Reset() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.counters = make(map[string]*Counter)
	r.gauges = make(map[string]*Gauge)
	r.histograms = make(map[string]*Histogram)
}

// MetricNames returns all metric names
func (r *MetricsRegistry) MetricNames() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.counters)+len(r.gauges)+len(r.histograms))
	for name := range r.counters {
		names = append(names, name)
	}
	for name := range r.gauges {
		names = append(names, name)
	}
	for name := range r.histograms {
		names = append(names, name)
	}
	return names
}

// Common metric names for the Fisky application
const (
	// Invoice metrics
	MetricInvoiceCreated        = "invoice_created"
	MetricInvoiceSent           = "invoice_sent"
	MetricInvoiceReceived       = "invoice_received"
	MetricInvoiceAccepted       = "invoice_accepted"
	MetricInvoiceRejected       = "invoice_rejected"

	// Delivery metrics
	MetricAS4SendSuccess        = "as4_send_success"
	MetricAS4SendFailed         = "as4_send_failed"
	MetricAS4ReceiveSuccess     = "as4_receive_success"
	MetricAS4ReceiveFailed      = "as4_receive_failed"
	MetricAMSQuerySuccess       = "ams_query_success"
	MetricAMSQueryFailed        = "ams_query_failed"
	MetricMPSQuerySuccess       = "mps_query_success"
	MetricMPSQueryFailed        = "mps_query_failed"

	// Fiscalization metrics
	MetricIssuerFiscalizationSuccess    = "issuer_fiscalization_success"
	MetricIssuerFiscalizationFailed     = "issuer_fiscalization_failed"
	MetricRecipientFiscalizationSuccess = "recipient_fiscalization_success"
	MetricRecipientFiscalizationFailed  = "recipient_fiscalization_failed"
	MetricFiscalizationSLAOverdue       = "fiscalization_sla_overdue"

	// Report metrics
	MetricRejectionReportSubmitted = "rejection_report_submitted"
	MetricPaymentReportSubmitted   = "payment_report_submitted"

	// Job queue metrics
	MetricJobQueued      = "job_queued"
	MetricJobCompleted   = "job_completed"
	MetricJobFailed      = "job_failed"
	MetricJobRetried     = "job_retried"
	MetricJobDeadLettered = "job_dead_lettered"

	// Duration metric suffixes
	MetricSuffixDuration = "_duration_ms"
)

// NewMetricTags creates tags map from key-value pairs
func NewMetricTags(pairs ...string) map[string]string {
	if len(pairs)%2 != 0 {
		pairs = append(pairs, "")
	}
	tags := make(map[string]string, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		if i+1 < len(pairs) {
			tags[pairs[i]] = pairs[i+1]
		}
	}
	return tags
}

// WithTenantTags adds tenant_id tag to metric tags
func WithTenantTags(tenantID string) map[string]string {
	return NewMetricTags("tenant_id", tenantID)
}

// WithTenantAndTracking adds tenant_id and tracking_id tags
func WithTenantAndTracking(tenantID, trackingID string) map[string]string {
	return NewMetricTags("tenant_id", tenantID, "tracking_id", trackingID)
}

// WithError adds error tag
func WithError(err error) map[string]string {
	if err == nil {
		return nil
	}
	return NewMetricTags("error", err.Error())
}
