package service

import (
	"context"
	stderrors "errors"
	"fisky/src/internal/models"
	"fisky/src/pkg/errors"
	"testing"
	"time"
)

// Fixed time for consistent test results
var fixedTime = time.Date(2026, 1, 20, 12, 0, 0, 0, time.UTC)

// mockTenantUserRepo is a mock implementation for testing
type mockTenantUserRepo struct {
	users map[string]map[string]*models.TenantUser // tenantID -> userID -> TenantUser
}

func newMockTenantUserRepo() *mockTenantUserRepo {
	return &mockTenantUserRepo{
		users: make(map[string]map[string]*models.TenantUser),
	}
}

func (m *mockTenantUserRepo) AddUser(tenantID, userID string, role models.Role, status models.TenantUserStatus) *models.TenantUser {
	if m.users[tenantID] == nil {
		m.users[tenantID] = make(map[string]*models.TenantUser)
	}
	tu := &models.TenantUser{
		ID:        tenantID + "-" + userID,
		TenantID:  tenantID,
		UserID:    userID,
		Role:      role,
		Status:    status,
		CreatedAt: fixedTime,
		UpdatedAt: fixedTime,
	}
	m.users[tenantID][userID] = tu
	return tu
}

func (m *mockTenantUserRepo) GetByTenantAndUser(_ context.Context, tenantID, userID string) (*models.TenantUser, error) {
	if m.users[tenantID] == nil {
		return nil, &errors.ErrTenantAccessDenied{TenantID: tenantID, UserID: userID}
	}
	tu, ok := m.users[tenantID][userID]
	if !ok {
		return nil, &errors.ErrTenantAccessDenied{TenantID: tenantID, UserID: userID}
	}
	return tu, nil
}

func (m *mockTenantUserRepo) ListByTenant(_ context.Context, tenantID string) ([]*models.TenantUser, error) {
	if m.users[tenantID] == nil {
		return []*models.TenantUser{}, nil
	}
	var result []*models.TenantUser
	for _, tu := range m.users[tenantID] {
		result = append(result, tu)
	}
	return result, nil
}

func TestRBACService_HasPermission_Owner(t *testing.T) {
	ctx := context.Background()
	repo := newMockTenantUserRepo()
	svc := NewRBACService(repo)

	tenantID := "tenant-1"
	userID := "user-owner"

	repo.AddUser(tenantID, userID, models.RoleOwner, models.TenantUserStatusActive)

	tests := []struct {
		name      string
		permission Permission
		want      bool
	}{
		{"owner can create invoices", PermissionCreateInvoices, true},
		{"owner can send invoices", PermissionSendInvoices, true},
		{"owner can accept invoices", PermissionAcceptInvoices, true},
		{"owner can export", PermissionExport, true},
		{"owner can invite users", PermissionInviteUsers, true},
		{"owner can manage accountants", PermissionManageAccountants, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.HasPermission(ctx, AccessRequest{
				TenantID:   tenantID,
				UserID:     userID,
				Permission: tt.permission,
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRBACService_HasPermission_Admin(t *testing.T) {
	ctx := context.Background()
	repo := newMockTenantUserRepo()
	svc := NewRBACService(repo)

	tenantID := "tenant-1"
	userID := "user-admin"

	repo.AddUser(tenantID, userID, models.RoleAdmin, models.TenantUserStatusActive)

	tests := []struct {
		name      string
		permission Permission
		want      bool
	}{
		{"admin can create invoices", PermissionCreateInvoices, true},
		{"admin can send invoices", PermissionSendInvoices, true},
		{"admin can accept invoices", PermissionAcceptInvoices, true},
		{"admin can export", PermissionExport, true},
		{"admin can invite users", PermissionInviteUsers, true},
		{"admin cannot manage accountants", PermissionManageAccountants, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.HasPermission(ctx, AccessRequest{
				TenantID:   tenantID,
				UserID:     userID,
				Permission: tt.permission,
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRBACService_HasPermission_User(t *testing.T) {
	ctx := context.Background()
	repo := newMockTenantUserRepo()
	svc := NewRBACService(repo)

	tenantID := "tenant-1"
	userID := "user-user"

	repo.AddUser(tenantID, userID, models.RoleUser, models.TenantUserStatusActive)

	tests := []struct {
		name      string
		permission Permission
		want      bool
	}{
		{"user can create invoices", PermissionCreateInvoices, true},
		{"user can send invoices", PermissionSendInvoices, true},
		{"user can accept invoices", PermissionAcceptInvoices, true},
		{"user cannot export", PermissionExport, false},
		{"user cannot invite users", PermissionInviteUsers, false},
		{"user cannot manage accountants", PermissionManageAccountants, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.HasPermission(ctx, AccessRequest{
				TenantID:   tenantID,
				UserID:     userID,
				Permission: tt.permission,
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRBACService_HasPermission_Accountant(t *testing.T) {
	ctx := context.Background()
	repo := newMockTenantUserRepo()
	svc := NewRBACService(repo)

	tenantID := "tenant-1"
	userID := "user-accountant"

	repo.AddUser(tenantID, userID, models.RoleAccountant, models.TenantUserStatusActive)

	tests := []struct {
		name      string
		permission Permission
		want      bool
	}{
		{"accountant cannot create invoices", PermissionCreateInvoices, false},
		{"accountant cannot send invoices", PermissionSendInvoices, false},
		{"accountant cannot accept invoices", PermissionAcceptInvoices, false},
		{"accountant can export", PermissionExport, true},
		{"accountant cannot invite users", PermissionInviteUsers, false},
		{"accountant cannot manage accountants", PermissionManageAccountants, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.HasPermission(ctx, AccessRequest{
				TenantID:   tenantID,
				UserID:     userID,
				Permission: tt.permission,
			})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestRBACService_RequirePermission_AccessDenied(t *testing.T) {
	ctx := context.Background()
	repo := newMockTenantUserRepo()
	svc := NewRBACService(repo)

	tenantID := "tenant-1"
	userID := "user-user"

	repo.AddUser(tenantID, userID, models.RoleUser, models.TenantUserStatusActive)

	// User doesn't have export permission
	err := svc.RequirePermission(ctx, AccessRequest{
		TenantID:   tenantID,
		UserID:     userID,
		Permission: PermissionExport,
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var accessErr *errors.ErrAccessDenied
	if !stderrors.As(err, &accessErr) {
		t.Fatalf("expected ErrAccessDenied, got %T", err)
	}
}

func TestRBACService_RequirePermission_TenantAccessDenied(t *testing.T) {
	ctx := context.Background()
	repo := newMockTenantUserRepo()
	svc := NewRBACService(repo)

	// User is not a member of this tenant
	err := svc.RequirePermission(ctx, AccessRequest{
		TenantID:   "tenant-unknown",
		UserID:     "user-unknown",
		Permission: PermissionCreateInvoices,
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var tenantErr *errors.ErrTenantAccessDenied
	if !stderrors.As(err, &tenantErr) {
		t.Fatalf("expected ErrTenantAccessDenied, got %T", err)
	}
}

func TestRBACService_CanMutate_Accountant(t *testing.T) {
	ctx := context.Background()
	repo := newMockTenantUserRepo()
	svc := NewRBACService(repo)

	tenantID := "tenant-1"
	userID := "user-accountant"

	repo.AddUser(tenantID, userID, models.RoleAccountant, models.TenantUserStatusActive)

	canMutate, err := svc.CanMutate(ctx, tenantID, userID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if canMutate {
		t.Error("accountant should not be able to mutate")
	}
}

func TestRBACService_CanMutate_Owner(t *testing.T) {
	ctx := context.Background()
	repo := newMockTenantUserRepo()
	svc := NewRBACService(repo)

	tenantID := "tenant-1"
	userID := "user-owner"

	repo.AddUser(tenantID, userID, models.RoleOwner, models.TenantUserStatusActive)

	canMutate, err := svc.CanMutate(ctx, tenantID, userID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !canMutate {
		t.Error("owner should be able to mutate")
	}
}

func TestRBACService_CanManageAccountants(t *testing.T) {
	ctx := context.Background()
	repo := newMockTenantUserRepo()
	svc := NewRBACService(repo)

	tenantID := "tenant-1"
	ownerID := "user-owner"
	adminID := "user-admin"

	repo.AddUser(tenantID, ownerID, models.RoleOwner, models.TenantUserStatusActive)
	repo.AddUser(tenantID, adminID, models.RoleAdmin, models.TenantUserStatusActive)

	// Owner can manage accountants
	canManage, err := svc.CanManageAccountants(ctx, tenantID, ownerID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !canManage {
		t.Error("owner should be able to manage accountants")
	}

	// Admin cannot manage accountants
	canManage, err = svc.CanManageAccountants(ctx, tenantID, adminID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if canManage {
		t.Error("admin should not be able to manage accountants")
	}
}

func TestRBACService_ValidateRoleChange_LastOwner(t *testing.T) {
	ctx := context.Background()
	repo := newMockTenantUserRepo()
	svc := NewRBACService(repo)

	tenantID := "tenant-1"
	ownerID := "user-owner"

	repo.AddUser(tenantID, ownerID, models.RoleOwner, models.TenantUserStatusActive)

	// Try to demote the last owner
	err := svc.ValidateRoleChange(ctx, tenantID, ownerID, ownerID, models.RoleAdmin)
	if err == nil {
		t.Fatal("expected error when removing last owner")
	}

	var accessErr *errors.ErrAccessDenied
	if !stderrors.As(err, &accessErr) {
		t.Fatalf("expected ErrAccessDenied, got %T", err)
	}
}

func TestRBACService_ValidateRoleChange_MultipleOwners(t *testing.T) {
	ctx := context.Background()
	repo := newMockTenantUserRepo()
	svc := NewRBACService(repo)

	tenantID := "tenant-1"
	owner1ID := "user-owner-1"
	owner2ID := "user-owner-2"

	repo.AddUser(tenantID, owner1ID, models.RoleOwner, models.TenantUserStatusActive)
	repo.AddUser(tenantID, owner2ID, models.RoleOwner, models.TenantUserStatusActive)

	// Can demote one owner when there are multiple
	err := svc.ValidateRoleChange(ctx, tenantID, owner1ID, owner1ID, models.RoleAdmin)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRBACService_ValidateRoleChange_NonOwner(t *testing.T) {
	ctx := context.Background()
	repo := newMockTenantUserRepo()
	svc := NewRBACService(repo)

	tenantID := "tenant-1"
	ownerID := "user-owner"
	adminID := "user-admin"
	userID := "user-user"

	repo.AddUser(tenantID, ownerID, models.RoleOwner, models.TenantUserStatusActive)
	repo.AddUser(tenantID, adminID, models.RoleAdmin, models.TenantUserStatusActive)
	repo.AddUser(tenantID, userID, models.RoleUser, models.TenantUserStatusActive)

	// Admin cannot change roles
	err := svc.ValidateRoleChange(ctx, tenantID, adminID, userID, models.RoleAdmin)
	if err == nil {
		t.Fatal("expected error when non-owner tries to change role")
	}

	var accessErr *errors.ErrAccessDenied
	if !stderrors.As(err, &accessErr) {
		t.Fatalf("expected ErrAccessDenied, got %T", err)
	}
}

func TestRBACService_GetEffectivePermissions(t *testing.T) {
	ctx := context.Background()
	repo := newMockTenantUserRepo()
	svc := NewRBACService(repo)

	tenantID := "tenant-1"
	userID := "user-accountant"

	tu := repo.AddUser(tenantID, userID, models.RoleAccountant, models.TenantUserStatusActive)

	perms, err := svc.GetEffectivePermissions(ctx, tenantID, userID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedPerms := models.DefaultRolePermissions(models.RoleAccountant)
	if len(perms) != len(expectedPerms) {
		t.Errorf("got %d permissions, expected %d", len(perms), len(expectedPerms))
	}

	// Accountant should not have write permissions
	if perms["can_create_invoices"] {
		t.Error("accountant should not be able to create invoices")
	}
	if perms["can_send_invoices"] {
		t.Error("accountant should not be able to send invoices")
	}
	if !perms["can_export"] {
		t.Error("accountant should be able to export")
	}
}

func TestRBACService_GetEffectivePermissions_CustomPerms(t *testing.T) {
	ctx := context.Background()
	repo := newMockTenantUserRepo()
	svc := NewRBACService(repo)

	tenantID := "tenant-1"
	userID := "user-user"

	tu := repo.AddUser(tenantID, userID, models.RoleUser, models.TenantUserStatusActive)
	// Grant export permission to a regular user
	exportTrue := true
	tu.CanExport = &exportTrue

	perms, err := svc.GetEffectivePermissions(ctx, tenantID, userID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !perms["can_export"] {
		t.Error("custom export permission should be true")
	}
}

func TestRBACService_ValidateCustomPermissions_Accountant(t *testing.T) {
	repo := newMockTenantUserRepo()
	svc := NewRBACService(repo)

	// Accountant trying to enable write permissions
	customPerms := map[string]*bool{
		"can_create_invoices": boolPtr(true),
	}

	err := svc.ValidateCustomPermissions(models.RoleAccountant, customPerms)
	if err == nil {
		t.Fatal("expected error when accountant tries to override write permissions")
	}

	var permErr *errors.ErrPermissionOverrideNotAllowed
	if !stderrors.As(err, &permErr) {
		t.Fatalf("expected ErrPermissionOverrideNotAllowed, got %T", err)
	}
}

func TestRBACService_ValidateCustomPermissions_Admin_ManageAccountants(t *testing.T) {
	repo := newMockTenantUserRepo()
	svc := NewRBACService(repo)

	// Admin trying to enable accountant management
	customPerms := map[string]*bool{
		"can_manage_accountants": boolPtr(true),
	}

	err := svc.ValidateCustomPermissions(models.RoleAdmin, customPerms)
	if err == nil {
		t.Fatal("expected error when admin tries to manage accountants")
	}

	var permErr *errors.ErrPermissionOverrideNotAllowed
	if !stderrors.As(err, &permErr) {
		t.Fatalf("expected ErrPermissionOverrideNotAllowed, got %T", err)
	}
}

func TestRBACService_HasAnyRole(t *testing.T) {
	ctx := context.Background()
	repo := newMockTenantUserRepo()
	svc := NewRBACService(repo)

	tenantID := "tenant-1"
	userID := "user-admin"

	repo.AddUser(tenantID, userID, models.RoleAdmin, models.TenantUserStatusActive)

	// Check if user has admin OR owner role
	hasRole, err := svc.HasAnyRole(ctx, tenantID, userID, []models.Role{models.RoleAdmin, models.RoleOwner})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !hasRole {
		t.Error("user should have admin role")
	}

	// Check if user has owner role only
	hasRole, err = svc.HasAnyRole(ctx, tenantID, userID, []models.Role{models.RoleOwner})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if hasRole {
		t.Error("user should not have owner role")
	}
}

func TestRBACService_PendingUser_NoAccess(t *testing.T) {
	ctx := context.Background()
	repo := newMockTenantUserRepo()
	svc := NewRBACService(repo)

	tenantID := "tenant-1"
	userID := "user-pending"

	repo.AddUser(tenantID, userID, models.RoleUser, models.TenantUserStatusPending)

	// Pending users should not have permissions
	hasPermission, err := svc.HasPermission(ctx, AccessRequest{
		TenantID:   tenantID,
		UserID:     userID,
		Permission: PermissionCreateInvoices,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if hasPermission {
		t.Error("pending user should not have permissions")
	}
}

func TestRBACService_RevokedUser_NoAccess(t *testing.T) {
	ctx := context.Background()
	repo := newMockTenantUserRepo()
	svc := NewRBACService(repo)

	tenantID := "tenant-1"
	userID := "user-revoked"

	repo.AddUser(tenantID, userID, models.RoleUser, models.TenantUserStatusRevoked)

	// Revoked users should not have permissions
	_, err := svc.HasPermission(ctx, AccessRequest{
		TenantID:   tenantID,
		UserID:     userID,
		Permission: PermissionCreateInvoices,
	})
	if err == nil {
		t.Fatal("expected error for revoked user")
	}

	var accessErr *errors.ErrAccessDenied
	if !stderrors.As(err, &accessErr) {
		t.Fatalf("expected ErrAccessDenied, got %T", err)
	}
}

func boolPtr(b bool) *bool {
	return &b
}
