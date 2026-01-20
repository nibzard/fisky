package service

import (
	"context"
	"fmt"

	"fisky/src/internal/models"
	"fisky/src/pkg/errors"
)

// AccountantTenantRepository provides tenant lookups for the accountant portal.
type AccountantTenantRepository interface {
	GetByID(ctx context.Context, tenantID string) (*models.Tenant, error)
	CheckActive(ctx context.Context, tenantID string) error
}

// AccountantTenantUserRepository provides membership lookups for the accountant portal.
type AccountantTenantUserRepository interface {
	ListTenantsForUser(ctx context.Context, userID string) ([]*models.TenantUser, error)
	GetMembership(ctx context.Context, tenantID, userID string) (*models.TenantUser, error)
}

// AccountantExportService provides export operations for the accountant portal.
type AccountantExportService interface {
	GenerateAccountantPack(ctx context.Context, opts models.AccountantPackOptions) (*models.Export, error)
	ListExports(ctx context.Context, tenantID string, limit, offset int) ([]*models.Export, error)
	DownloadExport(ctx context.Context, tenantID, exportID string) (*models.Export, []byte, error)
}

// AccountantPortalService handles cross-tenant visibility and exports for accountants.
type AccountantPortalService struct {
	tenantRepo     AccountantTenantRepository
	tenantUserRepo AccountantTenantUserRepository
	exportService  AccountantExportService
	auditLogger    AuditLogger
}

// NewAccountantPortalService creates a new accountant portal service.
func NewAccountantPortalService(
	tenantRepo AccountantTenantRepository,
	tenantUserRepo AccountantTenantUserRepository,
	exportService AccountantExportService,
	auditLogger AuditLogger,
) *AccountantPortalService {
	return &AccountantPortalService{
		tenantRepo:     tenantRepo,
		tenantUserRepo: tenantUserRepo,
		exportService:  exportService,
		auditLogger:    auditLogger,
	}
}

// ListTenants returns all active accountant memberships for a user.
func (s *AccountantPortalService) ListTenants(ctx context.Context, userID string) ([]*models.AccountantTenantSummary, error) {
	if userID == "" {
		return nil, errors.ErrUnauthorized
	}

	memberships, err := s.tenantUserRepo.ListTenantsForUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	results := make([]*models.AccountantTenantSummary, 0)
	for _, membership := range memberships {
		if membership == nil {
			continue
		}
		if membership.Status != models.TenantUserStatusActive {
			continue
		}
		if membership.Role != models.RoleAccountant {
			continue
		}

		tenant, err := s.tenantRepo.GetByID(ctx, membership.TenantID)
		if err != nil {
			return nil, err
		}
		if tenant == nil {
			return nil, errors.ErrTenantNotFound
		}

		canExport := canExportForMembership(membership)
		if !tenant.IsActive() {
			canExport = false
		}

		results = append(results, &models.AccountantTenantSummary{
			TenantID:         membership.TenantID,
			TenantName:       tenant.Name,
			TenantOIB:        tenant.OIB,
			Status:           tenant.Status,
			Environment:      tenant.Environment,
			Role:             membership.Role,
			MembershipStatus: membership.Status,
			CanExport:        canExport,
			InvitedAt:        membership.InvitedAt,
			AcceptedAt:       membership.AcceptedAt,
		})
	}

	return results, nil
}

// RequestAccountantPack generates an accountant pack export for an authorized tenant.
func (s *AccountantPortalService) RequestAccountantPack(
	ctx context.Context,
	tenantID string,
	userID string,
	opts models.AccountantPackOptions,
) (*models.Export, error) {
	if err := s.requireAccountantExportAccess(ctx, tenantID, userID); err != nil {
		return nil, err
	}

	opts.TenantID = tenantID
	opts.RequestedBy = userID

	return s.exportService.GenerateAccountantPack(ctx, opts)
}

// ListExports returns exports for a tenant if the user has export access.
func (s *AccountantPortalService) ListExports(
	ctx context.Context,
	tenantID string,
	userID string,
	limit int,
	offset int,
) ([]*models.Export, error) {
	if err := s.requireAccountantExportAccess(ctx, tenantID, userID); err != nil {
		return nil, err
	}

	return s.exportService.ListExports(ctx, tenantID, limit, offset)
}

// DownloadExport retrieves an export and logs the download in audit.
func (s *AccountantPortalService) DownloadExport(
	ctx context.Context,
	tenantID string,
	userID string,
	exportID string,
) (*models.Export, []byte, error) {
	if err := s.requireAccountantExportAccess(ctx, tenantID, userID); err != nil {
		return nil, nil, err
	}

	export, content, err := s.exportService.DownloadExport(ctx, tenantID, exportID)
	if err != nil {
		return nil, nil, err
	}

	if s.auditLogger != nil {
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:    userID,
			TenantID:   tenantID,
			Action:     models.AuditActionExportDownloaded,
			TargetType: "export",
			TargetID:   exportID,
			Success:    true,
			Details: map[string]interface{}{
				"export_type": export.Type,
				"period":      export.Period,
				"file_size":   export.FileSize,
			},
		})
	}

	return export, content, nil
}

func (s *AccountantPortalService) requireAccountantExportAccess(ctx context.Context, tenantID, userID string) error {
	membership, err := s.getAccountantMembership(ctx, tenantID, userID)
	if err != nil {
		return err
	}

	if !canExportForMembership(membership) {
		return &errors.ErrAccessDenied{
			Action:   "export",
			Resource: "tenant",
			Reason:   "export permission not granted",
		}
	}

	if err := s.tenantRepo.CheckActive(ctx, tenantID); err != nil {
		return err
	}

	return nil
}

func (s *AccountantPortalService) getAccountantMembership(ctx context.Context, tenantID, userID string) (*models.TenantUser, error) {
	if tenantID == "" || userID == "" {
		return nil, errors.ErrUnauthorized
	}

	membership, err := s.tenantUserRepo.GetMembership(ctx, tenantID, userID)
	if err != nil {
		return nil, &errors.ErrTenantAccessDenied{
			TenantID: tenantID,
			UserID:   userID,
		}
	}

	if membership.Status != models.TenantUserStatusActive {
		return nil, &errors.ErrAccessDenied{
			Action:   "access",
			Resource: "tenant",
			Reason:   fmt.Sprintf("membership status is %s", membership.Status),
		}
	}

	if membership.Role != models.RoleAccountant {
		return nil, &errors.ErrAccessDenied{
			Action:   "access",
			Resource: "tenant",
			Reason:   "requires accountant role",
		}
	}

	return membership, nil
}

func canExportForMembership(membership *models.TenantUser) bool {
	if membership == nil {
		return false
	}
	return membership.GetPermission(func(role models.Role) bool {
		defaultPerms := models.DefaultRolePermissions(role)
		return defaultPerms["can_export"]
	}, membership.CanExport)
}
