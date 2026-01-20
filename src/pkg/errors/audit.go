package errors

import "errors"

var (
	// ErrAuditLogNotFound is returned when an audit log entry cannot be found
	ErrAuditLogNotFound = NewBusinessError("audit_log_not_found", "Audit log entry not found")

	// ErrAuditLogImmutable is returned when attempting to modify an audit log entry
	ErrAuditLogImmutable = NewBusinessError("audit_log_immutable", "Audit logs are immutable and cannot be modified or deleted")

	// ErrAuditLogInvalidAction is returned when an invalid audit action is provided
	ErrAuditLogInvalidAction = NewBusinessError("audit_log_invalid_action", "Invalid audit action")

	// ErrAuditExportFailed is returned when audit log export fails
	ErrAuditExportFailed = NewBusinessError("audit_export_failed", "Failed to export audit logs")

	// Base errors for checking
	errAuditLogNotFoundBase       = errors.New("audit log not found")
	errAuditLogImmutableBase      = errors.New("audit log immutable")
	errAuditLogInvalidActionBase  = errors.New("invalid audit action")
	errAuditExportFailedBase      = errors.New("audit export failed")
)

func init() {
	// Register base errors for Is/As checks
	registerError(ErrAuditLogNotFound, errAuditLogNotFoundBase)
	registerError(ErrAuditLogImmutable, errAuditLogImmutableBase)
	registerError(ErrAuditLogInvalidAction, errAuditLogInvalidActionBase)
	registerError(ErrAuditExportFailed, errAuditExportFailedBase)
}
