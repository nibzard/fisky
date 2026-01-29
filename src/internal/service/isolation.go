package service

import (
	"context"
	"fisky/src/internal/models"
	"fisky/src/pkg/errors"
)

// IsolationService enforces tenant isolation at the service layer
// This is a critical security component that prevents cross-tenant data access
type IsolationService struct {
	tenantRepo TenantRepository
}

// NewIsolationService creates a new isolation service
func NewIsolationService(tenantRepo TenantRepository) *IsolationService {
	return &IsolationService{
		tenantRepo: tenantRepo,
	}
}

// TenantContext represents the tenant context for a request
type TenantContext struct {
	TenantID string
	UserID   string
	UserName string
	Role     models.Role
}

// ContextKey is used for storing tenant context in the request context
type ContextKey string

const (
	TenantContextKey ContextKey = "tenant"
	UserContextKey   ContextKey = "user"
)

// WithTenantContext adds tenant context to a context
func WithTenantContext(ctx context.Context, tc *TenantContext) context.Context {
	return context.WithValue(ctx, TenantContextKey, tc)
}

// GetTenantContext retrieves tenant context from a context
func GetTenantContext(ctx context.Context) (*TenantContext, bool) {
	tc, ok := ctx.Value(TenantContextKey).(*TenantContext)
	return tc, ok
}

// RequireTenantContext retrieves tenant context or returns an error
// Use this for operations that must have tenant context
func RequireTenantContext(ctx context.Context) (*TenantContext, error) {
	tc, ok := GetTenantContext(ctx)
	if !ok || tc == nil {
		return nil, errors.NewMissingTenantContextError("required for tenant isolation")
	}
	return tc, nil
}

// ValidateTenantAccess validates that the request tenant ID matches the context tenant ID
// This is the primary defense against IDOR (Insecure Direct Object Reference) attacks
func (s *IsolationService) ValidateTenantAccess(ctx context.Context, requestedTenantID string) error {
	tc, err := RequireTenantContext(ctx)
	if err != nil {
		return err
	}

	// Verify tenant is active
	if err := s.tenantRepo.CheckActive(ctx, tc.TenantID); err != nil {
		return err
	}

	// Check for cross-tenant access attempt
	if tc.TenantID != requestedTenantID {
		return errors.NewIsolationViolation(
			tc.TenantID,
			requestedTenantID,
			"unknown",
			"unknown",
			"tenant_id mismatch",
		)
	}

	return nil
}

// ValidateResourceAccess validates that a resource belongs to the tenant in context
func (s *IsolationService) ValidateResourceAccess(
	ctx context.Context,
	resourceTenantID string,
	resourceType string,
	resourceID string,
) error {
	tc, err := RequireTenantContext(ctx)
	if err != nil {
		return err
	}

	// Check for cross-tenant resource access attempt
	if tc.TenantID != resourceTenantID {
		return errors.NewIsolationViolation(
			tc.TenantID,
			resourceTenantID,
			resourceType,
			resourceID,
			"cross-tenant resource access",
		)
	}

	return nil
}

// CheckPermission checks if the user has the required permission for an action
func (s *IsolationService) CheckPermission(
	ctx context.Context,
	permission string,
) error {
	tc, err := RequireTenantContext(ctx)
	if err != nil {
		return err
	}

	// Get default permissions for role
	defaultPerms := models.DefaultRolePermissions(tc.Role)
	hasPermission, exists := defaultPerms[permission]
	if !exists {
		// Unknown permission - conservative approach: deny
		return errors.ErrForbidden
	}

	if !hasPermission {
		return errors.ErrForbidden
	}

	return nil
}

// IsReadOnly checks if the user has read-only access (accountant role)
func (s *IsolationService) IsReadOnly(ctx context.Context) (bool, error) {
	tc, err := RequireTenantContext(ctx)
	if err != nil {
		return false, err
	}
	return tc.Role == models.RoleAccountant, nil
}

// RequireWriteAccess ensures the user can perform write operations
func (s *IsolationService) RequireWriteAccess(ctx context.Context) error {
	isReadOnly, err := s.IsReadOnly(ctx)
	if err != nil {
		return err
	}
	if isReadOnly {
		return errors.ErrReadOnlyRole
	}
	return nil
}

// IsOwner checks if the user is an owner
func (s *IsolationService) IsOwner(ctx context.Context) (bool, error) {
	tc, err := RequireTenantContext(ctx)
	if err != nil {
		return false, err
	}
	return tc.Role == models.RoleOwner, nil
}

// IsAdmin checks if the user is an admin or owner
func (s *IsolationService) IsAdmin(ctx context.Context) (bool, error) {
	tc, err := RequireTenantContext(ctx)
	if err != nil {
		return false, err
	}
	return tc.Role == models.RoleOwner || tc.Role == models.RoleAdmin, nil
}
