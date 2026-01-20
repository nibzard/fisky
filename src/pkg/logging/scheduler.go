package logging

import (
	"context"
	"fmt"
	"time"
)

// SchedulerLogger provides logging for the recipient fiscalization scheduler
type SchedulerLogger struct {
	base *BaseLogger
}

// NewSchedulerLogger creates a new scheduler logger
func NewSchedulerLogger(base *BaseLogger) *SchedulerLogger {
	return &SchedulerLogger{base: base}
}

// LogSchedulerStarted logs when the scheduler starts
func (l *SchedulerLogger) LogSchedulerStarted(ctx context.Context) {
	l.base.Info(ctx, "recipient_fiscalization_scheduler_started", map[string]interface{}{
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

// LogSchedulerStopped logs when the scheduler stops
func (l *SchedulerLogger) LogSchedulerStopped(ctx context.Context) {
	l.base.Info(ctx, "recipient_fiscalization_scheduler_stopped", map[string]interface{}{
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

// LogScheduled logs when a recipient fiscalization is scheduled
func (l *SchedulerLogger) LogScheduled(ctx context.Context, invoiceID, tenantID string, deadlineAt time.Time) {
	l.base.Info(ctx, "recipient_fiscalization_scheduled", map[string]interface{}{
		"invoice_id": invoiceID,
		"tenant_id":  tenantID,
		"deadline_at": deadlineAt.UTC().Format(time.RFC3339),
		"timestamp":   time.Now().UTC().Format(time.RFC3339),
	})
}

// LogScheduleFailed logs when scheduling fails
func (l *SchedulerLogger) LogScheduleFailed(ctx context.Context, invoiceID, tenantID string, err error) {
	l.base.Error(ctx, "recipient_fiscalization_schedule_failed", map[string]interface{}{
		"invoice_id": invoiceID,
		"tenant_id":  tenantID,
		"error":      err.Error(),
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
	})
}

// LogAlreadyFiscalized logs when invoice is already fiscalized
func (l *SchedulerLogger) LogAlreadyFiscalized(ctx context.Context, invoiceID, tenantID string) {
	l.base.Info(ctx, "recipient_fiscalization_already_fiscalized", map[string]interface{}{
		"invoice_id": invoiceID,
		"tenant_id":  tenantID,
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
	})
}

// LogSLACheckPerformed logs when an SLA check is performed
func (l *SchedulerLogger) LogSLACheckPerformed(ctx context.Context, total, atRisk, overdue int) {
	l.base.Debug(ctx, "recipient_fiscalization_sla_check", map[string]interface{}{
		"total_pending": total,
		"at_risk":       atRisk,
		"overdue":       overdue,
		"timestamp":     time.Now().UTC().Format(time.RFC3339),
	})
}

// LogSLARisk logs when an invoice is at risk of missing SLA
func (l *SchedulerLogger) LogSLARisk(ctx context.Context, invoiceID, tenantID string, deadlineAt time.Time, timeRemaining time.Duration) {
	l.base.Warn(ctx, "recipient_fiscalization_sla_risk", map[string]interface{}{
		"invoice_id":     invoiceID,
		"tenant_id":      tenantID,
		"deadline_at":    deadlineAt.UTC().Format(time.RFC3339),
		"time_remaining": fmt.Sprintf("%.1fh", timeRemaining.Hours()),
		"timestamp":      time.Now().UTC().Format(time.RFC3339),
	})
}

// LogSLAOverdue logs when an invoice has exceeded SLA
func (l *SchedulerLogger) LogSLAOverdue(ctx context.Context, invoiceID, tenantID string, deadlineAt time.Time, overdueBy time.Duration) {
	l.base.Error(ctx, "recipient_fiscalization_sla_overdue", map[string]interface{}{
		"invoice_id":  invoiceID,
		"tenant_id":   tenantID,
		"deadline_at": deadlineAt.UTC().Format(time.RFC3339),
		"overdue_by":  fmt.Sprintf("%.1fh", overdueBy.Hours()),
		"timestamp":   time.Now().UTC().Format(time.RFC3339),
	})
}

// LogEscalationTriggered logs when an escalation action is triggered
func (l *SchedulerLogger) LogEscalationTriggered(ctx context.Context, invoiceID, tenantID string, action string) {
	l.base.Warn(ctx, "recipient_fiscalization_escalation_triggered", map[string]interface{}{
		"invoice_id": invoiceID,
		"tenant_id":  tenantID,
		"action":     action,
		"timestamp":  time.Now().UTC().Format(time.RFC3339),
	})
}
