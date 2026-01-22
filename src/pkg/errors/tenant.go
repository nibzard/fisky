package errors

import (
	"errors"
	"fmt"
)

var (
	// Tenant errors
	ErrTenantNotFound  = errors.New("tenant not found")
	ErrTenantInactive  = errors.New("tenant is inactive")
	ErrTenantDeleted   = errors.New("tenant is deleted")
	ErrTenantExists    = errors.New("tenant with this OIB already exists")
	ErrInvalidTenantID = errors.New("invalid tenant ID")

	// User errors
	ErrUserNotFound       = errors.New("user not found")
	ErrUserExists         = errors.New("user with this email already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")

	// TenantUser (membership) errors
	ErrNotMemberOfTenant    = errors.New("user is not a member of this tenant")
	ErrMembershipPending    = errors.New("membership is pending acceptance")
	ErrMembershipRevoked    = errors.New("membership has been revoked")
	ErrAlreadyMember        = errors.New("user is already a member of this tenant")
	ErrInvalidRole          = errors.New("invalid role")
	ErrOwnerRequired        = errors.New("at least one owner is required")
	ErrLastOwnerCannotLeave = errors.New("last owner cannot leave the tenant")

	// Authorization errors
	ErrUnauthorized = errors.New("unauthorized access")
	ErrForbidden    = errors.New("access forbidden")
	ErrReadOnlyRole = errors.New("accountant role is read-only")

	// Isolation errors (security critical)
	ErrCrossTenantAccess = errors.New("attempted cross-tenant access detected")
	ErrTenantMismatch    = errors.New("tenant ID mismatch")
)

// ErrMissingTenantContext is returned when tenant context is required but absent.
type ErrMissingTenantContext struct {
	Reason string
}

func (e *ErrMissingTenantContext) Error() string {
	if e.Reason != "" {
		return fmt.Sprintf("tenant context missing: %s", e.Reason)
	}
	return "tenant context missing"
}

func (e *ErrMissingTenantContext) Unwrap() error {
	return ErrUnauthorized
}

func (e *ErrMissingTenantContext) Is(target error) bool {
	_, ok := target.(*ErrMissingTenantContext)
	return ok
}

// NewMissingTenantContextError creates a new missing-tenant-context error.
func NewMissingTenantContextError(reason string) *ErrMissingTenantContext {
	return &ErrMissingTenantContext{Reason: reason}
}

// IsMissingTenantContext checks if an error is a missing-tenant-context error.
func IsMissingTenantContext(err error) bool {
	_, ok := err.(*ErrMissingTenantContext)
	return ok
}

// TenantError wraps an error with tenant context
type TenantError struct {
	Err      error
	TenantID string
	Context  string
}

func (e *TenantError) Error() string {
	return fmt.Sprintf("tenant %s: %s: %v", e.TenantID, e.Context, e.Err)
}

func (e *TenantError) Unwrap() error {
	return e.Err
}

// NewTenantError creates a new tenant-scoped error
func NewTenantError(tenantID, context string, err error) *TenantError {
	return &TenantError{
		TenantID: tenantID,
		Context:  context,
		Err:      err,
	}
}

// IsTenantError checks if an error is a TenantError
func IsTenantError(err error) bool {
	_, ok := err.(*TenantError)
	return ok
}
