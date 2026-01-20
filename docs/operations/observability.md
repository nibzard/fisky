# Observability Baseline Implementation
## Fisky e-Racun Platform

**Document Version:** 1.0
**Last Updated:** 2026-01-20
**Owner:** Engineering Team
**Status:** Implemented

---

## Overview

This document describes the observability baseline implementation for the Fisky e-Racun platform, including structured logging, metrics collection, and distributed tracing. The implementation supports end-to-end tracking using the eRačun `trackingIdentifier` for correlating events across the delivery and fiscalization pipelines.

## Components

### 1. Structured Logging (`pkg/logging/`)

#### BaseLogger

The `BaseLogger` provides structured logging with context support using Go's standard library `slog` as the underlying implementation.

**Features:**
- Configurable log levels (Debug, Info, Warn, Error)
- JSON and text output formats
- Context value extraction (tracking_id, tenant_id, request_id)
- Service name, environment, and version tagging
- Thread-safe operations

**Usage:**

```go
import "fisky/src/pkg/logging"

// Create logger with config
config := logging.DefaultConfig()
config.Service = "invoice-service"
config.Environment = os.Getenv("FISKY_ENV")
config.JSONFormat = true
logger := logging.NewBaseLogger(&config)

// Log with context
ctx := context.Background()
ctx = context.WithValue(ctx, "tracking_id", "TRACK-123")
ctx = context.WithValue(ctx, "tenant_id", "TENANT-456")

logger.Info(ctx, "invoice_sent", map[string]interface{}{
    "invoice_id": "INV-789",
    "recipient_oib": "12345678901",
})
```

**Environment Variables:**
- `FISKY_ENV`: Environment name (demo, prod, staging)
- `FISKY_VERSION`: Service version
- `FISKY_LOG_FORMAT`: Set to "json" for JSON output
- `FISKY_LOG_SOURCE`: Set to "true" to include source file/line

#### Specialized Loggers

**JobLogger** (`pkg/logging/job.go`)
- Logs for job queue operations (queued, started, completed, failed, dead-lettered)
- Tracks retry attempts and worker lifecycle

**DeliveryLogger** (`pkg/logging/delivery.go`)
- AMS DNS query logging (demo/prod environments)
- MPS query logging with endpoint URLs
- AS4 send/receive operations with trackingIdentifier
- Fallback flow initiation
- Deliverability check results

**SchedulerLogger** (`pkg/logging/scheduler.go`)
- Recipient fiscalization scheduler lifecycle
- SLA monitoring (at_risk, overdue)
- Escalation trigger logging

**FiscalizationLogger** (`pkg/logging/fiscalization.go`)
- Issuer and recipient fiscalization operations
- JIR (Jedinstveni identifikator računa) logging
- Web service call timing
- Certificate usage tracking
- SLA status for recipient fiscalization

**ReportingLogger** (`pkg/logging/reporting.go`)
- Monthly rejection report generation/submission
- Monthly payment report generation/submission
- Report scheduler events
- Evidence storage logging

#### Helper Functions

Standard attribute builders for consistent logging:

```go
// Invoice-related attributes
attrs := logging.InvoiceAttrs("inv-123", "tenant-456", "outbound")

// Delivery-related attributes
attrs := logging.DeliveryAttrs("TRACK-123", "tenant-a", "tenant-b")

// Fiscalization-related attributes
attrs := logging.FiscalizationAttrs("inv-123", "tenant-456", "issuer")

// HTTP request/response attributes
attrs := logging.HTTPAttrs("POST", "/api/v1/invoices", 201, 150*time.Millisecond)
```

### 2. Metrics Collection (`pkg/observability/metrics.go`)

#### MetricsRegistry

The `MetricsRegistry` provides thread-safe metrics collection with counters, gauges, and histograms.

**Metric Types:**

**Counter** - Monotonically increasing value
```go
registry := observability.NewMetricsRegistry()
counter := registry.NewCounter("invoice_sent", map[string]string{"tenant_id": "t-123"})
counter.Inc()  // Increment by 1
counter.Add(5) // Add 5
```

**Gauge** - Value that can go up or down
```go
gauge := registry.NewGauge("pending_jobs", nil)
gauge.Set(10)
gauge.Inc()  // 11
gauge.Dec()  // 10
```

**Histogram** - Distribution of values
```go
histogram := registry.NewHistogram("invoice_send_duration_ms", nil)
histogram.Observe(150.0)
histogram.Observe(200.0)
avg := histogram.GetAverage()
```

**Operation Timer** - Track operation duration
```go
timer := registry.StartOperationTimer("invoice_send", tags)
// ... do work ...
duration := timer.Stop()  // Automatically records to histogram
```

#### Standard Metric Names

```go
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
    MetricAMSQuerySuccess       = "ams_query_success"
    MetricMPSQuerySuccess       = "mps_query_success"

    // Fiscalization metrics
    MetricIssuerFiscalizationSuccess    = "issuer_fiscalization_success"
    MetricRecipientFiscalizationSuccess = "recipient_fiscalization_success"
    MetricFiscalizationSLAOverdue       = "fiscalization_sla_overdue"

    // Report metrics
    MetricRejectionReportSubmitted = "rejection_report_submitted"
    MetricPaymentReportSubmitted   = "payment_report_submitted"
)
```

#### Tag Helpers

```go
tags := observability.WithTenant("tenant-123")
tags := observability.WithTenantAndTracking("tenant-123", "TRACK-456")
tags := observability.WithError(err)
tags := observability.NewMetricTags("key1", "val1", "key2", "val2")
```

### 3. Distributed Tracing (`pkg/observability/tracing.go`)

#### Tracing with trackingIdentifier

The tracing implementation supports end-to-end correlation using the eRačun `trackingIdentifier` required by the Croatian AS4 profile.

**Request Context:**

```go
type RequestContext struct {
    TraceID       TraceID
    ParentSpanID  SpanID
    SpanID        SpanID
    TrackingID    string  // eRačun trackingIdentifier
    TenantID      string
    RequestID     string  // Internal request ID
    UserID        string
}
```

**Creating and Using Spans:**

```go
import "fisky/src/pkg/observability"

tracer := observability.NewTracer(1000) // max 1000 spans

// Start a span
span, ctx := tracer.StartSpan(context.Background(), "invoice.send")
span.SetAttribute("invoice_id", "INV-123")
span.SetAttribute("recipient_oib", "12345678901")

// Add an event within the span
span.AddEvent("validation_complete", map[string]interface{}{
    "errors": 0,
})

// End the span
duration := span.End()
tracer.RecordSpan(span)
```

**Using trackingIdentifier for End-to-End Tracing:**

```go
// Create context with tracking ID
ctx := observability.WithTracking(ctx, "TRACK-ABC123XYZ")

// All child spans inherit the tracking ID
span1, ctx := tracer.StartSpan(ctx, "as4.send")
span2, ctx := tracer.StartSpan(ctx, "fiscalize.issuer")

// Retrieve spans by tracking ID
spans := tracer.GetRecorder().GetSpansByTrackingID("TRACK-ABC123XYZ")
```

**Standard Span Names:**

```go
const (
    SpanNameInvoiceCreate       = "invoice.create"
    SpanNameInvoiceSend         = "invoice.send"
    SpanNameDeliveryCheck       = "delivery.check"
    SpanNameAMSResolve          = "ams.resolve"
    SpanNameAS4Send             = "as4.send"
    SpanNameAS4Receive          = "as4.receive"
    SpanNameFiscalizeIssuer     = "fiscalize.issuer"
    SpanNameFiscalizeRecipient  = "fiscalize.recipient"
    SpanNameReportGenerate      = "report.generate"
)
```

**Traced Operations:**

```go
// Simple traced operation
err := tracer.TraceOperation(ctx, "invoice.validate", func(ctx context.Context) error {
    // Validation logic here
    return nil
})

// Traced operation with result
result, err := observability.TraceOperationWithResult(ctx, tracer, "invoice.create",
    func(ctx context.Context) (string, error) {
        // Create invoice and return ID
        return "INV-123", nil
    })
```

## Correlation Strategy

### trackingIdentifier Flow

The `trackingIdentifier` is a required field in the Croatian eRačun AS4 profile. We use it for end-to-end correlation:

1. **Invoice Creation**: Generate or extract `trackingIdentifier`
2. **Delivery Pipeline**: Pass through AS4 send, AMS queries, MPS queries
3. **Receipt Handling**: Link receipts to original send using `trackingIdentifier`
4. **Fiscalization**: Correlate fiscalization requests with original invoice
5. **Reporting**: Track all rejections and payments back to source invoice

### Example Trace Flow

```
Trace ID: trace-abc123
Tracking ID: TRACK-789XYZ

├── invoice.create (tenant-123, user-456)
│   └── invoice.validate
├── delivery.check
│   ├── ams.resolve (recipient OIB: 98765432109)
│   │   └── mps.query
│   └── as4.send (recipient PT: https://pt.example.com/as4)
├── fiscalize.issuer
│   ├── dataset.extract
│   ├── ws.call (fiskalizacija.porezna-uprava.hr)
│   └── evidence.store
└── as4.receipt (receipt type: bilješka)
```

## Dashboard Metrics

### Key Performance Indicators

**Send Success Rate**
- Metric: `as4_send_success` / (`as4_send_success` + `as4_send_failed`)
- Alert if < 99.5%

**Inbound Processing Latency**
- Metric: `as4_receive_duration_ms` histogram
- P95 target: < 5 seconds

**Fiscalization SLA Compliance**
- Metric: `fiscalization_sla_overdue` counter
- Alert if any recipient fiscalization exceeds 5 working days

**Job Queue Health**
- Metric: `job_failed` / `job_completed`
- Alert if > 1%

**Report Submission Success**
- Metric: Monthly `rejection_report_submitted`, `payment_report_submitted`
- Verify submission before 20th of each month

### Recommended Dashboards

1. **Send Dashboard**: AS4 send rate, success rate, latency by recipient
2. **Receive Dashboard**: Inbound rate, processing latency, acceptance rate
3. **Fiscalization Dashboard**: Success rate, SLA status, JIR tracking
4. **Infrastructure Dashboard**: Job queue depth, worker utilization, error rates
5. **Business Dashboard**: Invoices created/sent, rejection reasons, payment tracking

## Configuration

### Environment Setup

```bash
# Service
export FISKY_ENV=demo              # or prod
export FISKY_VERSION=1.0.0

# Logging
export FISKY_LOG_FORMAT=json       # or text
export FISKY_LOG_SOURCE=true       # include source in development

# Metrics
export FISKY_METRICS_ENABLED=true
export FISKY_METRICS_PORT=9090     # Prometheus scrape port (future)
```

### Demo vs Production

**Demo Environment:**
- AMS: `demo.ams.porezna-uprava.hr`
- Fiscalization: Demo WS endpoints
- Log level: Debug
- No external metrics export

**Production Environment:**
- AMS: `ams.porezna-uprava.hr`
- Fiscalization: Production WS endpoints
- Log level: Info
- Export metrics to external monitoring system

## Integration Points

### Where to Add Logging

1. **Invoice Service**: Create, validate, send operations
2. **Delivery Service**: AMS resolve, MPS query, AS4 send/receive
3. **Fiscalization Service**: Dataset extraction, WS calls, SLA checks
4. **Reporting Service**: Report generation, submission, evidence storage
5. **Job Queue**: All job lifecycle events

### Where to Add Metrics

1. **Counters**: All operation completions (success/failure)
2. **Gauges**: Current state (queue depth, pending fiscalizations)
3. **Histograms**: All operation durations (send time, receive time, fiscalization time)

### Where to Add Tracing

1. **API Handlers**: Create root span at HTTP entry point
2. **Background Jobs**: Create root span at job start
3. **External Calls**: Create child spans for AS4, AMS, MPS, fiscalization WS calls

## Storage and Retention

### Logs
- Retention: 90 days in hot storage, 1 year in cold storage
- Sensitive data: Scrub OIB, email, phone numbers from logs
- Index: By tracking_id, tenant_id, request_id

### Metrics
- Retention: 13 months for histograms, 90 days for counter/gauge snapshots
- Aggregation: 1-minute resolution for 7 days, 1-hour for 90 days
- Rollup: Sum for counters, avg/max/min for gauges

### Traces
- Retention: 7 days of detailed traces, 90 days of span metadata
- Sampling: 100% in demo, 10% in production (configurable)
- Index: By trace_id, tracking_id, tenant_id

## Security and Privacy

### Data Protection
- No invoice content in logs
- OIB partially masked in logs (e.g., `123***789`)
- Certificate private keys never logged
- Fiscalization request bodies logged at DEBUG only

### Access Control
- Log viewing: Admin and accountant roles
- Metrics dashboard: All authenticated users
- Trace viewing: Admin only (sensitive operation details)

## Next Steps

1. **Prometheus Integration**: Add `/metrics` endpoint for Prometheus scraping
2. **OpenTelemetry**: Replace custom tracing with OpenTelemetry SDK
3. **Log Aggregation**: Integration with ELK/Loki/GCP Cloud Logging
4. **Alerting**: Define alert rules for all critical metrics
5. **Trace Export**: Export traces to Jaeger/Tempo/Cloud Trace
6. **Dashboard Creation**: Build Grafana/Cloud Monitoring dashboards
