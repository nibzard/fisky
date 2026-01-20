package repo

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	"fisky/src/internal/models"
	"fisky/src/pkg/errors"
)

// CertificateRepository handles certificate data persistence
type CertificateRepository struct {
	db *sqlx.DB
}

// NewCertificateRepository creates a new certificate repository
func NewCertificateRepository(db *sqlx.DB) *CertificateRepository {
	return &CertificateRepository{db: db}
}

// Create creates a new certificate record
func (r *CertificateRepository) Create(ctx context.Context, cert *models.Certificate) error {
	query := `
		INSERT INTO certificates (
			id, tenant_id, created_at, updated_at,
			type, status, storage_type, storage_path,
			common_name, organization, organizational_unit, country, oib,
			not_before, not_after,
			key_type, key_bits, key_id, key_storage,
			issuer_common_name, issuer_organization, is_self_signed,
			serial_number, sha256_fingerprint, pem_hash,
			key_usage, ext_key_usage,
			created_by, description, tags
		) VALUES (
			:id, :tenant_id, :created_at, :updated_at,
			:type, :status, :storage_type, :storage_path,
			:common_name, :organization, :organizational_unit, :country, :oib,
			:not_before, :not_after,
			:key_type, :key_bits, :key_id, :key_storage,
			:issuer_common_name, :issuer_organization, :is_self_signed,
			:serial_number, :sha256_fingerprint, :pem_hash,
			:key_usage, :ext_key_usage,
			:created_by, :description, :tags
		)
	`

	// Serialize tags to JSON array if present
	tagsJSON, err := json.Marshal(cert.Tags)
	if err != nil {
		return fmt.Errorf("failed to marshal tags: %w", err)
	}
	cert.Tags = nil // Clear for insert, will be restored

	keyUsageJSON, err := json.Marshal(cert.KeyUsage)
	if err != nil {
		return fmt.Errorf("failed to marshal key_usage: %w", err)
	}
	cert.KeyUsage = nil

	extKeyUsageJSON, err := json.Marshal(cert.ExtKeyUsage)
	if err != nil {
		return fmt.Errorf("failed to marshal ext_key_usage: %w", err)
	}
	cert.ExtKeyUsage = nil

	_, err = r.db.NamedExecContext(ctx, query, cert)
	if err != nil {
		return fmt.Errorf("failed to create certificate: %w", err)
	}

	// Restore tags
	json.Unmarshal(tagsJSON, &cert.Tags)
	json.Unmarshal(keyUsageJSON, &cert.KeyUsage)
	json.Unmarshal(extKeyUsageJSON, &cert.ExtKeyUsage)

	return nil
}

// GetByID retrieves a certificate by ID
func (r *CertificateRepository) GetByID(ctx context.Context, tenantID, id string) (*models.Certificate, error) {
	query := `
		SELECT id, tenant_id, created_at, updated_at,
			type, status, storage_type, storage_path,
			common_name, organization, organizational_unit, country, oib,
			not_before, not_after,
			key_type, key_bits, key_id, key_storage,
			issuer_common_name, issuer_organization, is_self_signed,
			serial_number, sha256_fingerprint, pem_hash,
			key_usage, ext_key_usage,
			rotation_of_id, rotated_by_id, rotation_started_at, rotation_completed_at,
			created_by, last_used_at, revoked_at, revoked_by, revoke_reason,
			description, tags
		FROM certificates
		WHERE id = $1 AND tenant_id = $2
	`

	var cert models.Certificate
	var tagsJSON, keyUsageJSON, extKeyUsageJSON []byte

	err := r.db.QueryRowContext(ctx, query, id, tenantID).Scan(
		&cert.ID, &cert.TenantID, &cert.CreatedAt, &cert.UpdatedAt,
		&cert.Type, &cert.Status, &cert.StorageType, &cert.StoragePath,
		&cert.CommonName, &cert.Organization, &cert.OrganizationalUnit, &cert.Country, &cert.OIB,
		&cert.NotBefore, &cert.NotAfter,
		&cert.KeyType, &cert.KeyBits, &cert.KeyID, &cert.KeyStorage,
		&cert.IssuerCommonName, &cert.IssuerOrganization, &cert.IsSelfSigned,
		&cert.serialNumber, &cert.SHA256Fingerprint, &cert.PEMHash,
		&keyUsageJSON, &extKeyUsageJSON,
		&cert.RotationOfID, &cert.RotatedByID, &cert.RotationStartedAt, &cert.RotationCompletedAt,
		&cert.CreatedBy, &cert.LastUsedAt, &cert.RevokedAt, &cert.RevokedBy, &cert.RevokeReason,
		&cert.Description, &tagsJSON,
	)

	if err == sql.ErrNoRows {
		return nil, &errors.ErrCertificateNotFound{ID: id}
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get certificate: %w", err)
	}

	// Deserialize JSON fields
	if len(tagsJSON) > 0 {
		json.Unmarshal(tagsJSON, &cert.Tags)
	}
	if len(keyUsageJSON) > 0 {
		json.Unmarshal(keyUsageJSON, &cert.KeyUsage)
	}
	if len(extKeyUsageJSON) > 0 {
		json.Unmarshal(extKeyUsageJSON, &cert.ExtKeyUsage)
	}

	return &cert, nil
}

// GetByType retrieves active certificates of a specific type for a tenant
func (r *CertificateRepository) GetByType(ctx context.Context, tenantID string, certType models.CertificateType) ([]*models.Certificate, error) {
	query := `
		SELECT id, tenant_id, created_at, updated_at,
			type, status, storage_type, storage_path,
			common_name, organization, organizational_unit, country, oib,
			not_before, not_after,
			key_type, key_bits, key_id, key_storage,
			issuer_common_name, issuer_organization, is_self_signed,
			serial_number, sha256_fingerprint, pem_hash,
			key_usage, ext_key_usage,
			rotation_of_id, rotated_by_id, rotation_started_at, rotation_completed_at,
			created_by, last_used_at, revoked_at, revoked_by, revoke_reason,
			description, tags
		FROM certificates
		WHERE tenant_id = $1 AND type = $2
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, tenantID, certType)
	if err != nil {
		return nil, fmt.Errorf("failed to query certificates by type: %w", err)
	}
	defer rows.Close()

	var certs []*models.Certificate
	for rows.Next() {
		var cert models.Certificate
		var tagsJSON, keyUsageJSON, extKeyUsageJSON []byte

		err := rows.Scan(
			&cert.ID, &cert.TenantID, &cert.CreatedAt, &cert.UpdatedAt,
			&cert.Type, &cert.Status, &cert.StorageType, &cert.StoragePath,
			&cert.CommonName, &cert.Organization, &cert.OrganizationalUnit, &cert.Country, &cert.OIB,
			&cert.NotBefore, &cert.NotAfter,
			&cert.KeyType, &cert.KeyBits, &cert.KeyID, &cert.KeyStorage,
			&cert.IssuerCommonName, &cert.IssuerOrganization, &cert.IsSelfSigned,
			&cert.serialNumber, &cert.SHA256Fingerprint, &cert.PEMHash,
			&keyUsageJSON, &extKeyUsageJSON,
			&cert.RotationOfID, &cert.RotatedByID, &cert.RotationStartedAt, &cert.RotationCompletedAt,
			&cert.CreatedBy, &cert.LastUsedAt, &cert.RevokedAt, &cert.RevokedBy, &cert.RevokeReason,
			&cert.Description, &tagsJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan certificate: %w", err)
		}

		// Deserialize JSON fields
		if len(tagsJSON) > 0 {
			json.Unmarshal(tagsJSON, &cert.Tags)
		}
		if len(keyUsageJSON) > 0 {
			json.Unmarshal(keyUsageJSON, &cert.KeyUsage)
		}
		if len(extKeyUsageJSON) > 0 {
			json.Unmarshal(extKeyUsageJSON, &cert.ExtKeyUsage)
		}

		certs = append(certs, &cert)
	}

	return certs, nil
}

// GetActiveByType retrieves the currently active certificate of a specific type
func (r *CertificateRepository) GetActiveByType(ctx context.Context, tenantID string, certType models.CertificateType) (*models.Certificate, error) {
	query := `
		SELECT id, tenant_id, created_at, updated_at,
			type, status, storage_type, storage_path,
			common_name, organization, organizational_unit, country, oib,
			not_before, not_after,
			key_type, key_bits, key_id, key_storage,
			issuer_common_name, issuer_organization, is_self_signed,
			serial_number, sha256_fingerprint, pem_hash,
			key_usage, ext_key_usage,
			rotation_of_id, rotated_by_id, rotation_started_at, rotation_completed_at,
			created_by, last_used_at, revoked_at, revoked_by, revoke_reason,
			description, tags
		FROM certificates
		WHERE tenant_id = $1 AND type = $2 AND status = 'active'
		ORDER BY created_at DESC
		LIMIT 1
	`

	var cert models.Certificate
	var tagsJSON, keyUsageJSON, extKeyUsageJSON []byte

	err := r.db.QueryRowContext(ctx, query, tenantID, certType).Scan(
		&cert.ID, &cert.TenantID, &cert.CreatedAt, &cert.UpdatedAt,
		&cert.Type, &cert.Status, &cert.StorageType, &cert.StoragePath,
		&cert.CommonName, &cert.Organization, &cert.OrganizationalUnit, &cert.Country, &cert.OIB,
		&cert.NotBefore, &cert.NotAfter,
		&cert.KeyType, &cert.KeyBits, &cert.KeyID, &cert.KeyStorage,
		&cert.IssuerCommonName, &cert.IssuerOrganization, &cert.IsSelfSigned,
		&cert.serialNumber, &cert.SHA256Fingerprint, &cert.PEMHash,
		&keyUsageJSON, &extKeyUsageJSON,
		&cert.RotationOfID, &cert.RotatedByID, &cert.RotationStartedAt, &cert.RotationCompletedAt,
		&cert.CreatedBy, &cert.LastUsedAt, &cert.RevokedAt, &cert.RevokedBy, &cert.RevokeReason,
		&cert.Description, &tagsJSON,
	)

	if err == sql.ErrNoRows {
		return nil, &errors.ErrCertificateNotFound{ID: fmt.Sprintf("%s:%s", certType, tenantID)}
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get active certificate: %w", err)
	}

	// Deserialize JSON fields
	if len(tagsJSON) > 0 {
		json.Unmarshal(tagsJSON, &cert.Tags)
	}
	if len(keyUsageJSON) > 0 {
		json.Unmarshal(keyUsageJSON, &cert.KeyUsage)
	}
	if len(extKeyUsageJSON) > 0 {
		json.Unmarshal(extKeyUsageJSON, &cert.ExtKeyUsage)
	}

	return &cert, nil
}

// Update updates certificate metadata
func (r *CertificateRepository) Update(ctx context.Context, cert *models.Certificate) error {
	cert.UpdatedAt = time.Now()

	query := `
		UPDATE certificates SET
			updated_at = :updated_at,
			status = :status,
			last_used_at = :last_used_at,
			revoked_at = :revoked_at,
			revoked_by = :revoked_by,
			revoke_reason = :revoke_reason,
			description = :description,
			tags = :tags,
			rotation_of_id = :rotation_of_id,
			rotated_by_id = :rotated_by_id,
			rotation_started_at = :rotation_started_at,
			rotation_completed_at = :rotation_completed_at
		WHERE id = :id AND tenant_id = :tenant_id
	`

	// Serialize tags for storage
	tagsJSON, err := json.Marshal(cert.Tags)
	if err != nil {
		return fmt.Errorf("failed to marshal tags: %w", err)
	}

	result, err := r.db.NamedExecContext(ctx, query, map[string]interface{}{
		"updated_at":              cert.UpdatedAt,
		"status":                  cert.Status,
		"last_used_at":            cert.LastUsedAt,
		"revoked_at":              cert.RevokedAt,
		"revoked_by":              cert.RevokedBy,
		"revoke_reason":           cert.RevokeReason,
		"description":             cert.Description,
		"tags":                    tagsJSON,
		"rotation_of_id":          cert.RotationOfID,
		"rotated_by_id":           cert.RotatedByID,
		"rotation_started_at":     cert.RotationStartedAt,
		"rotation_completed_at":   cert.RotationCompletedAt,
		"id":                      cert.ID,
		"tenant_id":               cert.TenantID,
	})

	if err != nil {
		return fmt.Errorf("failed to update certificate: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return &errors.ErrCertificateNotFound{ID: cert.ID}
	}

	return nil
}

// RecordUsage records a certificate usage event
func (r *CertificateRepository) RecordUsage(ctx context.Context, record *models.CertificateUsageRecord) error {
	query := `
		INSERT INTO certificate_usage_records (
			id, certificate_id, tenant_id, used_at, used_by, purpose, success, error, metadata
		) VALUES (
			:id, :certificate_id, :tenant_id, :used_at, :used_by, :purpose, :success, :error, :metadata
		)
	`

	_, err := r.db.NamedExecContext(ctx, query, record)
	if err != nil {
		return fmt.Errorf("failed to record certificate usage: %w", err)
	}

	// Also update last_used_at on the certificate
	updateQuery := `
		UPDATE certificates SET last_used_at = $1
		WHERE id = $2 AND tenant_id = $3
	`
	_, err = r.db.ExecContext(ctx, updateQuery, record.UsedAt, record.CertificateID, record.TenantID)
	if err != nil {
		return fmt.Errorf("failed to update certificate last_used_at: %w", err)
	}

	return nil
}

// GetExpiringCertificates retrieves certificates expiring within the given duration
func (r *CertificateRepository) GetExpiringCertificates(ctx context.Context, before time.Time) ([]*models.Certificate, error) {
	query := `
		SELECT id, tenant_id, created_at, updated_at,
			type, status, storage_type, storage_path,
			common_name, organization, organizational_unit, country, oib,
			not_before, not_after,
			key_type, key_bits, key_id, key_storage,
			issuer_common_name, issuer_organization, is_self_signed,
			serial_number, sha256_fingerprint, pem_hash,
			key_usage, ext_key_usage,
			rotation_of_id, rotated_by_id, rotation_started_at, rotation_completed_at,
			created_by, last_used_at, revoked_at, revoked_by, revoke_reason,
			description, tags
		FROM certificates
		WHERE not_after <= $1 AND status = 'active'
		ORDER BY not_after ASC
	`

	rows, err := r.db.QueryContext(ctx, query, before)
	if err != nil {
		return nil, fmt.Errorf("failed to query expiring certificates: %w", err)
	}
	defer rows.Close()

	var certs []*models.Certificate
	for rows.Next() {
		var cert models.Certificate
		var tagsJSON, keyUsageJSON, extKeyUsageJSON []byte

		err := rows.Scan(
			&cert.ID, &cert.TenantID, &cert.CreatedAt, &cert.UpdatedAt,
			&cert.Type, &cert.Status, &cert.StorageType, &cert.StoragePath,
			&cert.CommonName, &cert.Organization, &cert.OrganizationalUnit, &cert.Country, &cert.OIB,
			&cert.NotBefore, &cert.NotAfter,
			&cert.KeyType, &cert.KeyBits, &cert.KeyID, &cert.KeyStorage,
			&cert.IssuerCommonName, &cert.IssuerOrganization, &cert.IsSelfSigned,
			&cert.serialNumber, &cert.SHA256Fingerprint, &cert.PEMHash,
			&keyUsageJSON, &extKeyUsageJSON,
			&cert.RotationOfID, &cert.RotatedByID, &cert.RotationStartedAt, &cert.RotationCompletedAt,
			&cert.CreatedBy, &cert.LastUsedAt, &cert.RevokedAt, &cert.RevokedBy, &cert.RevokeReason,
			&cert.Description, &tagsJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan expiring certificate: %w", err)
		}

		// Deserialize JSON fields
		if len(tagsJSON) > 0 {
			json.Unmarshal(tagsJSON, &cert.Tags)
		}
		if len(keyUsageJSON) > 0 {
			json.Unmarshal(keyUsageJSON, &cert.KeyUsage)
		}
		if len(extKeyUsageJSON) > 0 {
			json.Unmarshal(extKeyUsageJSON, &cert.ExtKeyUsage)
		}

		certs = append(certs, &cert)
	}

	return certs, nil
}

// GetAllActive retrieves all active certificates across all tenants
func (r *CertificateRepository) GetAllActive(ctx context.Context) ([]*models.Certificate, error) {
	query := `
		SELECT id, tenant_id, created_at, updated_at,
			type, status, storage_type, storage_path,
			common_name, organization, organizational_unit, country, oib,
			not_before, not_after,
			key_type, key_bits, key_id, key_storage,
			issuer_common_name, issuer_organization, is_self_signed,
			serial_number, sha256_fingerprint, pem_hash,
			key_usage, ext_key_usage,
			rotation_of_id, rotated_by_id, rotation_started_at, rotation_completed_at,
			created_by, last_used_at, revoked_at, revoked_by, revoke_reason,
			description, tags
		FROM certificates
		WHERE status = 'active'
		ORDER BY not_after ASC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query active certificates: %w", err)
	}
	defer rows.Close()

	var certs []*models.Certificate
	for rows.Next() {
		var cert models.Certificate
		var tagsJSON, keyUsageJSON, extKeyUsageJSON []byte

		err := rows.Scan(
			&cert.ID, &cert.TenantID, &cert.CreatedAt, &cert.UpdatedAt,
			&cert.Type, &cert.Status, &cert.StorageType, &cert.StoragePath,
			&cert.CommonName, &cert.Organization, &cert.OrganizationalUnit, &cert.Country, &cert.OIB,
			&cert.NotBefore, &cert.NotAfter,
			&cert.KeyType, &cert.KeyBits, &cert.KeyID, &cert.KeyStorage,
			&cert.IssuerCommonName, &cert.IssuerOrganization, &cert.IsSelfSigned,
			&cert.serialNumber, &cert.SHA256Fingerprint, &cert.PEMHash,
			&keyUsageJSON, &extKeyUsageJSON,
			&cert.RotationOfID, &cert.RotatedByID, &cert.RotationStartedAt, &cert.RotationCompletedAt,
			&cert.CreatedBy, &cert.LastUsedAt, &cert.RevokedAt, &cert.RevokedBy, &cert.RevokeReason,
			&cert.Description, &tagsJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan active certificate: %w", err)
		}

		// Deserialize JSON fields
		if len(tagsJSON) > 0 {
			json.Unmarshal(tagsJSON, &cert.Tags)
		}
		if len(keyUsageJSON) > 0 {
			json.Unmarshal(keyUsageJSON, &cert.KeyUsage)
		}
		if len(extKeyUsageJSON) > 0 {
			json.Unmarshal(extKeyUsageJSON, &cert.ExtKeyUsage)
		}

		certs = append(certs, &cert)
	}

	return certs, nil
}

// Revoke revokes a certificate
func (r *CertificateRepository) Revoke(ctx context.Context, tenantID, id string, revokedBy string, reason string) error {
	query := `
		UPDATE certificates SET
			status = 'revoked',
			revoked_at = $1,
			revoked_by = $2,
			revoke_reason = $3,
			updated_at = $4
		WHERE id = $5 AND tenant_id = $6
	`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query, now, revokedBy, reason, now, id, tenantID)
	if err != nil {
		return fmt.Errorf("failed to revoke certificate: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return &errors.ErrCertificateNotFound{ID: id}
	}

	return nil
}
