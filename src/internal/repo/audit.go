package repo

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fisky/src/internal/models"
	apperrors "fisky/src/pkg/errors"
	"time"
)

// AuditRepository defines the interface for audit log operations
// Audit logs must be immutable - only insert operations are allowed
type AuditRepository interface {
	// Create appends a new audit log entry (immutable insert-only)
	Create(ctx context.Context, entry *models.AuditLog) error

	// GetByID retrieves an audit log entry by ID
	GetByID(ctx context.Context, id string) (*models.AuditLog, error)

	// List retrieves audit log entries with filtering
	List(ctx context.Context, filter AuditFilter) ([]*models.AuditLog, error)

	// ListByTenant retrieves all audit logs for a specific tenant
	ListByTenant(ctx context.Context, tenantID string, filter AuditFilter) ([]*models.AuditLog, error)

	// ListByTarget retrieves all audit logs for a specific target entity
	ListByTarget(ctx context.Context, targetType, targetID string, filter AuditFilter) ([]*models.AuditLog, error)

	// ListByActor retrieves all audit logs by a specific actor
	ListByActor(ctx context.Context, actorID string, filter AuditFilter) ([]*models.AuditLog, error)

	// ExportForAccountant generates a CSV export for accounting purposes
	ExportForAccountant(ctx context.Context, tenantID string, startDate, endDate time.Time) ([]byte, error)
}

// AuditFilter provides filtering options for audit log queries
type AuditFilter struct {
	Actions    []models.AuditAction // Filter by specific actions
	TargetType string               // Filter by target type
	TargetID   string               // Filter by target ID
	ActorID    string               // Filter by actor ID
	Success    *bool                // Filter by success status (nil = all)
	StartDate  *time.Time           // Filter by start date (inclusive)
	EndDate    *time.Time           // Filter by end date (inclusive)
	Limit      int                  // Maximum results to return
	Offset     int                  // Number of results to skip
}

// auditRepository implements AuditRepository with immutable append-only semantics
type auditRepository struct {
	// Database connection placeholder
	// db *sql.DB
}

// NewAuditRepository creates a new audit repository
func NewAuditRepository() AuditRepository {
	return &auditRepository{}
}

// Create appends a new audit log entry
// This is an insert-only operation - audit logs cannot be modified or deleted
func (r *auditRepository) Create(ctx context.Context, entry *models.AuditLog) error {
	// Validate required fields
	if entry.ID == "" {
		return stderrors.New("audit log ID is required")
	}
	if entry.ActorID == "" {
		return stderrors.New("actor ID is required")
	}
	if entry.TenantID == "" {
		return stderrors.New("tenant ID is required")
	}
	if entry.Action == "" {
		return stderrors.New("action is required")
	}
	if entry.CreatedAt.IsZero() {
		entry.CreatedAt = time.Now().UTC()
	}

	// Serialize details to JSON for storage
	var detailsJSON, beforeJSON, afterJSON []byte
	var err error

	if entry.Details != nil {
		detailsJSON, err = json.Marshal(entry.Details)
		if err != nil {
			return stderrors.Join(apperrors.ErrInvalidInput, err)
		}
	}
	if entry.BeforeState != nil {
		beforeJSON, err = json.Marshal(entry.BeforeState)
		if err != nil {
			return stderrors.Join(apperrors.ErrInvalidInput, err)
		}
	}
	if entry.AfterState != nil {
		afterJSON, err = json.Marshal(entry.AfterState)
		if err != nil {
			return stderrors.Join(apperrors.ErrInvalidInput, err)
		}
	}

	// In a real implementation with a database:
	//
	// INSERT INTO audit_logs (
	//     id, actor_id, actor_name, tenant_id,
	//     action, target_type, target_id,
	//     details, ip_address, user_agent,
	//     before_state, after_state,
	//     success, error, created_at
	// ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	//
	// Important: The audit_logs table should be configured as:
	// - INSERT-only permissions for the application user
	// - No UPDATE or DELETE permissions
	// - Consider using triggers or database constraints to enforce immutability
	//
	// For PostgreSQL, you might use:
	// CREATE RULE audit_log_protect AS ON UPDATE TO audit_logs DO INSTEAD NOTHING;
	// CREATE RULE audit_log_protect_delete AS ON DELETE TO audit_logs DO INSTEAD NOTHING;

	_ = detailsJSON
	_ = beforeJSON
	_ = afterJSON

	return nil
}

// GetByID retrieves an audit log entry by ID
func (r *auditRepository) GetByID(ctx context.Context, id string) (*models.AuditLog, error) {
	if id == "" {
		return nil, apperrors.ErrInvalidInput
	}

	// SELECT * FROM audit_logs WHERE id = ?
	// Parse JSON fields back into maps

	return nil, apperrors.ErrNotFound
}

// List retrieves audit log entries with filtering
func (r *auditRepository) List(ctx context.Context, filter AuditFilter) ([]*models.AuditLog, error) {
	// Build dynamic query based on filter
	// SELECT * FROM audit_logs WHERE 1=1
	// AND (action IN (?) OR ? IS NULL)
	// AND (target_type = ? OR ? IS NULL)
	// AND (target_id = ? OR ? IS NULL)
	// AND (actor_id = ? OR ? IS NULL)
	// AND (success = ? OR ? IS NULL)
	// AND (created_at >= ? OR ? IS NULL)
	// AND (created_at <= ? OR ? IS NULL)
	// ORDER BY created_at DESC
	// LIMIT ? OFFSET ?

	return []*models.AuditLog{}, nil
}

// ListByTenant retrieves all audit logs for a specific tenant
// This enforces tenant isolation at the repository level
func (r *auditRepository) ListByTenant(ctx context.Context, tenantID string, filter AuditFilter) ([]*models.AuditLog, error) {
	if tenantID == "" {
		return nil, apperrors.ErrInvalidTenantID
	}

	// Always filter by tenant_id to enforce isolation
	// SELECT * FROM audit_logs WHERE tenant_id = ?
	// AND ... (additional filter conditions)
	// ORDER BY created_at DESC

	return []*models.AuditLog{}, nil
}

// ListByTarget retrieves all audit logs for a specific target entity
func (r *auditRepository) ListByTarget(ctx context.Context, targetType, targetID string, filter AuditFilter) ([]*models.AuditLog, error) {
	if targetType == "" {
		return nil, stderrors.New("target type is required")
	}

	// SELECT * FROM audit_logs WHERE target_type = ? AND target_id = ?
	// AND tenant_id = ? (from context)
	// AND ... (additional filter conditions)
	// ORDER BY created_at DESC

	return []*models.AuditLog{}, nil
}

// ListByActor retrieves all audit logs by a specific actor
func (r *auditRepository) ListByActor(ctx context.Context, actorID string, filter AuditFilter) ([]*models.AuditLog, error) {
	if actorID == "" {
		return nil, stderrors.New("actor ID is required")
	}

	// SELECT * FROM audit_logs WHERE actor_id = ?
	// AND tenant_id = ? (from context)
	// AND ... (additional filter conditions)
	// ORDER BY created_at DESC

	return []*models.AuditLog{}, nil
}

// ExportForAccountant generates a CSV export for accounting purposes
// This includes all audit logs for a tenant within a date range
func (r *auditRepository) ExportForAccountant(ctx context.Context, tenantID string, startDate, endDate time.Time) ([]byte, error) {
	if tenantID == "" {
		return nil, apperrors.ErrInvalidTenantID
	}

	// Fetch audit logs for the date range
	// SELECT * FROM audit_logs
	// WHERE tenant_id = ?
	// AND created_at >= ? AND created_at <= ?
	// ORDER BY created_at ASC
	//
	// Then convert to CSV format:
	// timestamp,actor,action,target,details,success

	// Example CSV format:
	// 2026-01-20T10:15:30Z,John Doe,invoice.created,invoice:INV-001,"{""customer"":""ACME Corp""}",true
	// 2026-01-20T10:16:45Z,Jane Smith,invoice.sent,invoice:INV-001,"{""recipient"":""12345678901""}",true

	return []byte("timestamp,actor,action,target,details,success\n"), nil
}

// VerifyImmutability is a diagnostic function that checks if the audit log table
// is properly configured for immutability (useful for testing/verification)
func (r *auditRepository) VerifyImmutability(ctx context.Context) error {
	// In a real implementation, this would:
	// 1. Check if UPDATE/DELETE permissions are revoked
	// 2. Verify immutability rules/triggers are in place
	// 3. Return an error if any immutability check fails

	// For now, this is a placeholder that always succeeds
	return nil
}
