package logging

import (
	"context"
	"time"
)

// ReportingLogger provides structured logging for monthly reporting operations
type ReportingLogger struct {
	base *BaseLogger
}

// NewReportingLogger creates a new reporting logger
func NewReportingLogger(base *BaseLogger) *ReportingLogger {
	return &ReportingLogger{base: base}
}

// LogRejectionReportGenerated logs when a rejection report is generated
func (l *ReportingLogger) LogRejectionReportGenerated(ctx context.Context, reportID string, month, year int, rejectionCount int) {
	attrs := map[string]interface{}{
		"report_id":        reportID,
		"report_type":      "rejection",
		"month":            month,
		"year":             year,
		"rejection_count":  rejectionCount,
	}
	l.base.Info(ctx, "report_generated", attrs)
}

// LogRejectionReportSubmitted logs when a rejection report is submitted
func (l *ReportingLogger) LogRejectionReportSubmitted(ctx context.Context, reportID string, duration time.Duration) {
	attrs := map[string]interface{}{
		"report_id":    reportID,
		"report_type":  "rejection",
		"duration_ms":  duration.Milliseconds(),
	}
	l.base.Info(ctx, "report_submitted", attrs)
}

// LogRejectionReportFailed logs when a rejection report submission fails
func (l *ReportingLogger) LogRejectionReportFailed(ctx context.Context, reportID string, err error) {
	attrs := map[string]interface{}{
		"report_id":    reportID,
		"report_type":  "rejection",
		"error":        err.Error(),
	}
	l.base.Error(ctx, "report_submission_failed", attrs)
}

// LogPaymentReportGenerated logs when a payment report is generated
func (l *ReportingLogger) LogPaymentReportGenerated(ctx context.Context, reportID string, month, year int, paymentCount int) {
	attrs := map[string]interface{}{
		"report_id":       reportID,
		"report_type":     "payment",
		"month":           month,
		"year":            year,
		"payment_count":   paymentCount,
	}
	l.base.Info(ctx, "report_generated", attrs)
}

// LogPaymentReportSubmitted logs when a payment report is submitted
func (l *ReportingLogger) LogPaymentReportSubmitted(ctx context.Context, reportID string, duration time.Duration) {
	attrs := map[string]interface{}{
		"report_id":    reportID,
		"report_type":  "payment",
		"duration_ms":  duration.Milliseconds(),
	}
	l.base.Info(ctx, "report_submitted", attrs)
}

// LogPaymentReportFailed logs when a payment report submission fails
func (l *ReportingLogger) LogPaymentReportFailed(ctx context.Context, reportID string, err error) {
	attrs := map[string]interface{}{
		"report_id":    reportID,
		"report_type":  "payment",
		"error":        err.Error(),
	}
	l.base.Error(ctx, "report_submission_failed", attrs)
}

// LogReportSchedulerStart logs when the report scheduler starts
func (l *ReportingLogger) LogReportSchedulerStart(ctx context.Context) {
	attrs := map[string]interface{}{
		"scheduler_type": "reporting",
	}
	l.base.Info(ctx, "scheduler_started", attrs)
}

// LogReportScheduled logs when a report is scheduled
func (l *ReportingLogger) LogReportScheduled(ctx context.Context, reportID string, reportType string, scheduledFor time.Time) {
	attrs := map[string]interface{}{
		"report_id":      reportID,
		"report_type":    reportType,
		"scheduled_for":  scheduledFor.UTC().Format(time.RFC3339),
	}
	l.base.Info(ctx, "report_scheduled", attrs)
}

// LogReportEvidenceStored logs when report evidence is stored
func (l *ReportingLogger) LogReportEvidenceStored(ctx context.Context, reportID string, artifactID string) {
	attrs := map[string]interface{}{
		"report_id":    reportID,
		"artifact_id":  artifactID,
	}
	l.base.Info(ctx, "report_evidence_stored", attrs)
}

// LogRejectionAdded logs when an invoice rejection is added to the queue
func (l *ReportingLogger) LogRejectionAdded(ctx context.Context, invoiceID, tenantID string, reasonCode string) {
	attrs := map[string]interface{}{
		"invoice_id":   invoiceID,
		"tenant_id":    tenantID,
		"reason_code":  reasonCode,
	}
	l.base.Info(ctx, "rejection_queued_for_report", attrs)
}

// LogPaymentRecorded logs when an invoice payment is recorded
func (l *ReportingLogger) LogPaymentRecorded(ctx context.Context, invoiceID, tenantID string, amount float64, method string) {
	attrs := map[string]interface{}{
		"invoice_id":  invoiceID,
		"tenant_id":   tenantID,
		"amount":      amount,
		"method":      method,
	}
	l.base.Info(ctx, "payment_recorded", attrs)
}
