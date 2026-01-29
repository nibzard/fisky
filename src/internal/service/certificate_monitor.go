package service

import (
	"context"
	"fmt"
	"time"

	"fisky/src/internal/config"
	"fisky/src/internal/models"
	"fisky/src/pkg/logging"
)

type certificateMonitorRepository interface {
	GetAllActive(ctx context.Context) ([]*models.Certificate, error)
	GetByID(ctx context.Context, tenantID, id string) (*models.Certificate, error)
}

type certificateAlertRepository interface {
	Create(ctx context.Context, alert *models.CertificateAlert) error
	Update(ctx context.Context, alert *models.CertificateAlert) error
	GetActiveByCertificate(ctx context.Context, certID string) (*models.CertificateAlert, error)
	GetAllActive(ctx context.Context) ([]*models.CertificateAlert, error)
	GetByID(ctx context.Context, id string) (*models.CertificateAlert, error)
	GetActiveByTenant(ctx context.Context, tenantID string) ([]*models.CertificateAlert, error)
	GetByTenant(ctx context.Context, tenantID string, limit int) ([]*models.CertificateAlert, error)
	Query(ctx context.Context, opts *models.AlertReportOptions) ([]*models.CertificateAlert, error)
}

// AlertThreshold defines a days-until-expiry threshold for alerting
type AlertThreshold struct {
	Days     int
	Severity models.AlertSeverity
	Message  string
}

// Default alert thresholds - 60/30/14/7 days
var defaultAlertThresholds = []AlertThreshold{
	{Days: 60, Severity: models.AlertSeverityNotice, Message: "Certificate approaching expiry - initiate rotation process"},
	{Days: 30, Severity: models.AlertSeverityWarning, Message: "Certificate expires soon - rotation should be in progress"},
	{Days: 14, Severity: models.AlertSeverityCritical, Message: "Certificate expires very soon - immediate action required"},
	{Days: 7, Severity: models.AlertSeverityCritical, Message: "Certificate expires imminently - urgent rotation required"},
}

// CertificateMonitorService handles certificate expiry monitoring and alerting
type CertificateMonitorService struct {
	certRepo    certificateMonitorRepository
	alertRepo   certificateAlertRepository
	auditLogger AuditLogger
	config      *config.CertificateConfig
	logger      *logging.BaseLogger
	thresholds  []AlertThreshold
}

// NewCertificateMonitorService creates a new certificate monitor service
func NewCertificateMonitorService(
	certRepo certificateMonitorRepository,
	alertRepo certificateAlertRepository,
	auditLogger AuditLogger,
	cfg *config.CertificateConfig,
	logger *logging.BaseLogger,
) *CertificateMonitorService {
	return &CertificateMonitorService{
		certRepo:    certRepo,
		alertRepo:   alertRepo,
		auditLogger: auditLogger,
		config:      cfg,
		logger:      logger,
		thresholds:  defaultAlertThresholds,
	}
}

// RunExpiryCheck performs a scheduled certificate expiry check and generates alerts
func (s *CertificateMonitorService) RunExpiryCheck(ctx context.Context) (*ExpiryCheckResult, error) {
	s.logger.Info(ctx, "Starting certificate expiry check", map[string]interface{}{
		"check_time": time.Now().Format(time.RFC3339),
	})

	result := &ExpiryCheckResult{
		CheckedAt:     time.Now(),
		AlertsCreated: []string{},
		AlertsUpdated: []string{},
	}

	// Get all active certificates
	allCerts, err := s.certRepo.GetAllActive(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get active certificates: %w", err)
	}

	result.TotalChecked = len(allCerts)

	for _, cert := range allCerts {
		certAlerts, err := s.checkCertificate(ctx, cert)
		if err != nil {
			s.logger.Error(ctx, "Failed to check certificate", map[string]interface{}{
				"certificate_id": cert.ID,
				"tenant_id":      cert.TenantID,
				"error":          err.Error(),
			})
			result.Errors = append(result.Errors, err.Error())
			continue
		}

		for _, alert := range certAlerts {
			existingAlert, err := s.alertRepo.GetActiveByCertificate(ctx, cert.ID)
			if err != nil || existingAlert == nil {
				// Create new alert
				if err := s.alertRepo.Create(ctx, alert); err != nil {
					s.logger.Error(ctx, "Failed to create alert", map[string]interface{}{
						"certificate_id": cert.ID,
						"error":          err.Error(),
					})
					result.Errors = append(result.Errors, err.Error())
				} else {
					result.AlertsCreated = append(result.AlertsCreated, alert.ID)
					s.logAlertCreation(ctx, alert)
				}
			} else {
				// Update existing alert if severity has changed
				if existingAlert.Severity != alert.Severity || existingAlert.DaysUntilExpiry != alert.DaysUntilExpiry {
					alert.ID = existingAlert.ID
					alert.CreatedAt = existingAlert.CreatedAt
					if err := s.alertRepo.Update(ctx, alert); err != nil {
						s.logger.Error(ctx, "Failed to update alert", map[string]interface{}{
							"alert_id": existingAlert.ID,
							"error":    err.Error(),
						})
						result.Errors = append(result.Errors, err.Error())
					} else {
						result.AlertsUpdated = append(result.AlertsUpdated, alert.ID)
					}
				}
			}
		}
	}

	// Resolve alerts for certificates that are no longer expiring
	if err := s.resolveStaleAlerts(ctx, allCerts, result); err != nil {
		s.logger.Error(ctx, "Failed to resolve stale alerts", map[string]interface{}{
			"error": err.Error(),
		})
	}

	s.logger.Info(ctx, "Certificate expiry check completed", map[string]interface{}{
		"total_checked":   result.TotalChecked,
		"alerts_created":  len(result.AlertsCreated),
		"alerts_updated":  len(result.AlertsUpdated),
		"alerts_resolved": len(result.AlertsResolved),
		"errors":          len(result.Errors),
	})

	return result, nil
}

// checkCertificate checks a single certificate and returns applicable alerts
func (s *CertificateMonitorService) checkCertificate(ctx context.Context, cert *models.Certificate) ([]*models.CertificateAlert, error) {
	var alerts []*models.CertificateAlert

	daysUntil := int(cert.TimeUntilExpiry().Hours() / 24)

	// Find the most severe threshold that applies
	for _, threshold := range s.thresholds {
		if daysUntil <= threshold.Days {
			alert := &models.CertificateAlert{
				ID:              generateID(),
				TenantID:        cert.TenantID,
				CertificateID:   cert.ID,
				CertificateType: string(cert.Type),
				Severity:        threshold.Severity,
				Status:          models.AlertStatusActive,
				NotAfter:        cert.NotAfter,
				DaysUntilExpiry: daysUntil,
				Message:         fmt.Sprintf("%s: %s", cert.CommonName, threshold.Message),
				ActionRequired:  s.getActionRequired(threshold.Severity, cert.Type),
				CreatedAt:       time.Now(),
				UpdatedAt:       time.Now(),
				CommonName:      cert.CommonName,
				Issuer:          cert.IssuerCommonName,
			}
			alerts = append(alerts, alert)
			break // Only create the most severe alert
		}
	}

	// Check if already expired
	if cert.IsExpired() {
		alert := &models.CertificateAlert{
			ID:              generateID(),
			TenantID:        cert.TenantID,
			CertificateID:   cert.ID,
			CertificateType: string(cert.Type),
			Severity:        models.AlertSeverityCritical,
			Status:          models.AlertStatusActive,
			NotAfter:        cert.NotAfter,
			DaysUntilExpiry: daysUntil,
			Message:         fmt.Sprintf("%s: Certificate has expired - immediate replacement required", cert.CommonName),
			ActionRequired:  "Certificate expired. Replace immediately and update all services using this certificate.",
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
			CommonName:      cert.CommonName,
			Issuer:          cert.IssuerCommonName,
		}
		alerts = append(alerts, alert)
	}

	return alerts, nil
}

// getActionRequired returns the action required text for a given severity and certificate type
func (s *CertificateMonitorService) getActionRequired(severity models.AlertSeverity, certType models.CertificateType) string {
	certSpecific := ""
	switch certType {
	case models.CertificateTypeFiscalization:
		certSpecific = " fiscalization certificate"
	case models.CertificateTypeIntermediary:
		certSpecific = " intermediary/PT certificate"
	case models.CertificateTypeTLS:
		certSpecific = " TLS certificate"
	default:
		certSpecific = " certificate"
	}

	switch severity {
	case models.AlertSeverityCritical:
		return fmt.Sprintf("URGENT: Replace%s immediately. All operations using this certificate will fail after expiry.", certSpecific)
	case models.AlertSeverityWarning:
		return fmt.Sprintf("Rotation of%s should be in progress. Coordinate with certificate provider.", certSpecific)
	case models.AlertSeverityNotice:
		return fmt.Sprintf("Initiate rotation process for%s. Contact certificate provider if renewal is needed.", certSpecific)
	default:
		return fmt.Sprintf("Monitor%s expiry and plan rotation.", certSpecific)
	}
}

// resolveStaleAlerts resolves alerts for certificates that no longer need alerting
func (s *CertificateMonitorService) resolveStaleAlerts(ctx context.Context, activeCerts []*models.Certificate, result *ExpiryCheckResult) error {
	// Build a set of active certificate IDs
	activeCertIDs := make(map[string]bool)
	for _, cert := range activeCerts {
		activeCertIDs[cert.ID] = true
	}

	// Get all active alerts
	activeAlerts, err := s.alertRepo.GetAllActive(ctx)
	if err != nil {
		return fmt.Errorf("failed to get active alerts: %w", err)
	}

	now := time.Now()

	for _, alert := range activeAlerts {
		shouldResolve := false

		// Resolve if certificate no longer exists or is not active
		if !activeCertIDs[alert.CertificateID] {
			shouldResolve = true
		} else {
			// Check if the certificate still needs alerting
			cert, err := s.certRepo.GetByID(ctx, alert.TenantID, alert.CertificateID)
			if err != nil {
				// Certificate not found - resolve the alert
				shouldResolve = true
			} else if cert.Status != models.CertificateStatusActive {
				// Certificate is no longer active - resolve alert
				shouldResolve = true
			} else {
				daysUntil := int(cert.TimeUntilExpiry().Hours() / 24)
				// Check if we're still within the most lenient threshold
				if daysUntil > s.thresholds[0].Days {
					shouldResolve = true
				}
			}
		}

		if shouldResolve {
			alert.Status = models.AlertStatusResolved
			alert.ResolvedAt = &now
			alert.UpdatedAt = now
			resolvedBy := "system-autoresolve"
			alert.ResolvedBy = &resolvedBy

			if err := s.alertRepo.Update(ctx, alert); err != nil {
				s.logger.Error(ctx, "Failed to resolve stale alert", map[string]interface{}{
					"alert_id": alert.ID,
					"error":    err.Error(),
				})
			} else {
				result.AlertsResolved = append(result.AlertsResolved, alert.ID)
			}
		}
	}

	return nil
}

// logAlertCreation logs the creation of an alert
func (s *CertificateMonitorService) logAlertCreation(ctx context.Context, alert *models.CertificateAlert) {
	attrs := map[string]interface{}{
		"alert_id":         alert.ID,
		"tenant_id":        alert.TenantID,
		"certificate_id":   alert.CertificateID,
		"certificate_type": alert.CertificateType,
		"severity":         string(alert.Severity),
		"days_until":       alert.DaysUntilExpiry,
		"not_after":        alert.NotAfter,
		"common_name":      alert.CommonName,
	}

	switch alert.Severity {
	case models.AlertSeverityCritical:
		s.logger.Error(ctx, "Certificate expiry alert created", attrs)
	case models.AlertSeverityWarning:
		s.logger.Warn(ctx, "Certificate expiry alert created", attrs)
	default:
		s.logger.Info(ctx, "Certificate expiry alert created", attrs)
	}
}

// AcknowledgeAlert acknowledges an alert (marking it as seen but not resolved)
func (s *CertificateMonitorService) AcknowledgeAlert(ctx context.Context, tenantID, alertID, acknowledgedBy string) error {
	alert, err := s.alertRepo.GetByID(ctx, alertID)
	if err != nil {
		return fmt.Errorf("failed to get alert: %w", err)
	}

	if alert.TenantID != tenantID {
		return fmt.Errorf("alert does not belong to tenant")
	}

	if alert.Status != models.AlertStatusActive {
		return fmt.Errorf("alert is not active")
	}

	now := time.Now()
	alert.Status = models.AlertStatusAcked
	alert.AckedAt = &now
	alert.AckedBy = &acknowledgedBy
	alert.UpdatedAt = now

	if err := s.alertRepo.Update(ctx, alert); err != nil {
		return fmt.Errorf("failed to update alert: %w", err)
	}

	// Audit log
	if s.auditLogger != nil {
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:    acknowledgedBy,
			TenantID:   tenantID,
			Action:     models.AuditAction("certificate.alert_acknowledged"),
			TargetType: "certificate_alert",
			TargetID:   alertID,
			Success:    true,
			Details: map[string]interface{}{
				"certificate_id":   alert.CertificateID,
				"certificate_type": alert.CertificateType,
				"severity":         string(alert.Severity),
				"days_until":       alert.DaysUntilExpiry,
			},
		})
	}

	s.logger.Info(ctx, "Certificate alert acknowledged", map[string]interface{}{
		"alert_id":        alertID,
		"tenant_id":       tenantID,
		"acknowledged_by": acknowledgedBy,
	})

	return nil
}

// ResolveAlert manually resolves an alert
func (s *CertificateMonitorService) ResolveAlert(ctx context.Context, tenantID, alertID, resolvedBy string) error {
	alert, err := s.alertRepo.GetByID(ctx, alertID)
	if err != nil {
		return fmt.Errorf("failed to get alert: %w", err)
	}

	if alert.TenantID != tenantID {
		return fmt.Errorf("alert does not belong to tenant")
	}

	if alert.Status == models.AlertStatusResolved {
		return fmt.Errorf("alert is already resolved")
	}

	now := time.Now()
	alert.Status = models.AlertStatusResolved
	alert.ResolvedAt = &now
	alert.ResolvedBy = &resolvedBy
	alert.UpdatedAt = now

	if err := s.alertRepo.Update(ctx, alert); err != nil {
		return fmt.Errorf("failed to update alert: %w", err)
	}

	// Audit log
	if s.auditLogger != nil {
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:    resolvedBy,
			TenantID:   tenantID,
			Action:     models.AuditAction("certificate.alert_resolved"),
			TargetType: "certificate_alert",
			TargetID:   alertID,
			Success:    true,
			Details: map[string]interface{}{
				"certificate_id":   alert.CertificateID,
				"certificate_type": alert.CertificateType,
				"severity":         string(alert.Severity),
				"days_until":       alert.DaysUntilExpiry,
			},
		})
	}

	s.logger.Info(ctx, "Certificate alert resolved", map[string]interface{}{
		"alert_id":   alertID,
		"tenant_id":  tenantID,
		"resolved_by": resolvedBy,
	})

	return nil
}

// GetActiveAlerts retrieves all active alerts for a tenant
func (s *CertificateMonitorService) GetActiveAlerts(ctx context.Context, tenantID string) ([]*models.CertificateAlert, error) {
	return s.alertRepo.GetActiveByTenant(ctx, tenantID)
}

// GetAlertByID retrieves a single alert by ID
func (s *CertificateMonitorService) GetAlertByID(ctx context.Context, tenantID, alertID string) (*models.CertificateAlert, error) {
	alert, err := s.alertRepo.GetByID(ctx, alertID)
	if err != nil {
		return nil, err
	}
	if alert.TenantID != tenantID {
		return nil, fmt.Errorf("alert not found")
	}
	return alert, nil
}

// GetAllTenantAlerts retrieves all alerts (active and resolved) for a tenant
func (s *CertificateMonitorService) GetAllTenantAlerts(ctx context.Context, tenantID string, limit int) ([]*models.CertificateAlert, error) {
	return s.alertRepo.GetByTenant(ctx, tenantID, limit)
}

// GetAlertSummary returns a summary of alerts by severity for a tenant
func (s *CertificateMonitorService) GetAlertSummary(ctx context.Context, tenantID string) (*AlertSummary, error) {
	alerts, err := s.alertRepo.GetActiveByTenant(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	summary := &AlertSummary{
		TenantID:    tenantID,
		Critical:    0,
		Warning:     0,
		Notice:      0,
		TotalActive: len(alerts),
		LastCheckAt: time.Now(),
	}

	for _, alert := range alerts {
		switch alert.Severity {
		case models.AlertSeverityCritical:
			summary.Critical++
		case models.AlertSeverityWarning:
			summary.Warning++
		case models.AlertSeverityNotice:
			summary.Notice++
		}
	}

	return summary, nil
}

// GetPlatformAlertSummary returns a summary of all alerts across all tenants
func (s *CertificateMonitorService) GetPlatformAlertSummary(ctx context.Context) (*PlatformAlertSummary, error) {
	alerts, err := s.alertRepo.GetAllActive(ctx)
	if err != nil {
		return nil, err
	}

	summary := &PlatformAlertSummary{
		Critical:    0,
		Warning:     0,
		Notice:      0,
		TotalActive: len(alerts),
		ByTenant:    make(map[string]int),
		ByType:      make(map[string]int),
		LastCheckAt: time.Now(),
	}

	for _, alert := range alerts {
		switch alert.Severity {
		case models.AlertSeverityCritical:
			summary.Critical++
		case models.AlertSeverityWarning:
			summary.Warning++
		case models.AlertSeverityNotice:
			summary.Notice++
		}

		summary.ByTenant[alert.TenantID]++
		summary.ByType[alert.CertificateType]++
	}

	return summary, nil
}

// ExpiryCheckResult represents the result of an expiry check run
type ExpiryCheckResult struct {
	CheckedAt      time.Time
	TotalChecked   int
	AlertsCreated  []string
	AlertsUpdated  []string
	AlertsResolved []string
	Errors         []string
}

// AlertSummary represents a summary of alerts for a tenant
type AlertSummary struct {
	TenantID    string
	Critical    int
	Warning     int
	Notice      int
	TotalActive int
	LastCheckAt time.Time
}

// PlatformAlertSummary represents a summary of alerts across all tenants
type PlatformAlertSummary struct {
	Critical    int
	Warning     int
	Notice      int
	TotalActive int
	ByTenant    map[string]int
	ByType      map[string]int
	LastCheckAt time.Time
}

// AlertReportOptions defines options for generating alert reports
type AlertReportOptions struct {
	Severity  *models.AlertSeverity `json:"severity,omitempty"`
	Status    *models.AlertStatus   `json:"status,omitempty"`
	CertType  *string               `json:"cert_type,omitempty"`
	StartDate *time.Time            `json:"start_date,omitempty"`
	EndDate   *time.Time            `json:"end_date,omitempty"`
}

// GenerateAlertReport generates a report of alerts based on options
func (s *CertificateMonitorService) GenerateAlertReport(ctx context.Context, opts *models.AlertReportOptions) ([]*models.CertificateAlert, error) {
	return s.alertRepo.Query(ctx, opts)
}
