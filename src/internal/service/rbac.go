package service

import (
	"context"
	"fmt"
	"fisky/src/internal/models"
	apperrors "fisky/src/pkg/errors"
)

// RBACService handles role-based access control and permission checks
type RBACService struct {
	tenantUserRepo TenantUserRepository
}

// TenantUserRepository defines the data access for tenant-user relationships
type TenantUserRepository interface {
	GetByTenantAndUser(ctx context.Context, tenantID, userID string) (*models.TenantUser, error)
	ListByTenant(ctx context.Context, tenantID string) ([]*models.TenantUser, error)
}

// NewRBACService creates a new RBAC service
func NewRBACService(tenantUserRepo TenantUserRepository) *RBACService {
	return &RBACService{
		tenantUserRepo: tenantUserRepo,
	}
}

// Permission represents a specific permission that can be checked
type Permission string

const (
	// Invoice permissions
	PermissionCreateInvoices Permission = "create_invoices"
	PermissionSendInvoices   Permission = "send_invoices"
	PermissionAcceptInvoices Permission = "accept_invoices"

	// Export permissions
	PermissionExport Permission = "export"

	// User management permissions
	PermissionInviteUsers Permission = "invite_users"

	// Accountant management permissions
	PermissionManageAccountants Permission = "manage_accountants"
)

// AccessRequest contains information needed to check access
type AccessRequest struct {
	TenantID   string
	UserID     string
	Permission Permission
}

// HasPermission checks if a user has a specific permission for a tenant
func (s *RBACService) HasPermission(ctx context.Context, req AccessRequest) (bool, error) {
	// Get the tenant-user relationship
	tenantUser, err := s.tenantUserRepo.GetByTenantAndUser(ctx, req.TenantID, req.UserID)
	if err != nil {
		// If not found, user doesn't have access to this tenant
		return false, &apperrors.ErrTenantAccessDenied{
			TenantID: req.TenantID,
			UserID:   req.UserID,
		}
	}

	// Check if the relationship is active
	if tenantUser.Status != models.TenantUserStatusActive {
		return false, &apperrors.ErrAccessDenied{
			Action:   string(req.Permission),
			Resource: "tenant",
			Reason:   fmt.Sprintf("user-tenant relationship status is %s", tenantUser.Status),
		}
	}

	// Get the effective permission value
	return s.getPermissionValue(tenantUser, req.Permission), nil
}

// RequirePermission checks permission and returns an error if not granted
func (s *RBACService) RequirePermission(ctx context.Context, req AccessRequest) error {
	hasPermission, err := s.HasPermission(ctx, req)
	if err != nil {
		return err
	}
	if !hasPermission {
		return &apperrors.ErrAccessDenied{
			Action:   string(req.Permission),
			Resource: "tenant",
		}
	}
	return nil
}

// HasAnyRole checks if a user has any of the specified roles for a tenant
func (s *RBACService) HasAnyRole(ctx context.Context, tenantID, userID string, roles []models.Role) (bool, error) {
	tenantUser, err := s.tenantUserRepo.GetByTenantAndUser(ctx, tenantID, userID)
	if err != nil {
		return false, &apperrors.ErrTenantAccessDenied{
			TenantID: tenantID,
			UserID:   userID,
		}
	}

	if tenantUser.Status != models.TenantUserStatusActive {
		return false, nil
	}

	for _, role := range roles {
		if tenantUser.Role == role {
			return true, nil
		}
	}
	return false, nil
}

// RequireRole checks if a user has a specific role and returns an error if not
func (s *RBACService) RequireRole(ctx context.Context, tenantID, userID string, role models.Role) error {
	hasRole, err := s.HasAnyRole(ctx, tenantID, userID, []models.Role{role})
	if err != nil {
		return err
	}
	if !hasRole {
		return &apperrors.ErrAccessDenied{
			Action:   "access",
			Resource: "tenant",
			Reason:   fmt.Sprintf("requires %s role", role),
		}
	}
	return nil
}

// CanMutate checks if a user can perform write operations (accountants are read-only)
func (s *RBACService) CanMutate(ctx context.Context, tenantID, userID string) (bool, error) {
	tenantUser, err := s.tenantUserRepo.GetByTenantAndUser(ctx, tenantID, userID)
	if err != nil {
		return false, &apperrors.ErrTenantAccessDenied{
			TenantID: tenantID,
			UserID:   userID,
		}
	}

	return tenantUser.CanMutate(), nil
}

// RequireMutateAccess checks if a user can perform write operations and returns an error if not
func (s *RBACService) RequireMutateAccess(ctx context.Context, tenantID, userID string) error {
	canMutate, err := s.CanMutate(ctx, tenantID, userID)
	if err != nil {
		return err
	}
	if !canMutate {
		return &apperrors.ErrAccessDenied{
			Action:   "mutate",
			Resource: "tenant",
			Reason:   "accountant role is read-only",
		}
	}
	return nil
}

// GetRole returns the user's role for a tenant
func (s *RBACService) GetRole(ctx context.Context, tenantID, userID string) (models.Role, error) {
	tenantUser, err := s.tenantUserRepo.GetByTenantAndUser(ctx, tenantID, userID)
	if err != nil {
		return "", &apperrors.ErrTenantAccessDenied{
			TenantID: tenantID,
			UserID:   userID,
		}
	}

	return tenantUser.Role, nil
}

// CanManageAccountants checks if a user can manage accountant roles
// Only owners can manage accountants
func (s *RBACService) CanManageAccountants(ctx context.Context, tenantID, userID string) (bool, error) {
	return s.HasAnyRole(ctx, tenantID, userID, []models.Role{models.RoleOwner})
}

// RequireCanManageAccountants checks if the user can manage accountants
func (s *RBACService) RequireCanManageAccountants(ctx context.Context, tenantID, userID string, actorRole models.Role) error {
	canManage, err := s.CanManageAccountants(ctx, tenantID, userID)
	if err != nil {
		return err
	}
	if !canManage {
		return &apperrors.ErrCannotModifyAccountant{
			ActorRole:  string(actorRole),
			TargetRole: string(models.RoleAccountant),
		}
	}
	return nil
}

// ValidateRoleChange checks if a role change is allowed
func (s *RBACService) ValidateRoleChange(ctx context.Context, tenantID, actorUserID, targetUserID string, newRole models.Role) error {
	// Get actor's tenant-user relationship
	actorTU, err := s.tenantUserRepo.GetByTenantAndUser(ctx, tenantID, actorUserID)
	if err != nil {
		return &apperrors.ErrTenantAccessDenied{
			TenantID: tenantID,
			UserID:   actorUserID,
		}
	}

	// Only owners can change roles
	if actorTU.Role != models.RoleOwner {
		return &apperrors.ErrAccessDenied{
			Action:   "change_role",
			Resource: "user",
			Reason:   "only owners can change user roles",
		}
	}

	// Get target's current role
	targetTU, err := s.tenantUserRepo.GetByTenantAndUser(ctx, tenantID, targetUserID)
	if err != nil {
		return &apperrors.ErrTenantAccessDenied{
			TenantID: tenantID,
			UserID:   targetUserID,
		}
	}

	// Prevent removing last owner (business rule: at least one owner must remain)
	if targetTU.Role == models.RoleOwner && newRole != models.RoleOwner {
		// Check if there are other owners
		allUsers, err := s.tenantUserRepo.ListByTenant(ctx, tenantID)
		if err != nil {
			return err
		}

		ownerCount := 0
		for _, u := range allUsers {
			if u.Status == models.TenantUserStatusActive && u.Role == models.RoleOwner {
				ownerCount++
			}
		}

		if ownerCount <= 1 {
			return &apperrors.ErrAccessDenied{
				Action:   "change_role",
				Resource: "user",
				Reason:   "cannot remove last owner: at least one owner must remain",
			}
		}
	}

	return nil
}

// GetEffectivePermissions returns all effective permissions for a user in a tenant
func (s *RBACService) GetEffectivePermissions(ctx context.Context, tenantID, userID string) (map[string]bool, error) {
	tenantUser, err := s.tenantUserRepo.GetByTenantAndUser(ctx, tenantID, userID)
	if err != nil {
		return nil, &apperrors.ErrTenantAccessDenied{
			TenantID: tenantID,
			UserID:   userID,
		}
	}

	if tenantUser.Status != models.TenantUserStatusActive {
		return map[string]bool{}, nil
	}

	permissions := make(map[string]bool)
	defaultPerms := models.DefaultRolePermissions(tenantUser.Role)

	for perm, value := range defaultPerms {
		// Check if there's a custom override
		var customValue *bool
		switch perm {
		case "can_create_invoices":
			customValue = tenantUser.CanCreateInvoices
		case "can_send_invoices":
			customValue = tenantUser.CanSendInvoices
		case "can_accept_invoices":
			customValue = tenantUser.CanAcceptInvoices
		case "can_export":
			customValue = tenantUser.CanExport
		case "can_invite_users":
			customValue = tenantUser.CanInviteUsers
		case "can_manage_accountants":
			customValue = tenantUser.CanManageAccountants
		}

		if customValue != nil {
			permissions[perm] = *customValue
		} else {
			permissions[perm] = value
		}
	}

	return permissions, nil
}

// getPermissionValue returns the effective value for a permission
func (s *RBACService) getPermissionValue(tenantUser *models.TenantUser, permission Permission) bool {
	defaultPerms := models.DefaultRolePermissions(tenantUser.Role)
	var defaultValue bool
	var customValue *bool

	switch permission {
	case PermissionCreateInvoices:
		defaultValue = defaultPerms["can_create_invoices"]
		customValue = tenantUser.CanCreateInvoices
	case PermissionSendInvoices:
		defaultValue = defaultPerms["can_send_invoices"]
		customValue = tenantUser.CanSendInvoices
	case PermissionAcceptInvoices:
		defaultValue = defaultPerms["can_accept_invoices"]
		customValue = tenantUser.CanAcceptInvoices
	case PermissionExport:
		defaultValue = defaultPerms["can_export"]
		customValue = tenantUser.CanExport
	case PermissionInviteUsers:
		defaultValue = defaultPerms["can_invite_users"]
		customValue = tenantUser.CanInviteUsers
	case PermissionManageAccountants:
		defaultValue = defaultPerms["can_manage_accountants"]
		customValue = tenantUser.CanManageAccountants
	default:
		return false
	}

	// Accountants cannot have write permissions overridden
	if tenantUser.Role == models.RoleAccountant {
		// For write permissions, always return false for accountants
		if permission == PermissionCreateInvoices ||
			permission == PermissionSendInvoices ||
			permission == PermissionAcceptInvoices ||
			permission == PermissionInviteUsers ||
			permission == PermissionManageAccountants {
			return false
		}
	}

	// Use custom value if set, otherwise use default
	if customValue != nil {
		return *customValue
	}
	return defaultValue
}

// ValidateCustomPermissions validates that custom permissions don't violate role constraints
func (s *RBACService) ValidateCustomPermissions(role models.Role, customPerms map[string]*bool) error {
	// Accountants cannot have write permissions enabled
	if role == models.RoleAccountant {
		writePerms := []string{
			"can_create_invoices",
			"can_send_invoices",
			"can_accept_invoices",
			"can_invite_users",
			"can_manage_accountants",
		}

		for _, perm := range writePerms {
			if val, ok := customPerms[perm]; ok && val != nil && *val {
				return &apperrors.ErrPermissionOverrideNotAllowed{Permission: perm}
			}
		}
	}

	// Admins cannot manage accountants
	if role == models.RoleAdmin {
		if val, ok := customPerms["can_manage_accountants"]; ok && val != nil && *val {
			return &apperrors.ErrPermissionOverrideNotAllowed{Permission: "can_manage_accountants"}
		}
	}

	return nil
}
