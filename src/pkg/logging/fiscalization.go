package logging

import (
	"context"
	"fmt"
	"time"
)

// FiscalizationLogger provides structured logging for fiscalization operations
type FiscalizationLogger struct {
	base *BaseLogger
}

// NewFiscalizationLogger creates a new fiscalization logger
func NewFiscalizationLogger(base *BaseLogger) *FiscalizationLogger {
	return &FiscalizationLogger{base: base}
}

// LogIssuerFiscalizationStart logs when issuer fiscalization starts
func (l *FiscalizationLogger) LogIssuerFiscalizationStart(ctx context.Context, invoiceID, tenantID string) {
	attrs := FiscalizationAttrs(invoiceID, tenantID, "issuer")
	l.base.Info(ctx, "issuer_fiscalization_started", attrs)
}

// LogIssuerFiscalizationSuccess logs when issuer fiscalization succeeds
func (l *FiscalizationLogger) LogIssuerFiscalizationSuccess(ctx context.Context, invoiceID, tenantID, jir string, duration time.Duration) {
	attrs := FiscalizationAttrs(invoiceID, tenantID, "issuer")
	attrs["jir"] = jir
	attrs["duration_ms"] = duration.Milliseconds()
	l.base.Info(ctx, "issuer_fiscalization_success", attrs)
}

// LogIssuerFiscalizationFailed logs when issuer fiscalization fails
func (l *FiscalizationLogger) LogIssuerFiscalizationFailed(ctx context.Context, invoiceID, tenantID string, err error, willRetry bool) {
	attrs := FiscalizationAttrs(invoiceID, tenantID, "issuer")
	attrs["error"] = err.Error()
	attrs["will_retry"] = willRetry
	l.base.Error(ctx, "issuer_fiscalization_failed", attrs)
}

// LogRecipientFiscalizationStart logs when recipient fiscalization starts
func (l *FiscalizationLogger) LogRecipientFiscalizationStart(ctx context.Context, invoiceID, tenantID string) {
	attrs := FiscalizationAttrs(invoiceID, tenantID, "recipient")
	l.base.Info(ctx, "recipient_fiscalization_started", attrs)
}

// LogRecipientFiscalizationSuccess logs when recipient fiscalization succeeds
func (l *FiscalizationLogger) LogRecipientFiscalizationSuccess(ctx context.Context, invoiceID, tenantID, jir string, duration time.Duration) {
	attrs := FiscalizationAttrs(invoiceID, tenantID, "recipient")
	attrs["jir"] = jir
	attrs["duration_ms"] = duration.Milliseconds()
	l.base.Info(ctx, "recipient_fiscalization_success", attrs)
}

// LogRecipientFiscalizationFailed logs when recipient fiscalization fails
func (l *FiscalizationLogger) LogRecipientFiscalizationFailed(ctx context.Context, invoiceID, tenantID string, err error, willRetry bool) {
	attrs := FiscalizationAttrs(invoiceID, tenantID, "recipient")
	attrs["error"] = err.Error()
	attrs["will_retry"] = willRetry
	l.base.Error(ctx, "recipient_fiscalization_failed", attrs)
}

// LogDatasetExtractionStart logs when fiscalization dataset extraction starts
func (l *FiscalizationLogger) LogDatasetExtractionStart(ctx context.Context, invoiceID, tenantID string, fiscalizationType string) {
	attrs := FiscalizationAttrs(invoiceID, tenantID, fiscalizationType)
	l.base.Debug(ctx, "fiscalization_dataset_extraction_started", attrs)
}

// LogDatasetExtractionComplete logs when fiscalization dataset extraction completes
func (l *FiscalizationLogger) LogDatasetExtractionComplete(ctx context.Context, invoiceID, tenantID string, fiscalizationType string, fieldCount int) {
	attrs := FiscalizationAttrs(invoiceID, tenantID, fiscalizationType)
	attrs["field_count"] = fieldCount
	l.base.Debug(ctx, "fiscalization_dataset_extraction_complete", attrs)
}

// LogCertificateUsed logs which certificate was used for fiscalization
func (l *FiscalizationLogger) LogCertificateUsed(ctx context.Context, invoiceID string, certificateID string, certSubject string) {
	attrs := map[string]interface{}{
		"invoice_id":      invoiceID,
		"certificate_id":  certificateID,
		"cert_subject":    certSubject,
	}
	l.base.Debug(ctx, "fiscalization_certificate_used", attrs)
}

// LogWSCallStart logs when a fiscalization web service call starts
func (l *FiscalizationLogger) LogWSCallStart(ctx context.Context, invoiceID string, endpoint string, fiscalizationType string) {
	attrs := map[string]interface{}{
		"invoice_id":          invoiceID,
		"ws_endpoint":         endpoint,
		"fiscalization_type":  fiscalizationType,
	}
	l.base.Debug(ctx, "fiscalization_ws_call_started", attrs)
}

// LogWSCallComplete logs when a fiscalization web service call completes
func (l *FiscalizationLogger) LogWSCallComplete(ctx context.Context, invoiceID string, endpoint string, duration time.Duration) {
	attrs := map[string]interface{}{
		"invoice_id":   invoiceID,
		"ws_endpoint":  endpoint,
		"duration_ms":  duration.Milliseconds(),
	}
	l.base.Debug(ctx, "fiscalization_ws_call_complete", attrs)
}

// LogSLAAtRisk logs when a recipient fiscalization is at risk of missing SLA
func (l *FiscalizationLogger) LogSLAAtRisk(ctx context.Context, invoiceID, tenantID string, deadline time.Time, timeRemaining time.Duration) {
	attrs := FiscalizationAttrs(invoiceID, tenantID, "recipient")
	attrs["deadline_at"] = deadline.UTC().Format(time.RFC3339)
	attrs["time_remaining_hours"] = fmt.Sprintf("%.1f", timeRemaining.Hours())
	attrs["sla_status"] = "at_risk"
	l.base.Warn(ctx, "recipient_fiscalization_sla_at_risk", attrs)
}

// LogSLAOverdue logs when a recipient fiscalization has exceeded SLA
func (l *FiscalizationLogger) LogSLAOverdue(ctx context.Context, invoiceID, tenantID string, deadline time.Time, overdueBy time.Duration) {
	attrs := FiscalizationAttrs(invoiceID, tenantID, "recipient")
	attrs["deadline_at"] = deadline.UTC().Format(time.RFC3339)
	attrs["overdue_by_hours"] = fmt.Sprintf("%.1f", overdueBy.Hours())
	attrs["sla_status"] = "overdue"
	l.base.Error(ctx, "recipient_fiscalization_sla_overdue", attrs)
}

// LogEvidenceStored logs when fiscalization evidence is stored
func (l *FiscalizationLogger) LogEvidenceStored(ctx context.Context, invoiceID, evidenceID string, fiscalizationType string) {
	attrs := map[string]interface{}{
		"invoice_id":          invoiceID,
		"evidence_id":         evidenceID,
		"fiscalization_type":  fiscalizationType,
	}
	l.base.Info(ctx, "fiscalization_evidence_stored", attrs)
}

// Dashboard logging methods

// LogDashboardQuery logs when dashboard data is queried
func (l *FiscalizationLogger) LogDashboardQuery(ctx context.Context, tenantID string, opts interface{}) {
	attrs := map[string]interface{}{
		"tenant_id": tenantID,
		"options":   opts,
	}
	l.base.Debug(ctx, "fiscalization_dashboard_query", attrs)
}

// LogDashboardError logs when dashboard operation fails
func (l *FiscalizationLogger) LogDashboardError(ctx context.Context, tenantID, operation string, err error) {
	attrs := map[string]interface{}{
		"tenant_id": tenantID,
		"operation": operation,
		"error":     err.Error(),
	}
	l.base.Error(ctx, "fiscalization_dashboard_error", attrs)
}

// LogDashboardSummaryGenerated logs when a dashboard summary is generated
func (l *FiscalizationLogger) LogDashboardSummaryGenerated(ctx context.Context, tenantID string, summary map[string]interface{}) {
	attrs := make(map[string]interface{})
	for k, v := range summary {
		attrs[k] = v
	}
	attrs["tenant_id"] = tenantID
	l.base.Info(ctx, "fiscalization_dashboard_summary_generated", attrs)
}
