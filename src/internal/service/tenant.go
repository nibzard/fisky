package service

import (
	"context"
	stderrors "errors"
	"fisky/src/internal/models"
	apperrors "fisky/src/pkg/errors"
)

// TenantRepository interface (defined here to avoid circular dependency)
type TenantRepository interface {
	Create(ctx context.Context, tenant *models.Tenant) error
	GetByID(ctx context.Context, tenantID string) (*models.Tenant, error)
	GetByOIB(ctx context.Context, oib string) (*models.Tenant, error)
	Update(ctx context.Context, tenant *models.Tenant) error
	Delete(ctx context.Context, tenantID string) error
	List(ctx context.Context, filter TenantFilter) ([]*models.Tenant, error)
	CheckActive(ctx context.Context, tenantID string) error
}

// TenantFilter is shared with repo package
type TenantFilter = interface{} // Using alias to avoid duplication; in real code, import from repo

// TenantService handles tenant-related business logic with isolation enforcement
type TenantService struct {
	tenantRepo  TenantRepository
	isolation   *IsolationService
	auditLogger AuditLogger
}

// NewTenantService creates a new tenant service
func NewTenantService(
	tenantRepo TenantRepository,
	isolation *IsolationService,
	auditLogger AuditLogger,
) *TenantService {
	return &TenantService{
		tenantRepo:  tenantRepo,
		isolation:   isolation,
		auditLogger: auditLogger,
	}
}

// Create creates a new tenant
func (s *TenantService) Create(ctx context.Context, tenant *models.Tenant, creatorID string) error {
	// Validate required fields
	if tenant.Name == "" {
		return stderrors.New("tenant name is required")
	}
	if tenant.OIB == "" {
		return stderrors.New("OIB is required")
	}

	// Set default status and environment
	if tenant.Status == "" {
		tenant.Status = models.TenantStatusActive
	}
	if tenant.Environment == "" {
		tenant.Environment = models.EnvironmentDemo
	}

	// Create tenant
	if err := s.tenantRepo.Create(ctx, tenant); err != nil {
		return err
	}

	// Log audit event
	if err := s.auditLogger.Log(ctx, &models.AuditLog{
		ActorID:    creatorID,
		TenantID:   tenant.ID,
		Action:     models.AuditActionTenantCreated,
		TargetType: "tenant",
		TargetID:   tenant.ID,
		Success:    true,
		Details: map[string]interface{}{
			"name":   tenant.Name,
			"oib":    tenant.OIB,
			"status": tenant.Status,
		},
	}); err != nil {
		// Non-fatal: log but don't fail the operation
		_ = err
	}

	return nil
}

// GetByID retrieves a tenant by ID
func (s *TenantService) GetByID(ctx context.Context, tenantID string) (*models.Tenant, error) {
	// Validate tenant access
	if err := s.isolation.ValidateTenantAccess(ctx, tenantID); err != nil {
		return nil, err
	}

	return s.tenantRepo.GetByID(ctx, tenantID)
}

// GetByOIB retrieves a tenant by OIB (for registration checks, etc.)
func (s *TenantService) GetByOIB(ctx context.Context, oib string) (*models.Tenant, error) {
	return s.tenantRepo.GetByOIB(ctx, oib)
}

// Update updates a tenant
func (s *TenantService) Update(
	ctx context.Context,
	tenant *models.Tenant,
	actorID string,
) error {
	// Validate tenant access
	if err := s.isolation.ValidateTenantAccess(ctx, tenant.ID); err != nil {
		return err
	}

	// Require write access
	if err := s.isolation.RequireWriteAccess(ctx); err != nil {
		return err
	}

	// Get existing state for audit
	existing, err := s.tenantRepo.GetByID(ctx, tenant.ID)
	if err != nil {
		return err
	}

	// Update tenant
	if err := s.tenantRepo.Update(ctx, tenant); err != nil {
		return err
	}

	// Log audit event
	_ = s.auditLogger.Log(ctx, &models.AuditLog{
		ActorID:     actorID,
		TenantID:    tenant.ID,
		Action:      models.AuditActionTenantUpdated,
		TargetType:  "tenant",
		TargetID:    tenant.ID,
		BeforeState: map[string]interface{}{"name": existing.Name},
		AfterState:  map[string]interface{}{"name": tenant.Name},
		Success:     true,
	})

	return nil
}

// Delete soft-deletes a tenant (admin only operation)
func (s *TenantService) Delete(ctx context.Context, tenantID string, actorID string) error {
	// Must be owner/admin
	isAdmin, err := s.isolation.IsAdmin(ctx)
	if err != nil {
		return err
	}
	if !isAdmin {
		return apperrors.ErrForbidden
	}

	// Validate tenant access
	if err := s.isolation.ValidateTenantAccess(ctx, tenantID); err != nil {
		return err
	}

	// Delete tenant
	if err := s.tenantRepo.Delete(ctx, tenantID); err != nil {
		return err
	}

	// Log audit event
	_ = s.auditLogger.Log(ctx, &models.AuditLog{
		ActorID:    actorID,
		TenantID:   tenantID,
		Action:     models.AuditActionTenantDeleted,
		TargetType: "tenant",
		TargetID:   tenantID,
		Success:    true,
	})

	return nil
}

// List lists all tenants (admin operation - for managing multiple clients)
func (s *TenantService) List(ctx context.Context, filter TenantFilter) ([]*models.Tenant, error) {
	// This is typically an admin-only operation
	return s.tenantRepo.List(ctx, filter)
}

// CheckActive verifies a tenant is active
func (s *TenantService) CheckActive(ctx context.Context, tenantID string) error {
	return s.tenantRepo.CheckActive(ctx, tenantID)
}
