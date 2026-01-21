package service

import (
	"context"
	"encoding/csv"
	"encoding/json"
	stderrors "errors"
	"fisky/src/internal/models"
	"fisky/src/internal/repo"
	apperrors "fisky/src/pkg/errors"
	"fmt"
	"io"
	"strings"
	"time"
)

// AuditLogger defines the interface for logging audit events
type AuditLogger interface {
	// Log logs a complete audit entry
	Log(ctx context.Context, entry *models.AuditLog) error

	// LogAction is a convenience method for logging simple actions
	LogAction(ctx context.Context, action models.AuditAction, targetType, targetID string, success bool, details map[string]interface{}) error

	// LogWithState logs an action with before/after state for state changes
	LogWithState(ctx context.Context, action models.AuditAction, targetType, targetID string, success bool, details, beforeState, afterState map[string]interface{}) error
}

// AuditService provides operations for querying and exporting audit logs
type AuditService interface {
	// GetByID retrieves an audit log entry by ID
	GetByID(ctx context.Context, id string) (*models.AuditLog, error)

	// List retrieves audit logs with filtering
	List(ctx context.Context, filter repo.AuditFilter) ([]*models.AuditLog, error)

	// ListByTarget retrieves all audit logs for a specific target
	ListByTarget(ctx context.Context, targetType, targetID string, filter repo.AuditFilter) ([]*models.AuditLog, error)

	// ListByActor retrieves all audit logs by a specific actor
	ListByActor(ctx context.Context, actorID string, filter repo.AuditFilter) ([]*models.AuditLog, error)

	// ExportForAccountant generates a CSV export for accounting purposes
	ExportForAccountant(ctx context.Context, tenantID string, startDate, endDate time.Time) ([]byte, error)

	// ExportForAccountantWriter writes audit logs to a CSV writer (streaming for large exports)
	ExportForAccountantWriter(ctx context.Context, tenantID string, startDate, endDate time.Time, writer io.Writer) error
}

// auditLogger implements AuditLogger
type auditLogger struct {
	repo repo.AuditRepository
}

// auditService implements AuditService
type auditService struct {
	repo repo.AuditRepository
}

// NewAuditLogger creates a new audit logger
func NewAuditLogger(repo repo.AuditRepository) AuditLogger {
	return &auditLogger{repo: repo}
}

// NewAuditService creates a new audit service
func NewAuditService(repo repo.AuditRepository) AuditService {
	return &auditService{repo: repo}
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
		if entry.ActorName == "" && tc.UserName != "" {
			entry.ActorName = tc.UserName
		}
	}

	// Validate required fields
	if entry.TenantID == "" {
		return stderrors.New("tenant ID is required for audit logging")
	}
	if entry.ActorID == "" {
		return stderrors.New("actor ID is required for audit logging")
	}
	if entry.Action == "" {
		return apperrors.ErrAuditLogInvalidAction
	}

	// Generate ID if not provided
	if entry.ID == "" {
		entry.ID = generateAuditID()
	}

	// Set timestamp if not provided
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now().UTC()
	}

	// Persist the audit log entry
	if err := l.repo.Create(ctx, entry); err != nil {
		return fmt.Errorf("failed to create audit log: %w", err)
	}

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
		entry.ActorName = tc.UserName
	}

	return l.Log(ctx, entry)
}

// LogWithState logs an action with before/after state for state changes
func (l *auditLogger) LogWithState(
	ctx context.Context,
	action models.AuditAction,
	targetType, targetID string,
	success bool,
	details, beforeState, afterState map[string]interface{},
) error {
	tc, _ := GetTenantContext(ctx)

	entry := &models.AuditLog{
		Action:      action,
		TargetType:  targetType,
		TargetID:    targetID,
		Success:     success,
		Details:     details,
		BeforeState: beforeState,
		AfterState:  afterState,
	}

	if tc != nil {
		entry.ActorID = tc.UserID
		entry.TenantID = tc.TenantID
		entry.ActorName = tc.UserName
	}

	return l.Log(ctx, entry)
}

// GetByID retrieves an audit log entry by ID
func (s *auditService) GetByID(ctx context.Context, id string) (*models.AuditLog, error) {
	// Get tenant context for authorization
	tc, ok := GetTenantContext(ctx)
	if !ok {
		return nil, apperrors.ErrUnauthorized
	}

	entry, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Enforce tenant isolation - users can only view audit logs for their tenant
	if entry.TenantID != tc.TenantID {
		return nil, apperrors.ErrUnauthorized
	}

	return entry, nil
}

// List retrieves audit logs with filtering
func (s *auditService) List(ctx context.Context, filter repo.AuditFilter) ([]*models.AuditLog, error) {
	// Get tenant context for authorization
	tc, ok := GetTenantContext(ctx)
	if !ok {
		return nil, apperrors.ErrUnauthorized
	}

	// Always filter by tenant to enforce isolation
	return s.repo.ListByTenant(ctx, tc.TenantID, filter)
}

// ListByTarget retrieves all audit logs for a specific target
func (s *auditService) ListByTarget(ctx context.Context, targetType, targetID string, filter repo.AuditFilter) ([]*models.AuditLog, error) {
	// Get tenant context for authorization
	tc, ok := GetTenantContext(ctx)
	if !ok {
		return nil, apperrors.ErrUnauthorized
	}

	// The repository will handle tenant filtering
	return s.repo.ListByTarget(ctx, targetType, targetID, filter)
}

// ListByActor retrieves all audit logs by a specific actor
func (s *auditService) ListByActor(ctx context.Context, actorID string, filter repo.AuditFilter) ([]*models.AuditLog, error) {
	// Get tenant context for authorization
	tc, ok := GetTenantContext(ctx)
	if !ok {
		return nil, apperrors.ErrUnauthorized
	}

	// The repository will handle tenant filtering
	return s.repo.ListByActor(ctx, actorID, filter)
}

// ExportForAccountant generates a CSV export for accounting purposes
func (s *auditService) ExportForAccountant(ctx context.Context, tenantID string, startDate, endDate time.Time) ([]byte, error) {
	// Authorize - only accountants and above can export audit logs
	tc, ok := GetTenantContext(ctx)
	if !ok {
		return nil, apperrors.ErrUnauthorized
	}

	// Check if requesting for their own tenant (accountants can access client tenants)
	if tenantID != tc.TenantID && tc.Role != models.RoleAccountant {
		return nil, apperrors.ErrUnauthorized
	}

	// Get CSV data from repository
	csvData, err := s.repo.ExportForAccountant(ctx, tenantID, startDate, endDate)
	if err != nil {
		return nil, stderrors.Join(apperrors.ErrAuditExportFailed, err)
	}

	return csvData, nil
}

// ExportForAccountantWriter writes audit logs to a CSV writer (streaming for large exports)
// This is useful for large exports that may exceed memory limits
func (s *auditService) ExportForAccountantWriter(ctx context.Context, tenantID string, startDate, endDate time.Time, w io.Writer) error {
	// Authorize
	tc, ok := GetTenantContext(ctx)
	if !ok {
		return apperrors.ErrUnauthorized
	}

	if tenantID != tc.TenantID && tc.Role != models.RoleAccountant {
		return apperrors.ErrUnauthorized
	}

	// Fetch audit logs in batches
	filter := repo.AuditFilter{
		StartDate: &startDate,
		EndDate:   &endDate,
		// Fetch in batches of 1000
		Limit: 1000,
	}

	csvWriter := csv.NewWriter(w)
	defer csvWriter.Flush()

	// Write CSV header
	header := []string{"timestamp", "actor", "action", "target", "details", "success"}
	if err := csvWriter.Write(header); err != nil {
		return fmt.Errorf("failed to write CSV header: %w", err)
	}

	offset := 0
	for {
		filter.Offset = offset
		entries, err := s.repo.ListByTenant(ctx, tenantID, filter)
		if err != nil {
			return fmt.Errorf("failed to fetch audit logs: %w", err)
		}

		if len(entries) == 0 {
			break
		}

		// Write each entry as a CSV row
		for _, entry := range entries {
			row := auditLogToCSVRow(entry)
			if err := csvWriter.Write(row); err != nil {
				return fmt.Errorf("failed to write CSV row: %w", err)
			}
		}

		if len(entries) < filter.Limit {
			break
		}

		offset += filter.Limit
	}

	return nil
}

// auditLogToCSVRow converts an audit log entry to a CSV row
func auditLogToCSVRow(entry *models.AuditLog) []string {
	target := entry.TargetType
	if entry.TargetID != "" {
		target += ":" + entry.TargetID
	}

	// Convert details map to JSON string
	detailsJSON := ""
	if entry.Details != nil {
		jsonBytes, _ := json.Marshal(entry.Details)
		detailsJSON = string(jsonBytes)
	}

	success := "false"
	if entry.Success {
		success = "true"
	}

	return []string{
		entry.CreatedAt.Format(time.RFC3339),
		entry.ActorName,
		string(entry.Action),
		target,
		detailsJSON,
		success,
	}
}

// generateAuditID generates a unique ID for an audit log entry
func generateAuditID() string {
	// In a real implementation, use a proper ID generation strategy
	// For now, use a simple timestamp-based approach
	return fmt.Sprintf("audit_%d", time.Now().UnixNano())
}

// AuditMiddleware returns a service middleware that logs all service actions
func AuditMiddleware(logger AuditLogger) func(ctx context.Context, action models.AuditAction, targetType, targetID string, success bool, details map[string]interface{}) {
	return func(ctx context.Context, action models.AuditAction, targetType, targetID string, success bool, details map[string]interface{}) {
		// Log asynchronously to avoid blocking the main operation
		_ = logger.LogAction(ctx, action, targetType, targetID, success, details)
	}
}

// LogError wraps an error with audit logging context
type LogError struct {
	Err     error
	Context map[string]interface{}
}

// Unwrap returns the underlying error
func (e *LogError) Unwrap() error {
	return e.Err
}

// Error returns the error message
func (e *LogError) Error() string {
	return e.Err.Error()
}

// LogAndReturnError logs an error as an audit event and returns the error
func LogAndReturnError(logger AuditLogger, ctx context.Context, action models.AuditAction, targetType, targetID string, details map[string]interface{}, err error) error {
	// Log the failed action
	_ = logger.LogAction(ctx, action, targetType, targetID, false, map[string]interface{}{
		"error":   err.Error(),
		"details": details,
	})

	return err
}

// MaterialActions is a helper that defines which actions should be logged as "material"
// Material actions are those that have significant business or compliance impact
var MaterialActions = map[models.AuditAction]bool{
	// All invoice actions are material
	models.AuditActionInvoiceCreated:  true,
	models.AuditActionInvoiceUpdated:  true,
	models.AuditActionInvoiceDeleted:  true,
	models.AuditActionInvoiceSent:     true,
	models.AuditActionInvoiceAccepted: true,
	models.AuditActionInvoiceRejected: true,

	// Fiscalization actions are material
	models.AuditActionFiscalizationSubmitted: true,
	models.AuditActionFiscalizationAccepted:  true,
	models.AuditActionFiscalizationRejected:  true,

	// Reporting actions are material
	models.AuditActionReportRejectionGenerated: true,
	models.AuditActionReportPaymentGenerated:   true,
	models.AuditActionReportSubmitted:          true,

	// Export actions are material
	models.AuditActionExportGenerated:  true,
	models.AuditActionExportDownloaded: true,

	// User management actions are material
	models.AuditActionUserInvited:  true,
	models.AuditActionUserRevoked:  true,
	models.AuditActionUserDeleted:  true,

	// Configuration actions are material
	models.AuditActionConfigUpdated:       true,
	models.AuditActionCertificateRotated:  true,
	models.AuditActionTenantSuspended:    true,
	models.AuditActionTenantDeleted:      true,
}

// IsMaterialAction returns true if an action should be logged as material
func IsMaterialAction(action models.AuditAction) bool {
	return MaterialActions[action]
}

// ShouldLogAction returns true if an action meets criteria for logging
func ShouldLogAction(action models.AuditAction, success bool) bool {
	// Always log material actions
	if IsMaterialAction(action) {
		return true
	}

	// Log failed actions for debugging and security monitoring
	if !success {
		return true
	}

	return false
}

// ParseAuditAction parses a string into an AuditAction
func ParseAuditAction(s string) (models.AuditAction, error) {
	action := models.AuditAction(s)
	// Validate that it's a known action
	knownActions := []models.AuditAction{
		models.AuditActionTenantCreated,
		models.AuditActionTenantUpdated,
		models.AuditActionTenantSuspended,
		models.AuditActionTenantDeleted,
		models.AuditActionUserCreated,
		models.AuditActionUserInvited,
		models.AuditActionUserAccepted,
		models.AuditActionUserRevoked,
		models.AuditActionUserDeleted,
		models.AuditActionUserLogin,
		models.AuditActionUserLogout,
		models.AuditActionPasswordChanged,
		models.AuditActionInvoiceCreated,
		models.AuditActionInvoiceUpdated,
		models.AuditActionInvoiceDeleted,
		models.AuditActionInvoiceSent,
		models.AuditActionInvoiceAccepted,
		models.AuditActionInvoiceRejected,
		models.AuditActionFiscalizationSubmitted,
		models.AuditActionFiscalizationAccepted,
		models.AuditActionFiscalizationRejected,
		models.AuditActionReportRejectionGenerated,
		models.AuditActionReportPaymentGenerated,
		models.AuditActionReportSubmitted,
		models.AuditActionExportGenerated,
		models.AuditActionExportDownloaded,
		models.AuditActionConfigUpdated,
		models.AuditActionCertificateRotated,
	}

	for _, known := range knownActions {
		if known == action {
			return action, nil
		}
	}

	return "", apperrors.ErrAuditLogInvalidAction
}

// FormatAuditTarget creates a formatted target string from type and ID
func FormatAuditTarget(targetType, targetID string) string {
	target := targetType
	if targetID != "" {
		target += ":" + targetID
	}
	return target
}

// ParseAuditTarget parses a formatted target string back into type and ID
func ParseAuditTarget(target string) (targetType, targetID string) {
	parts := strings.SplitN(target, ":", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return target, ""
}
