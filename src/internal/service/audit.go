package service

import (
	"context"
	"fisky/src/internal/models"
)

// AuditLogger defines the interface for logging audit events
type AuditLogger interface {
	Log(ctx context.Context, entry *models.AuditLog) error
	LogAction(ctx context.Context, action models.AuditAction, targetType, targetID string, success bool, details map[string]interface{}) error
}

// auditLogger implements AuditLogger
type auditLogger struct {
	// In a real implementation, this would have access to the audit repository
}

// NewAuditLogger creates a new audit logger
func NewAuditLogger() AuditLogger {
	return &auditLogger{}
}

// Log logs an audit event
func (l *auditLogger) Log(ctx context.Context, entry *models.AuditLog) error {
	// Enrich context from tenant context if available
	if tc, ok := GetTenantContext(ctx); ok {
		if entry.TenantID == "" {
			entry.TenantID = tc.TenantID
		}
		if entry.ActorID == "" {
			entry.ActorID = tc.UserID
		}
	}

	// In a real implementation:
	// INSERT INTO audit_logs (id, actor_id, tenant_id, action, ...) VALUES (?, ?, ?, ...)

	return nil
}

// LogAction is a convenience method for logging simple actions
func (l *auditLogger) LogAction(
	ctx context.Context,
	action models.AuditAction,
	targetType, targetID string,
	success bool,
	details map[string]interface{},
) error {
	tc, _ := GetTenantContext(ctx)

	entry := &models.AuditLog{
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID,
		Success:    success,
		Details:    details,
	}

	if tc != nil {
		entry.ActorID = tc.UserID
		entry.TenantID = tc.TenantID
	}

	return l.Log(ctx, entry)
}
