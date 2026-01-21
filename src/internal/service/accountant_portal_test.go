package service

import (
	"context"
	stderrors "errors"
	"testing"
	"time"

	"fisky/src/internal/models"
	apperrors "fisky/src/pkg/errors"
)

type mockAccountantTenantRepo struct {
	tenants map[string]*models.Tenant
}

func (m *mockAccountantTenantRepo) GetByID(_ context.Context, tenantID string) (*models.Tenant, error) {
	tenant, ok := m.tenants[tenantID]
	if !ok {
		return nil, apperrors.ErrTenantNotFound
	}
	return tenant, nil
}

func (m *mockAccountantTenantRepo) CheckActive(_ context.Context, tenantID string) error {
	tenant, ok := m.tenants[tenantID]
	if !ok {
		return errors.ErrTenantNotFound
	}
	if tenant.Status != models.TenantStatusActive {
		return apperrors.ErrTenantInactive
	}
	return nil
}

type mockAccountantTenantUserRepo struct {
	memberships map[string]map[string]*models.TenantUser
}

func newMockAccountantTenantUserRepo() *mockAccountantTenantUserRepo {
	return &mockAccountantTenantUserRepo{
		memberships: make(map[string]map[string]*models.TenantUser),
	}
}

func (m *mockAccountantTenantUserRepo) AddMembership(tenantID, userID string, role models.Role, status models.TenantUserStatus) *models.TenantUser {
	if m.memberships[tenantID] == nil {
		m.memberships[tenantID] = make(map[string]*models.TenantUser)
	}
	entry := &models.TenantUser{
		ID:        tenantID + "-" + userID,
		TenantID:  tenantID,
		UserID:    userID,
		Role:      role,
		Status:    status,
		CreatedAt: time.Date(2026, 1, 20, 12, 0, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, 1, 20, 12, 0, 0, 0, time.UTC),
	}
	m.memberships[tenantID][userID] = entry
	return entry
}

func (m *mockAccountantTenantUserRepo) ListTenantsForUser(_ context.Context, userID string) ([]*models.TenantUser, error) {
	result := make([]*models.TenantUser, 0)
	for _, byUser := range m.memberships {
		if entry, ok := byUser[userID]; ok {
			result = append(result, entry)
		}
	}
	return result, nil
}

func (m *mockAccountantTenantUserRepo) GetMembership(_ context.Context, tenantID, userID string) (*models.TenantUser, error) {
	if m.memberships[tenantID] == nil {
		return nil, apperrors.ErrNotMemberOfTenant
	}
	entry, ok := m.memberships[tenantID][userID]
	if !ok {
		return nil, apperrors.ErrNotMemberOfTenant
	}
	return entry, nil
}

type mockAccountantExportService struct {
	lastOptions   models.AccountantPackOptions
	generateErr   error
	listExports   []*models.Export
	downloadExport *models.Export
	downloadBytes []byte
}

func (m *mockAccountantExportService) GenerateAccountantPack(_ context.Context, opts models.AccountantPackOptions) (*models.Export, error) {
	if m.generateErr != nil {
		return nil, m.generateErr
	}
	m.lastOptions = opts
	export := &models.Export{
		ID:        "export-1",
		TenantID:  opts.TenantID,
		Type:      models.ExportTypeAccountantPack,
		RequestedBy: opts.RequestedBy,
		Status:    models.ExportStatusCompleted,
		FileSize:  int64(len(m.downloadBytes)),
	}
	m.downloadExport = export
	return export, nil
}

func (m *mockAccountantExportService) ListExports(_ context.Context, _ string, _ int, _ int) ([]*models.Export, error) {
	return m.listExports, nil
}

func (m *mockAccountantExportService) DownloadExport(_ context.Context, _ string, _ string) (*models.Export, []byte, error) {
	return m.downloadExport, m.downloadBytes, nil
}

type mockAuditLogger struct {
	entries []*models.AuditLog
}

func (m *mockAuditLogger) Log(_ context.Context, entry *models.AuditLog) error {
	m.entries = append(m.entries, entry)
	return nil
}

func (m *mockAuditLogger) LogAction(ctx context.Context, action models.AuditAction, targetType, targetID string, success bool, details map[string]interface{}) error {
	return m.Log(ctx, &models.AuditLog{
		Action:     action,
		TargetType: targetType,
		TargetID:   targetID,
		Success:    success,
		Details:    details,
	})
}

func (m *mockAuditLogger) LogWithState(ctx context.Context, action models.AuditAction, targetType, targetID string, success bool, details, beforeState, afterState map[string]interface{}) error {
	return m.Log(ctx, &models.AuditLog{
		Action:      action,
		TargetType:  targetType,
		TargetID:    targetID,
		Success:     success,
		Details:     details,
		BeforeState: beforeState,
		AfterState:  afterState,
	})
}

func TestAccountantPortalService_ListTenantsFiltersAccountants(t *testing.T) {
	ctx := context.Background()
	userID := "accountant-1"

	tenantRepo := &mockAccountantTenantRepo{
		tenants: map[string]*models.Tenant{
			"tenant-a": {ID: "tenant-a", Name: "Tenant A", OIB: "11111111111", Status: models.TenantStatusActive, Environment: models.EnvironmentDemo},
			"tenant-b": {ID: "tenant-b", Name: "Tenant B", OIB: "22222222222", Status: models.TenantStatusActive, Environment: models.EnvironmentProd},
			"tenant-c": {ID: "tenant-c", Name: "Tenant C", OIB: "33333333333", Status: models.TenantStatusActive, Environment: models.EnvironmentProd},
		},
	}

	tenantUserRepo := newMockAccountantTenantUserRepo()
	tenantUserRepo.AddMembership("tenant-a", userID, models.RoleAccountant, models.TenantUserStatusActive)
	tenantUserRepo.AddMembership("tenant-b", userID, models.RoleUser, models.TenantUserStatusActive)
	tenantUserRepo.AddMembership("tenant-c", userID, models.RoleAccountant, models.TenantUserStatusPending)

	svc := NewAccountantPortalService(tenantRepo, tenantUserRepo, &mockAccountantExportService{}, &mockAuditLogger{})

	tenants, err := svc.ListTenants(ctx, userID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(tenants) != 1 {
		t.Fatalf("expected 1 tenant, got %d", len(tenants))
	}

	if tenants[0].TenantID != "tenant-a" {
		t.Fatalf("expected tenant-a, got %s", tenants[0].TenantID)
	}

	if !tenants[0].CanExport {
		t.Fatalf("expected can_export to be true")
	}
}

func TestAccountantPortalService_RequestAccountantPack_DeniesUninvitedTenant(t *testing.T) {
	ctx := context.Background()
	userID := "accountant-1"
	tenantID := "tenant-missing"

	tenantRepo := &mockAccountantTenantRepo{
		tenants: map[string]*models.Tenant{
			"tenant-a": {ID: "tenant-a", Name: "Tenant A", OIB: "11111111111", Status: models.TenantStatusActive, Environment: models.EnvironmentDemo},
		},
	}
	tenantUserRepo := newMockAccountantTenantUserRepo()
	exportSvc := &mockAccountantExportService{}

	svc := NewAccountantPortalService(tenantRepo, tenantUserRepo, exportSvc, &mockAuditLogger{})

	_, err := svc.RequestAccountantPack(ctx, tenantID, userID, models.AccountantPackOptions{Period: "2026-01"})
	if err == nil {
		t.Fatal("expected error")
	}

	var accessErr *apperrors.ErrTenantAccessDenied
	if !stderrors.As(err, &accessErr) {
		t.Fatalf("expected ErrTenantAccessDenied, got %v", err)
	}
}

func TestAccountantPortalService_RequestAccountantPack_SetsRequester(t *testing.T) {
	ctx := context.Background()
	userID := "accountant-1"
	tenantID := "tenant-a"

	tenantRepo := &mockAccountantTenantRepo{
		tenants: map[string]*models.Tenant{
			tenantID: {ID: tenantID, Name: "Tenant A", OIB: "11111111111", Status: models.TenantStatusActive, Environment: models.EnvironmentDemo},
		},
	}
	tenantUserRepo := newMockAccountantTenantUserRepo()
	tenantUserRepo.AddMembership(tenantID, userID, models.RoleAccountant, models.TenantUserStatusActive)
	exportSvc := &mockAccountantExportService{}

	svc := NewAccountantPortalService(tenantRepo, tenantUserRepo, exportSvc, &mockAuditLogger{})

	_, err := svc.RequestAccountantPack(ctx, tenantID, userID, models.AccountantPackOptions{TenantID: "ignored", RequestedBy: "ignored"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if exportSvc.lastOptions.TenantID != tenantID {
		t.Fatalf("expected tenantID %s, got %s", tenantID, exportSvc.lastOptions.TenantID)
	}

	if exportSvc.lastOptions.RequestedBy != userID {
		t.Fatalf("expected RequestedBy %s, got %s", userID, exportSvc.lastOptions.RequestedBy)
	}
}

func TestAccountantPortalService_DownloadExport_LogsAudit(t *testing.T) {
	ctx := context.Background()
	userID := "accountant-1"
	tenantID := "tenant-a"

	tenantRepo := &mockAccountantTenantRepo{
		tenants: map[string]*models.Tenant{
			tenantID: {ID: tenantID, Name: "Tenant A", OIB: "11111111111", Status: models.TenantStatusActive, Environment: models.EnvironmentDemo},
		},
	}
	tenantUserRepo := newMockAccountantTenantUserRepo()
	tenantUserRepo.AddMembership(tenantID, userID, models.RoleAccountant, models.TenantUserStatusActive)
	exportSvc := &mockAccountantExportService{
		downloadExport: &models.Export{ID: "export-1", TenantID: tenantID, Type: models.ExportTypeAccountantPack, Status: models.ExportStatusCompleted, FileSize: 10},
		downloadBytes:  []byte("export-data"),
	}
	auditLogger := &mockAuditLogger{}

	svc := NewAccountantPortalService(tenantRepo, tenantUserRepo, exportSvc, auditLogger)

	_, _, err := svc.DownloadExport(ctx, tenantID, userID, "export-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(auditLogger.entries) != 1 {
		t.Fatalf("expected 1 audit entry, got %d", len(auditLogger.entries))
	}

	entry := auditLogger.entries[0]
	if entry.Action != models.AuditActionExportDownloaded {
		t.Fatalf("expected export.downloaded action, got %s", entry.Action)
	}
	if entry.ActorID != userID {
		t.Fatalf("expected actor %s, got %s", userID, entry.ActorID)
	}
	if entry.TenantID != tenantID {
		t.Fatalf("expected tenant %s, got %s", tenantID, entry.TenantID)
	}
}
