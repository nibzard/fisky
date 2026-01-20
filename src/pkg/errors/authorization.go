package errors

import "fmt"

// Authorization-related errors

// ErrAccessDenied is returned when a user lacks permission for an action
type ErrAccessDenied struct {
	Action    string // e.g., "create_invoice", "delete_tenant"
	Resource  string // e.g., "invoice", "tenant"
	Reason    string // optional detailed reason
}

func (e *ErrAccessDenied) Error() string {
	if e.Reason != "" {
		return fmt.Sprintf("access denied to %s %s: %s", e.Action, e.Resource, e.Reason)
	}
	return fmt.Sprintf("access denied: insufficient permissions for %s %s", e.Action, e.Resource)
}

func (e *ErrAccessDenied) Is(target error) bool {
	_, ok := target.(*ErrAccessDenied)
	return ok
}

// ErrTenantAccessDenied is returned when a user tries to access a tenant they don't belong to
type ErrTenantAccessDenied struct {
	TenantID string
	UserID   string
}

func (e *ErrTenantAccessDenied) Error() string {
	return fmt.Sprintf("user %s does not have access to tenant %s", e.UserID, e.TenantID)
}

func (e *ErrTenantAccessDenied) Is(target error) bool {
	_, ok := target.(*ErrTenantAccessDenied)
	return ok
}

// ErrInvalidRole is returned when an invalid role is specified
type ErrInvalidRole struct {
	Role string
}

func (e *ErrInvalidRole) Error() string {
	return fmt.Sprintf("invalid role: %s", e.Role)
}

func (e *ErrInvalidRole) Is(target error) bool {
	_, ok := target.(*ErrInvalidRole)
	return ok
}

// ErrRoleRequired is returned when a role is required but not provided
type ErrRoleRequired struct{}

func (e *ErrRoleRequired) Error() string {
	return "role is required"
}

func (e *ErrRoleRequired) Is(target error) bool {
	_, ok := target.(*ErrRoleRequired)
	return ok
}

// ErrPermissionOverrideNotAllowed is returned when an accountant tries to override permissions
type ErrPermissionOverrideNotAllowed struct {
	Permission string
}

func (e *ErrPermissionOverrideNotAllowed) Error() string {
	return fmt.Sprintf("permission override not allowed for %s: accountants have fixed read-only access", e.Permission)
}

func (e *ErrPermissionOverrideNotAllowed) Is(target error) bool {
	_, ok := target.(*ErrPermissionOverrideNotAllowed)
	return ok
}

// ErrCannotModifyAccountant is returned when a non-owner tries to modify accountant permissions
type ErrCannotModifyAccountant struct {
	ActorRole  string
	TargetRole string
}

func (e *ErrCannotModifyAccountant) Error() string {
	return fmt.Sprintf("%s cannot modify %s permissions: only owners can manage accountants", e.ActorRole, e.TargetRole)
}

func (e *ErrCannotModifyAccountant) Is(target error) bool {
	_, ok := target.(*ErrCannotModifyAccountant)
	return ok
}
