package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"fisky/src/internal/models"
)

// AlertRepository handles certificate alert persistence
type AlertRepository struct {
	db *sqlx.DB
}

// NewAlertRepository creates a new alert repository
func NewAlertRepository(db *sqlx.DB) *AlertRepository {
	return &AlertRepository{db: db}
}

// Create creates a new certificate alert
func (r *AlertRepository) Create(ctx context.Context, alert *models.CertificateAlert) error {
	query := `
		INSERT INTO certificate_alerts (
			id, tenant_id, certificate_id, certificate_type,
			severity, status, not_after, days_until_expiry,
			message, action_required, created_at, updated_at,
			resolved_at, acked_at, acked_by, resolved_by,
			common_name, issuer
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
	`
	_, err := r.db.ExecContext(ctx, query,
		alert.ID, alert.TenantID, alert.CertificateID, alert.CertificateType,
		alert.Severity, alert.Status, alert.NotAfter, alert.DaysUntilExpiry,
		alert.Message, alert.ActionRequired, alert.CreatedAt, alert.UpdatedAt,
		alert.ResolvedAt, alert.AckedAt, alert.AckedBy, alert.ResolvedBy,
		alert.CommonName, alert.Issuer,
	)
	return err
}

// Update updates an existing certificate alert
func (r *AlertRepository) Update(ctx context.Context, alert *models.CertificateAlert) error {
	query := `
		UPDATE certificate_alerts SET
			severity = $2,
			status = $3,
			days_until_expiry = $4,
			message = $5,
			action_required = $6,
			updated_at = $7,
			resolved_at = $8,
			acked_at = $9,
			acked_by = $10,
			resolved_by = $11
		WHERE id = $1
	`
	_, err := r.db.ExecContext(ctx, query,
		alert.ID, alert.Severity, alert.Status, alert.DaysUntilExpiry,
		alert.Message, alert.ActionRequired, alert.UpdatedAt,
		alert.ResolvedAt, alert.AckedAt, alert.AckedBy, alert.ResolvedBy,
	)
	return err
}

// GetByID retrieves an alert by ID
func (r *AlertRepository) GetByID(ctx context.Context, id string) (*models.CertificateAlert, error) {
	query := `
		SELECT id, tenant_id, certificate_id, certificate_type,
			severity, status, not_after, days_until_expiry,
			message, action_required, created_at, updated_at,
			resolved_at, acked_at, acked_by, resolved_by,
			common_name, issuer
		FROM certificate_alerts
		WHERE id = $1
	`
	row := r.db.QueryRowContext(ctx, query, id)

	alert := &models.CertificateAlert{}
	err := row.Scan(
		&alert.ID, &alert.TenantID, &alert.CertificateID, &alert.CertificateType,
		&alert.Severity, &alert.Status, &alert.NotAfter, &alert.DaysUntilExpiry,
		&alert.Message, &alert.ActionRequired, &alert.CreatedAt, &alert.UpdatedAt,
		&alert.ResolvedAt, &alert.AckedAt, &alert.AckedBy, &alert.ResolvedBy,
		&alert.CommonName, &alert.Issuer,
	)

	if err != nil {
		return nil, fmt.Errorf("alert not found: %w", err)
	}

	return alert, nil
}

// GetActiveByTenant retrieves all active alerts for a tenant
func (r *AlertRepository) GetActiveByTenant(ctx context.Context, tenantID string) ([]*models.CertificateAlert, error) {
	query := `
		SELECT id, tenant_id, certificate_id, certificate_type,
			severity, status, not_after, days_until_expiry,
			message, action_required, created_at, updated_at,
			resolved_at, acked_at, acked_by, resolved_by,
			common_name, issuer
		FROM certificate_alerts
		WHERE tenant_id = $1 AND status = 'active'
		ORDER BY severity DESC, days_until_expiry ASC
	`
	return r.queryAlerts(ctx, query, tenantID)
}

// GetByTenant retrieves all alerts for a tenant
func (r *AlertRepository) GetByTenant(ctx context.Context, tenantID string, limit int) ([]*models.CertificateAlert, error) {
	query := `
		SELECT id, tenant_id, certificate_id, certificate_type,
			severity, status, not_after, days_until_expiry,
			message, action_required, created_at, updated_at,
			resolved_at, acked_at, acked_by, resolved_by,
			common_name, issuer
		FROM certificate_alerts
		WHERE tenant_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`
	return r.queryAlerts(ctx, query, tenantID, limit)
}

// GetActiveByCertificate retrieves the active alert for a certificate
func (r *AlertRepository) GetActiveByCertificate(ctx context.Context, certID string) (*models.CertificateAlert, error) {
	query := `
		SELECT id, tenant_id, certificate_id, certificate_type,
			severity, status, not_after, days_until_expiry,
			message, action_required, created_at, updated_at,
			resolved_at, acked_at, acked_by, resolved_by,
			common_name, issuer
		FROM certificate_alerts
		WHERE certificate_id = $1 AND status = 'active'
		ORDER BY created_at DESC
		LIMIT 1
	`
	row := r.db.QueryRowContext(ctx, query, certID)

	alert := &models.CertificateAlert{}
	err := row.Scan(
		&alert.ID, &alert.TenantID, &alert.CertificateID, &alert.CertificateType,
		&alert.Severity, &alert.Status, &alert.NotAfter, &alert.DaysUntilExpiry,
		&alert.Message, &alert.ActionRequired, &alert.CreatedAt, &alert.UpdatedAt,
		&alert.ResolvedAt, &alert.AckedAt, &alert.AckedBy, &alert.ResolvedBy,
		&alert.CommonName, &alert.Issuer,
	)

	if err != nil {
		return nil, err
	}

	return alert, nil
}

// GetAllActive retrieves all active alerts across all tenants
func (r *AlertRepository) GetAllActive(ctx context.Context) ([]*models.CertificateAlert, error) {
	query := `
		SELECT id, tenant_id, certificate_id, certificate_type,
			severity, status, not_after, days_until_expiry,
			message, action_required, created_at, updated_at,
			resolved_at, acked_at, acked_by, resolved_by,
			common_name, issuer
		FROM certificate_alerts
		WHERE status = 'active'
		ORDER BY severity DESC, days_until_expiry ASC
	`
	return r.queryAlerts(ctx, query)
}

// Query retrieves alerts based on filter options
func (r *AlertRepository) Query(ctx context.Context, opts *models.AlertReportOptions) ([]*models.CertificateAlert, error) {
	query := `
		SELECT id, tenant_id, certificate_id, certificate_type,
			severity, status, not_after, days_until_expiry,
			message, action_required, created_at, updated_at,
			resolved_at, acked_at, acked_by, resolved_by,
			common_name, issuer
		FROM certificate_alerts
		WHERE 1=1
	`
	args := []interface{}{}
	argIdx := 1

	if opts.Severity != nil {
		query += fmt.Sprintf(" AND severity = $%d", argIdx)
		args = append(args, *opts.Severity)
		argIdx++
	}

	if opts.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, *opts.Status)
		argIdx++
	}

	if opts.CertType != nil {
		query += fmt.Sprintf(" AND certificate_type = $%d", argIdx)
		args = append(args, *opts.CertType)
		argIdx++
	}

	if opts.StartDate != nil {
		query += fmt.Sprintf(" AND created_at >= $%d", argIdx)
		args = append(args, *opts.StartDate)
		argIdx++
	}

	if opts.EndDate != nil {
		query += fmt.Sprintf(" AND created_at <= $%d", argIdx)
		args = append(args, *opts.EndDate)
		argIdx++
	}

	query += " ORDER BY created_at DESC"

	return r.queryAlerts(ctx, query, args...)
}

// Delete deletes an alert
func (r *AlertRepository) Delete(ctx context.Context, id string) error {
	query := `DELETE FROM certificate_alerts WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

// DeleteOld deletes alerts older than the given date
func (r *AlertRepository) DeleteOld(ctx context.Context, olderThan time.Time) error {
	query := `DELETE FROM certificate_alerts WHERE resolved_at IS NOT NULL AND resolved_at < $1`
	_, err := r.db.ExecContext(ctx, query, olderThan)
	return err
}

// queryAlerts is a helper that executes a query and returns a slice of alerts
func (r *AlertRepository) queryAlerts(ctx context.Context, query string, args ...interface{}) ([]*models.CertificateAlert, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []*models.CertificateAlert
	for rows.Next() {
		alert := &models.CertificateAlert{}
		err := rows.Scan(
			&alert.ID, &alert.TenantID, &alert.CertificateID, &alert.CertificateType,
			&alert.Severity, &alert.Status, &alert.NotAfter, &alert.DaysUntilExpiry,
			&alert.Message, &alert.ActionRequired, &alert.CreatedAt, &alert.UpdatedAt,
			&alert.ResolvedAt, &alert.AckedAt, &alert.AckedBy, &alert.ResolvedBy,
			&alert.CommonName, &alert.Issuer,
		)
		if err != nil {
			return nil, err
		}
		alerts = append(alerts, alert)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return alerts, nil
}
