package models

import (
	"time"
)

// User represents an individual user who can access one or more tenants
type User struct {
	ID        string    `json:"id" db:"id"`
	Email     string    `json:"email" db:"email"`
	PasswordHash string `json:"-" db:"password_hash"` // Never expose in JSON
	Name      string    `json:"name" db:"name"`

	// Metadata
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt     *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
	LastLoginAt   *time.Time `json:"last_login_at,omitempty" db:"last_login_at"`
}

// Role represents the access level a user has within a tenant
type Role string

const (
	RoleOwner      Role = "owner"      // Full access, can manage settings, users, accountants
	RoleAdmin      Role = "admin"      // Full access except deleting tenant, managing accountants
	RoleUser       Role = "user"       // Can create/edit invoices, handle inbox actions
	RoleAccountant Role = "accountant" // Read-only access, can export (no mutation by default)
)

// TenantUser represents the many-to-many relationship between Users and Tenants
type TenantUser struct {
	ID        string    `json:"id" db:"id"`
	TenantID  string    `json:"tenant_id" db:"tenant_id"`
	UserID    string    `json:"user_id" db:"user_id"`
	Role      Role      `json:"role" db:"role"`

	// Permissions (optional: for fine-grained control)
	// Can override default role permissions
	CanCreateInvoices     *bool `json:"can_create_invoices,omitempty" db:"can_create_invoices"`
	CanSendInvoices       *bool `json:"can_send_invoices,omitempty" db:"can_send_invoices"`
	CanAcceptInvoices     *bool `json:"can_accept_invoices,omitempty" db:"can_accept_invoices"`
	CanExport             *bool `json:"can_export,omitempty" db:"can_export"`
	CanInviteUsers        *bool `json:"can_invite_users,omitempty" db:"can_invite_users"`
	CanManageAccountants  *bool `json:"can_manage_accountants,omitempty" db:"can_manage_accountants"`

	// Invitation tracking (for accountants and invited users)
	InvitedBy    string     `json:"invited_by,omitempty" db:"invited_by"`    // User ID who invited
	InvitedAt    *time.Time `json:"invited_at,omitempty" db:"invited_at"`
	AcceptedAt   *time.Time `json:"accepted_at,omitempty" db:"accepted_at"`

	// Status
	Status TenantUserStatus `json:"status" db:"status"`

	// Metadata
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

// TenantUserStatus represents the status of a user-tenant relationship
type TenantUserStatus string

const (
	TenantUserStatusPending  TenantUserStatus = "pending"  // Invited but not yet accepted
	TenantUserStatusActive   TenantUserStatus = "active"   // Active member
	TenantUserStatusRevoked  TenantUserStatus = "revoked"  // Access revoked
)

// IsOwner returns true if the user has owner role
func (tu *TenantUser) IsOwner() bool {
	return tu.Role == RoleOwner
}

// IsAdmin returns true if the user has admin role
func (tu *TenantUser) IsAdmin() bool {
	return tu.Role == RoleAdmin
}

// IsAccountant returns true if the user has accountant role
func (tu *TenantUser) IsAccountant() bool {
	return tu.Role == RoleAccountant
}

// CanMutulate returns true if the user can perform write operations
// Accountants are read-only by default
func (tu *TenantUser) CanMutate() bool {
	if tu.Role == RoleAccountant {
		return false
	}
	return tu.Status == TenantUserStatusActive
}

// GetPermission returns the effective permission value
// If the custom permission is set, use it; otherwise use default based on role
func (tu *TenantUser) GetPermission(defaultGetter func(Role) bool, custom *bool) bool {
	if custom != nil {
		return *custom
	}
	return defaultGetter(tu.Role)
}

// DefaultRolePermissions returns the default permissions for each role
func DefaultRolePermissions(role Role) map[string]bool {
	switch role {
	case RoleOwner:
		return map[string]bool{
			"can_create_invoices":    true,
			"can_send_invoices":      true,
			"can_accept_invoices":    true,
			"can_export":             true,
			"can_invite_users":       true,
			"can_manage_accountants": true,
		}
	case RoleAdmin:
		return map[string]bool{
			"can_create_invoices":    true,
			"can_send_invoices":      true,
			"can_accept_invoices":    true,
			"can_export":             true,
			"can_invite_users":       true,
			"can_manage_accountants": false,
		}
	case RoleUser:
		return map[string]bool{
			"can_create_invoices":    true,
			"can_send_invoices":      true,
			"can_accept_invoices":    true,
			"can_export":             false,
			"can_invite_users":       false,
			"can_manage_accountants": false,
		}
	case RoleAccountant:
		return map[string]bool{
			"can_create_invoices":    false,
			"can_send_invoices":      false,
			"can_accept_invoices":    false,
			"can_export":             true,
			"can_invite_users":       false,
			"can_manage_accountants": false,
		}
	default:
		return map[string]bool{}
	}
}
