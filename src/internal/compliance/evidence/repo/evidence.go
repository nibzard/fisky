package repo

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"fisky/src/internal/compliance/evidence/models"
)

// EvidenceRepository is the interface for evidence persistence.
type EvidenceRepository interface {
	// Store saves evidence to the repository.
	Store(evidence *models.Evidence) error

	// Get retrieves evidence by ID.
	Get(id string) (*models.Evidence, error)

	// List retrieves evidence matching the given filter.
	List(filter *models.EvidenceFilter) ([]*models.Evidence, error)

	// ListByControl retrieves all evidence for a specific control.
	ListByControl(controlID string) ([]*models.Evidence, error)

	// Update updates an existing evidence record.
	Update(evidence *models.Evidence) error

	// Delete marks evidence as deleted (soft delete).
	Delete(id string) error

	// ListExpiring retrieves evidence expiring within the given duration.
	ListExpiring(within time.Duration) ([]*models.Evidence, error)

	// ListExpired retrieves evidence that has expired.
	ListExpired() ([]*models.Evidence, error)

	// ListNeedingReview retrieves evidence that needs periodic review.
	ListNeedingReview() ([]*models.Evidence, error)
}

// PostgresEvidenceRepository implements EvidenceRepository for PostgreSQL.
type PostgresEvidenceRepository struct {
	db *sql.DB
}

// NewPostgresEvidenceRepository creates a new PostgreSQL evidence repository.
func NewPostgresEvidenceRepository(db *sql.DB) *PostgresEvidenceRepository {
	return &PostgresEvidenceRepository{db: db}
}

// Store saves evidence to the database.
func (r *PostgresEvidenceRepository) Store(evidence *models.Evidence) error {
	ctx := context.Background()
	query := `
		INSERT INTO compliance_evidence (
			id, control_id, type, title, description, location, storage_type,
			format, hash, size_bytes, collected_at, collected_by, valid_from,
			valid_until, retention_until, status, confidential, automated,
			review_frequency, last_reviewed_at, last_reviewed_by, tags, metadata,
			tenant_id, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15,
			$16, $17, $18, $19, $20, $21, $22, $23, $24, $25, $26)
		ON CONFLICT (id) DO UPDATE SET
			control_id = EXCLUDED.control_id,
			type = EXCLUDED.type,
			title = EXCLUDED.title,
			description = EXCLUDED.description,
			location = EXCLUDED.location,
			storage_type = EXCLUDED.storage_type,
			format = EXCLUDED.format,
			hash = EXCLUDED.hash,
			size_bytes = EXCLUDED.size_bytes,
			collected_at = EXCLUDED.collected_at,
			collected_by = EXCLUDED.collected_by,
			valid_from = EXCLUDED.valid_from,
			valid_until = EXCLUDED.valid_until,
			retention_until = EXCLUDED.retention_until,
			status = EXCLUDED.status,
			confidential = EXCLUDED.confidential,
			automated = EXCLUDED.automated,
			review_frequency = EXCLUDED.review_frequency,
			last_reviewed_at = EXCLUDED.last_reviewed_at,
			last_reviewed_by = EXCLUDED.last_reviewed_by,
			tags = EXCLUDED.tags,
			metadata = EXCLUDED.metadata,
			tenant_id = EXCLUDED.tenant_id,
			updated_at = EXCLUDED.updated_at
	`

	tagsJSON, err := json.Marshal(evidence.Tags)
	if err != nil {
		return fmt.Errorf("marshaling tags: %w", err)
	}

	metadataJSON, err := json.Marshal(evidence.Metadata)
	if err != nil {
		return fmt.Errorf("marshaling metadata: %w", err)
	}

	now := time.Now()
	if evidence.CreatedAt.IsZero() {
		evidence.CreatedAt = now
	}
	evidence.UpdatedAt = now

	_, err = r.db.ExecContext(ctx, query,
		evidence.ID,
		evidence.ControlID,
		evidence.Type,
		evidence.Title,
		evidence.Description,
		evidence.Location,
		evidence.StorageType,
		evidence.Format,
		evidence.Hash,
		evidence.SizeBytes,
		evidence.CollectedAt,
		evidence.CollectedBy,
		evidence.ValidFrom,
		evidence.ValidUntil,
		evidence.RetentionUntil,
		evidence.Status,
		evidence.Confidential,
		evidence.Automated,
		evidence.ReviewFrequency,
		evidence.LastReviewedAt,
		evidence.LastReviewedBy,
		tagsJSON,
		metadataJSON,
		evidence.TenantID,
		evidence.CreatedAt,
		evidence.UpdatedAt,
	)

	return err
}

// Get retrieves evidence by ID.
func (r *PostgresEvidenceRepository) Get(id string) (*models.Evidence, error) {
	ctx := context.Background()
	query := `
		SELECT id, control_id, type, title, description, location, storage_type,
			format, hash, size_bytes, collected_at, collected_by, valid_from,
			valid_until, retention_until, status, confidential, automated,
			review_frequency, last_reviewed_at, last_reviewed_by, tags, metadata,
			tenant_id, created_at, updated_at
		FROM compliance_evidence
		WHERE id = $1
	`

	row := r.db.QueryRowContext(ctx, query, id)
	return r.scanEvidence(row)
}

// List retrieves evidence matching the given filter.
func (r *PostgresEvidenceRepository) List(filter *models.EvidenceFilter) ([]*models.Evidence, error) {
	ctx := context.Background()
	query := `
		SELECT id, control_id, type, title, description, location, storage_type,
			format, hash, size_bytes, collected_at, collected_by, valid_from,
			valid_until, retention_until, status, confidential, automated,
			review_frequency, last_reviewed_at, last_reviewed_by, tags, metadata,
			tenant_id, created_at, updated_at
		FROM compliance_evidence
		WHERE 1=1
	`
	args := []interface{}{}
	argIdx := 1

	if filter != nil {
		if filter.ControlID != nil {
			query += fmt.Sprintf(" AND control_id = $%d", argIdx)
			args = append(args, *filter.ControlID)
			argIdx++
		}
		if filter.Type != nil {
			query += fmt.Sprintf(" AND type = $%d", argIdx)
			args = append(args, *filter.Type)
			argIdx++
		}
		if filter.Status != nil {
			query += fmt.Sprintf(" AND status = $%d", argIdx)
			args = append(args, *filter.Status)
			argIdx++
		}
		if filter.Confidential != nil {
			query += fmt.Sprintf(" AND confidential = $%d", argIdx)
			args = append(args, *filter.Confidential)
			argIdx++
		}
		if filter.Automated != nil {
			query += fmt.Sprintf(" AND automated = $%d", argIdx)
			args = append(args, *filter.Automated)
			argIdx++
		}
		if filter.TenantID != nil {
			query += fmt.Sprintf(" AND tenant_id = $%d", argIdx)
			args = append(args, *filter.TenantID)
			argIdx++
		}
		if filter.ExpiringBefore != nil {
			query += fmt.Sprintf(" AND valid_until < $%d", argIdx)
			args = append(args, *filter.ExpiringBefore)
			argIdx++
		}
		if filter.ExpiringAfter != nil {
			query += fmt.Sprintf(" AND valid_until > $%d", argIdx)
			args = append(args, *filter.ExpiringAfter)
			argIdx++
		}
		if filter.CollectedAfter != nil {
			query += fmt.Sprintf(" AND collected_at >= $%d", argIdx)
			args = append(args, *filter.CollectedAfter)
			argIdx++
		}
		if filter.CollectedBefore != nil {
			query += fmt.Sprintf(" AND collected_at <= $%d", argIdx)
			args = append(args, *filter.CollectedBefore)
			argIdx++
		}
		if len(filter.Tags) > 0 {
			query += fmt.Sprintf(" AND tags && $%d", argIdx)
			args = append(args, filter.Tags)
			argIdx++
		}

		// Sorting
		sortBy := "created_at"
		if filter.SortBy != "" {
			sortBy = filter.SortBy
		}
		sortOrder := "DESC"
		if filter.SortOrder == "asc" {
			sortOrder = "ASC"
		}
		query += fmt.Sprintf(" ORDER BY %s %s", sortBy, sortOrder)

		// Pagination
		if filter.Limit != nil {
			query += fmt.Sprintf(" LIMIT $%d", argIdx)
			args = append(args, *filter.Limit)
			argIdx++
		}
		if filter.Offset != nil {
			query += fmt.Sprintf(" OFFSET $%d", argIdx)
			args = append(args, *filter.Offset)
			argIdx++
		}
	}

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var evidence []*models.Evidence
	for rows.Next() {
		e, err := r.scanEvidence(rows)
		if err != nil {
			return nil, err
		}
		evidence = append(evidence, e)
	}

	return evidence, rows.Err()
}

// ListByControl retrieves all evidence for a specific control.
func (r *PostgresEvidenceRepository) ListByControl(controlID string) ([]*models.Evidence, error) {
	filter := &models.EvidenceFilter{
		ControlID: &controlID,
	}
	return r.List(filter)
}

// Update updates an existing evidence record.
func (r *PostgresEvidenceRepository) Update(evidence *models.Evidence) error {
	evidence.UpdatedAt = time.Now()
	return r.Store(evidence)
}

// Delete marks evidence as deleted (soft delete).
func (r *PostgresEvidenceRepository) Delete(id string) error {
	ctx := context.Background()
	query := `DELETE FROM compliance_evidence WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}

// ListExpiring retrieves evidence expiring within the given duration.
func (r *PostgresEvidenceRepository) ListExpiring(within time.Duration) ([]*models.Evidence, error) {
	expiryCutoff := time.Now().Add(within)
	filter := &models.EvidenceFilter{
		ExpiringBefore: &expiryCutoff,
		Status:         ptr(models.EvidenceStatusValid),
	}
	return r.List(filter)
}

// ListExpired retrieves evidence that has expired.
func (r *PostgresEvidenceRepository) ListExpired() ([]*models.Evidence, error) {
	filter := &models.EvidenceFilter{
		ExpiringBefore: ptr(time.Now()),
		Status:         ptr(models.EvidenceStatusValid),
	}
	return r.List(filter)
}

// ListNeedingReview retrieves evidence that needs periodic review.
func (r *PostgresEvidenceRepository) ListNeedingReview() ([]*models.Evidence, error) {
	ctx := context.Background()
	query := `
		SELECT id, control_id, type, title, description, location, storage_type,
			format, hash, size_bytes, collected_at, collected_by, valid_from,
			valid_until, retention_until, status, confidential, automated,
			review_frequency, last_reviewed_at, last_reviewed_by, tags, metadata,
			tenant_id, created_at, updated_at
		FROM compliance_evidence
		WHERE review_frequency IS NOT NULL
			AND status IN ('valid', 'expiring')
			AND (last_reviewed_at IS NULL
				 OR last_reviewed_at < CASE
					WHEN review_frequency = 'monthly' THEN NOW() - INTERVAL '30 days'
					WHEN review_frequency = 'quarterly' THEN NOW() - INTERVAL '90 days'
					WHEN review_frequency = 'annually' THEN NOW() - INTERVAL '365 days'
					ELSE NOW() - INTERVAL '180 days'
				END)
		ORDER BY last_reviewed_at ASC NULLS FIRST
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var evidence []*models.Evidence
	for rows.Next() {
		e, err := r.scanEvidence(rows)
		if err != nil {
			return nil, err
		}
		evidence = append(evidence, e)
	}

	return evidence, rows.Err()
}

// scanEvidence scans a row into an Evidence struct.
func (r *PostgresEvidenceRepository) scanEvidence(row scanner) (*models.Evidence, error) {
	var e models.Evidence
	var tagsJSON, metadataJSON []byte

	err := row.Scan(
		&e.ID,
		&e.ControlID,
		&e.Type,
		&e.Title,
		&e.Description,
		&e.Location,
		&e.StorageType,
		&e.Format,
		&e.Hash,
		&e.SizeBytes,
		&e.CollectedAt,
		&e.CollectedBy,
		&e.ValidFrom,
		&e.ValidUntil,
		&e.RetentionUntil,
		&e.Status,
		&e.Confidential,
		&e.Automated,
		&e.ReviewFrequency,
		&e.LastReviewedAt,
		&e.LastReviewedBy,
		&tagsJSON,
		&metadataJSON,
		&e.TenantID,
		&e.CreatedAt,
		&e.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if len(tagsJSON) > 0 {
		if err := json.Unmarshal(tagsJSON, &e.Tags); err != nil {
			return nil, fmt.Errorf("unmarshaling tags: %w", err)
		}
	}

	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &e.Metadata); err != nil {
			return nil, fmt.Errorf("unmarshaling metadata: %w", err)
		}
	}

	return &e, nil
}

// scanner is an interface for scanning rows, compatible with both *sql.Row and *sql.Rows.
type scanner interface {
	Scan(dest ...interface{}) error
}

// ptr returns a pointer to the given value.
func ptr[T any](v T) *T {
	return &v
}
