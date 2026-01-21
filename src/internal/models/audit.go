package models

import (
	"time"
)

// AuditLog represents an immutable append-only log of all material actions
// This is required for compliance and accountability
type AuditLog struct {
	ID        string    `json:"id" db:"id"`

	// Who performed the action
	ActorID   string    `json:"actor_id" db:"actor_id"`   // User ID
	ActorName string    `json:"actor_name" db:"actor_name"` // Cached name for display
	TenantID  string    `json:"tenant_id" db:"tenant_id"` // Tenant context

	// What was done
	Action    AuditAction `json:"action" db:"action"`
	TargetType string     `json:"target_type" db:"target_type"` // e.g., "invoice", "tenant", "user"
	TargetID   string     `json:"target_id" db:"target_id"`

	// Details about the action
	Details   map[string]interface{} `json:"details,omitempty" db:"details"`
	IPAddress string                  `json:"ip_address,omitempty" db:"ip_address"`
	UserAgent string                  `json:"user_agent,omitempty" db:"user_agent"`

	// State change tracking (for critical entities)
	BeforeState map[string]interface{} `json:"before_state,omitempty" db:"before_state"`
	AfterState  map[string]interface{} `json:"after_state,omitempty" db:"after_state"`

	// Result
	Success bool   `json:"success" db:"success"`
	Error   string `json:"error,omitempty" db:"error"`

	// Metadata
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// AuditAction represents the type of action being audited
type AuditAction string

const (
	// Tenant actions
	AuditActionTenantCreated   AuditAction = "tenant.created"
	AuditActionTenantUpdated   AuditAction = "tenant.updated"
	AuditActionTenantSuspended AuditAction = "tenant.suspended"
	AuditActionTenantDeleted   AuditAction = "tenant.deleted"

	// User actions
	AuditActionUserCreated       AuditAction = "user.created"
	AuditActionUserInvited       AuditAction = "user.invited"
	AuditActionUserAccepted      AuditAction = "user.accepted"
	AuditActionUserRevoked       AuditAction = "user.revoked"
	AuditActionUserDeleted       AuditAction = "user.deleted"
	AuditActionUserLogin         AuditAction = "user.login"
	AuditActionUserLogout        AuditAction = "user.logout"
	AuditActionPasswordChanged   AuditAction = "user.password_changed"

	// Invoice actions
	AuditActionInvoiceCreated        AuditAction = "invoice.created"
	AuditActionInvoiceUpdated        AuditAction = "invoice.updated"
	AuditActionInvoiceDeleted        AuditAction = "invoice.deleted"
	AuditActionInvoiceSent           AuditAction = "invoice.sent"
	AuditActionInvoiceReceived       AuditAction = "invoice.received"
	AuditActionInvoiceAccepted       AuditAction = "invoice.accepted"
	AuditActionInvoiceRejected       AuditAction = "invoice.rejected"
	AuditActionInvoiceFallback       AuditAction = "invoice.fallback"
	AuditActionInvoiceFallbackIssued AuditAction = "invoice.fallback_issued"
	AuditActionInvoiceConvertedToERacun AuditAction = "invoice.converted_to_eracun"

	// Fiscalization actions
	AuditActionFiscalizationSubmitted AuditAction = "fiscalization.submitted"
	AuditActionFiscalizationAccepted  AuditAction = "fiscalization.accepted"
	AuditActionFiscalizationRejected  AuditAction = "fiscalization.rejected"
	AuditActionFiscalizationScheduled AuditAction = "fiscalization.scheduled"
	AuditActionFiscalizationSLABreach AuditAction = "fiscalization.sla_breach"

	// Reporting actions
	AuditActionReportRejectionGenerated AuditAction = "report.rejection_generated"
	AuditActionReportPaymentGenerated   AuditAction = "report.payment_generated"
	AuditActionReportSubmitted          AuditAction = "report.submitted"
	AuditActionReportQueued             AuditAction = "report.queued"

	// Export actions
	AuditActionExportCreated   AuditAction = "export.created"
	AuditActionExportGenerated AuditAction = "export.generated"
	AuditActionExportDownloaded AuditAction = "export.downloaded"
	AuditActionExportDeleted   AuditAction = "export.deleted"

	// Catalog actions
	AuditActionCatalogCreated AuditAction = "catalog.created"
	AuditActionCatalogUpdated AuditAction = "catalog.updated"
	AuditActionCatalogDeleted AuditAction = "catalog.deleted"

	// Customer actions
	AuditActionCustomerCreated  AuditAction = "customer.created"
	AuditActionCustomerUpdated  AuditAction = "customer.updated"
	AuditActionCustomerDeleted  AuditAction = "customer.deleted"
	AuditActionCustomerActivated AuditAction = "customer.activated"
	AuditActionCustomerSuspended AuditAction = "customer.suspended"

	// Configuration actions
	AuditActionConfigUpdated AuditAction = "config.updated"
	AuditActionCertificateRotated AuditAction = "certificate.rotated"

	// Bank statement actions
	AuditActionBankStatementIngested AuditAction = "bank_statement.ingested"
	AuditActionBankAccountLinked    AuditAction = "bank_account.linked"
	AuditActionBankAccountUnlinked  AuditAction = "bank_account.unlinked"

	// Payment matching actions
	AuditActionPaymentMatched    AuditAction = "payment.matched"
	AuditActionPaymentRecorded   AuditAction = "payment.recorded"
	AuditActionPaymentMatchRejected AuditAction = "payment.match_rejected"

	// B2G (Business-to-Government) actions
	AuditActionB2GInvoiceSent          AuditAction = "b2g.invoice.sent"
	AuditActionB2GInvoiceSendFailed     AuditAction = "b2g.invoice.send_failed"
	AuditActionB2GRegistrationCreated   AuditAction = "b2g.registration.created"
	AuditActionB2GWorkflowStarted       AuditAction = "b2g.workflow.started"
	AuditActionB2GWorkflowConfigured    AuditAction = "b2g.workflow.configured"
	AuditActionB2GConnectionTestPassed  AuditAction = "b2g.connection_test.passed"
	AuditActionB2GDocumentUploaded      AuditAction = "b2g.document.uploaded"
	AuditActionB2GDocumentsUploadedToOSPD AuditAction = "b2g.documents.uploaded_to_ospd"
	AuditActionB2GRegistrationCompleted AuditAction = "b2g.registration.completed"
)

// AuditEntry represents a simplified view for export
type AuditEntry struct {
	Timestamp time.Time              `json:"timestamp"`
	Actor     string                 `json:"actor"`
	Action    string                 `json:"action"`
	Target    string                 `json:"target"`
	Details   map[string]interface{} `json:"details,omitempty"`
	Success   bool                   `json:"success"`
}

// ToEntry converts AuditLog to AuditEntry for export
func (a *AuditLog) ToEntry() AuditEntry {
	target := a.TargetType
	if a.TargetID != "" {
		target += ":" + a.TargetID
	}

	return AuditEntry{
		Timestamp: a.CreatedAt,
		Actor:     a.ActorName,
		Action:    string(a.Action),
		Target:    target,
		Details:   a.Details,
		Success:   a.Success,
	}
}
