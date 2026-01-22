package service

import (
	"context"
	"testing"

	"fisky/src/internal/models"
	"fisky/src/pkg/errors"
)

// mockTenantRepository is a mock implementation for testing
type mockTenantRepository struct {
	tenants map[string]*models.Tenant
}

func newMockTenantRepository() *mockTenantRepository {
	return &mockTenantRepository{
		tenants: make(map[string]*models.Tenant),
	}
}

func (m *mockTenantRepository) Create(ctx context.Context, tenant *models.Tenant) error {
	m.tenants[tenant.ID] = tenant
	return nil
}

func (m *mockTenantRepository) GetByID(ctx context.Context, tenantID string) (*models.Tenant, error) {
	tenant, ok := m.tenants[tenantID]
	if !ok {
		return nil, errors.ErrTenantNotFound
	}
	return tenant, nil
}

func (m *mockTenantRepository) GetByOIB(ctx context.Context, oib string) (*models.Tenant, error) {
	for _, t := range m.tenants {
		if t.OIB == oib {
			return t, nil
		}
	}
	return nil, errors.ErrTenantNotFound
}

func (m *mockTenantRepository) Update(ctx context.Context, tenant *models.Tenant) error {
	m.tenants[tenant.ID] = tenant
	return nil
}

func (m *mockTenantRepository) Delete(ctx context.Context, tenantID string) error {
	delete(m.tenants, tenantID)
	return nil
}

func (m *mockTenantRepository) List(ctx context.Context, filter interface{}) ([]*models.Tenant, error) {
	var result []*models.Tenant
	for _, t := range m.tenants {
		result = append(result, t)
	}
	return result, nil
}

func (m *mockTenantRepository) CheckActive(ctx context.Context, tenantID string) error {
	tenant, ok := m.tenants[tenantID]
	if !ok {
		return errors.ErrTenantNotFound
	}
	if !tenant.IsActive() {
		return errors.ErrTenantInactive
	}
	return nil
}

func TestIsolationService_ValidateTenantAccess(t *testing.T) {
	repo := newMockTenantRepository()
	isolation := NewIsolationService(repo)

	// Create test tenant
	tenant := &models.Tenant{
		ID:     "tenant-1",
		Name:   "Test Company",
		OIB:    "12345678901",
		Status: models.TenantStatusActive,
	}
	repo.Create(context.Background(), tenant)

	tests := []struct {
		name            string
		contextTenant   string
		requestedTenant string
		wantErr         bool
		errType         error
	}{
		{
			name:            "valid access - same tenant",
			contextTenant:   "tenant-1",
			requestedTenant: "tenant-1",
			wantErr:         false,
		},
		{
			name:            "cross-tenant access - blocked",
			contextTenant:   "tenant-2",
			requestedTenant: "tenant-1",
			wantErr:         true,
			errType:         &errors.IsolationViolationError{},
		},
		{
			name:            "non-existent tenant",
			contextTenant:   "tenant-3",
			requestedTenant: "tenant-3",
			wantErr:         true,
			errType:         errors.ErrTenantNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := WithTenantContext(context.Background(), &TenantContext{
				TenantID: tt.contextTenant,
				UserID:   "user-1",
				Role:     models.RoleUser,
			})

			err := isolation.ValidateTenantAccess(ctx, tt.requestedTenant)

			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error but got none")
					return
				}
				if tt.errType != nil {
					if !errors.As(err, tt.errType) && !errors.Is(err, tt.errType) {
						t.Errorf("expected error type %T, got %T", tt.errType, err)
					}
				}
			} else if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestIsolationService_ValidateResourceAccess(t *testing.T) {
	repo := newMockTenantRepository()
	isolation := NewIsolationService(repo)

	// Create test tenant
	tenant := &models.Tenant{
		ID:     "tenant-1",
		Name:   "Test Company",
		OIB:    "12345678901",
		Status: models.TenantStatusActive,
	}
	repo.Create(context.Background(), tenant)

	tests := []struct {
		name            string
		contextTenant   string
		resourceTenant  string
		resourceType    string
		resourceID      string
		wantErr         bool
		expectViolation bool
	}{
		{
			name:           "same tenant access - allowed",
			contextTenant:  "tenant-1",
			resourceTenant: "tenant-1",
			resourceType:   "invoice",
			resourceID:     "invoice-1",
			wantErr:        false,
		},
		{
			name:            "cross-tenant access - blocked",
			contextTenant:   "tenant-2",
			resourceTenant:  "tenant-1",
			resourceType:    "invoice",
			resourceID:      "invoice-1",
			wantErr:         true,
			expectViolation: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := WithTenantContext(context.Background(), &TenantContext{
				TenantID: tt.contextTenant,
				UserID:   "user-1",
				Role:     models.RoleUser,
			})

			err := isolation.ValidateResourceAccess(ctx, tt.resourceTenant, tt.resourceType, tt.resourceID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error but got none")
					return
				}
				if tt.expectViolation {
					if !errors.IsIsolationViolation(err) {
						t.Errorf("expected IsolationViolationError, got %T", err)
					}
				}
			} else if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestIsolationService_ReadOnlyRole(t *testing.T) {
	repo := newMockTenantRepository()
	isolation := NewIsolationService(repo)

	// Create test tenant
	tenant := &models.Tenant{
		ID:     "tenant-1",
		Name:   "Test Company",
		OIB:    "12345678901",
		Status: models.TenantStatusActive,
	}
	repo.Create(context.Background(), tenant)

	tests := []struct {
		name       string
		role       models.Role
		isReadOnly bool
	}{
		{
			name:       "owner is not read-only",
			role:       models.RoleOwner,
			isReadOnly: false,
		},
		{
			name:       "admin is not read-only",
			role:       models.RoleAdmin,
			isReadOnly: false,
		},
		{
			name:       "user is not read-only",
			role:       models.RoleUser,
			isReadOnly: false,
		},
		{
			name:       "accountant is read-only",
			role:       models.RoleAccountant,
			isReadOnly: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := WithTenantContext(context.Background(), &TenantContext{
				TenantID: "tenant-1",
				UserID:   "user-1",
				Role:     tt.role,
			})

			result, err := isolation.IsReadOnly(ctx)
			if err != nil {
				t.Fatalf("IsReadOnly() unexpected error: %v", err)
			}
			if result != tt.isReadOnly {
				t.Errorf("IsReadOnly() = %v, want %v", result, tt.isReadOnly)
			}

			// Test RequireWriteAccess
			err := isolation.RequireWriteAccess(ctx)
			if tt.isReadOnly {
				if err != errors.ErrReadOnlyRole {
					t.Errorf("RequireWriteAccess() error = %v, want %v", err, errors.ErrReadOnlyRole)
				}
			} else if err != nil {
				t.Errorf("RequireWriteAccess() unexpected error: %v", err)
			}
		})
	}
}

func TestIsolationService_CheckPermission(t *testing.T) {
	repo := newMockTenantRepository()
	isolation := NewIsolationService(repo)

	// Create test tenant
	tenant := &models.Tenant{
		ID:     "tenant-1",
		Name:   "Test Company",
		OIB:    "12345678901",
		Status: models.TenantStatusActive,
	}
	repo.Create(context.Background(), tenant)

	tests := []struct {
		name       string
		role       models.Role
		permission string
		wantErr    bool
	}{
		{
			name:       "owner can invite users",
			role:       models.RoleOwner,
			permission: "can_invite_users",
			wantErr:    false,
		},
		{
			name:       "accountant cannot create invoices",
			role:       models.RoleAccountant,
			permission: "can_create_invoices",
			wantErr:    true,
		},
		{
			name:       "accountant can export",
			role:       models.RoleAccountant,
			permission: "can_export",
			wantErr:    false,
		},
		{
			name:       "user can send invoices",
			role:       models.RoleUser,
			permission: "can_send_invoices",
			wantErr:    false,
		},
		{
			name:       "user cannot manage accountants",
			role:       models.RoleUser,
			permission: "can_manage_accountants",
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := WithTenantContext(context.Background(), &TenantContext{
				TenantID: "tenant-1",
				UserID:   "user-1",
				Role:     tt.role,
			})

			err := isolation.CheckPermission(ctx, tt.permission)
			if (err != nil) != tt.wantErr {
				t.Errorf("CheckPermission() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestTenantContext(t *testing.T) {
	tests := []struct {
		name   string
		setup  func(context.Context) context.Context
		get    func(context.Context) (*TenantContext, bool)
		wantOK bool
	}{
		{
			name: "with tenant context",
			setup: func(ctx context.Context) context.Context {
				return WithTenantContext(ctx, &TenantContext{
					TenantID: "tenant-1",
					UserID:   "user-1",
					Role:     models.RoleOwner,
				})
			},
			get:    GetTenantContext,
			wantOK: true,
		},
		{
			name: "without tenant context",
			setup: func(ctx context.Context) context.Context {
				return ctx
			},
			get:    GetTenantContext,
			wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := tt.setup(context.Background())
			_, ok := tt.get(ctx)
			if ok != tt.wantOK {
				t.Errorf("got = %v, want %v", ok, tt.wantOK)
			}
		})
	}

	t.Run("RequireTenantContext returns error without context", func(t *testing.T) {
		_, err := RequireTenantContext(context.Background())
		if err == nil {
			t.Fatalf("expected error but got nil")
		}
		if !errors.IsMissingTenantContext(err) {
			t.Fatalf("expected ErrMissingTenantContext, got %T", err)
		}
	})
}
