package service

import (
	"context"
	"fisky/src/internal/models"
	"fisky/src/internal/repo"
	"fisky/src/pkg/errors"
	"testing"
	"time"
)

// mockAuditRepository is a mock implementation for testing
type mockAuditRepository struct {
	entries   map[string]*models.AuditLog
	createErr error
	getErr    error
}

func newMockAuditRepository() *mockAuditRepository {
	return &mockAuditRepository{
		entries: make(map[string]*models.AuditLog),
	}
}

func (m *mockAuditRepository) Create(ctx context.Context, entry *models.AuditLog) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.entries[entry.ID] = entry
	return nil
}

func (m *mockAuditRepository) GetByID(ctx context.Context, id string) (*models.AuditLog, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	entry, ok := m.entries[id]
	if !ok {
		return nil, errors.ErrAuditLogNotFound
	}
	return entry, nil
}

func (m *mockAuditRepository) List(ctx context.Context, filter repo.AuditFilter) ([]*models.AuditLog, error) {
	result := make([]*models.AuditLog, 0, len(m.entries))
	for _, e := range m.entries {
		result = append(result, e)
	}
	return result, nil
}

func (m *mockAuditRepository) ListByTenant(ctx context.Context, tenantID string, filter repo.AuditFilter) ([]*models.AuditLog, error) {
	var result []*models.AuditLog
	for _, e := range m.entries {
		if e.TenantID == tenantID {
			result = append(result, e)
		}
	}
	return result, nil
}

func (m *mockAuditRepository) ListByTarget(ctx context.Context, targetType, targetID string, filter repo.AuditFilter) ([]*models.AuditLog, error) {
	var result []*models.AuditLog
	for _, e := range m.entries {
		if e.TargetType == targetType && e.TargetID == targetID {
			result = append(result, e)
		}
	}
	return result, nil
}

func (m *mockAuditRepository) ListByActor(ctx context.Context, actorID string, filter repo.AuditFilter) ([]*models.AuditLog, error) {
	var result []*models.AuditLog
	for _, e := range m.entries {
		if e.ActorID == actorID {
			result = append(result, e)
		}
	}
	return result, nil
}

func (m *mockAuditRepository) ExportForAccountant(ctx context.Context, tenantID string, startDate, endDate time.Time) ([]byte, error) {
	return []byte("timestamp,actor,action,target,details,success\n"), nil
}

func TestAuditLogger_Log(t *testing.T) {
	tests := []struct {
		name    string
		entry   *models.AuditLog
		ctx     context.Context
		wantErr bool
	}{
		{
			name: "valid audit log",
			entry: &models.AuditLog{
				Action:     models.AuditActionInvoiceCreated,
				TargetType: "invoice",
				TargetID:   "INV-001",
				Success:    true,
				Details:    map[string]interface{}{"amount": 100.0},
			},
			ctx:     WithTenantContext(context.Background(), "tenant-1", "user-1", models.RoleOwner, "John Doe"),
			wantErr: false,
		},
		{
			name: "auto-generates ID",
			entry: &models.AuditLog{
				Action:     models.AuditActionInvoiceSent,
				TargetType: "invoice",
				TargetID:   "INV-002",
				Success:    true,
			},
			ctx:     WithTenantContext(context.Background(), "tenant-1", "user-1", models.RoleOwner, "Jane Doe"),
			wantErr: false,
		},
		{
			name: "auto-sets timestamp",
			entry: &models.AuditLog{
				ID:         "audit-001",
				Action:     models.AuditActionInvoiceAccepted,
				TargetType: "invoice",
				TargetID:   "INV-003",
				Success:    true,
			},
			ctx:     WithTenantContext(context.Background(), "tenant-1", "user-1", models.RoleUser, "Bob Smith"),
			wantErr: false,
		},
		{
			name: "validates missing tenant ID",
			entry: &models.AuditLog{
				Action:     models.AuditActionInvoiceCreated,
				TargetType: "invoice",
				TargetID:   "INV-001",
				Success:    true,
			},
			ctx:     context.Background(),
			wantErr: true,
		},
		{
			name: "validates missing action",
			entry: &models.AuditLog{
				TargetType: "invoice",
				TargetID:   "INV-001",
				Success:    true,
			},
			ctx:     WithTenantContext(context.Background(), "tenant-1", "user-1", models.RoleOwner, "John Doe"),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockAuditRepository()
			logger := NewAuditLogger(repo)

			err := logger.Log(tt.ctx, tt.entry)

			if (err != nil) != tt.wantErr {
				t.Errorf("Log() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr && tt.entry.ID == "" {
				t.Error("Log() should auto-generate ID when not provided")
			}

			if !tt.wantErr && tt.entry.CreatedAt.IsZero() {
				t.Error("Log() should auto-set timestamp when not provided")
			}
		})
	}
}

func TestAuditLogger_LogAction(t *testing.T) {
	tests := []struct {
		name      string
		action    models.AuditAction
		targetType string
		targetID   string
		success   bool
		details   map[string]interface{}
		ctx       context.Context
		wantErr   bool
	}{
		{
			name:      "simple action logging",
			action:    models.AuditActionInvoiceCreated,
			targetType: "invoice",
			targetID:   "INV-001",
			success:   true,
			details:   map[string]interface{}{"amount": 100.0},
			ctx:       WithTenantContext(context.Background(), "tenant-1", "user-1", models.RoleOwner, "John Doe"),
			wantErr:   false,
		},
		{
			name:      "failed action logging",
			action:    models.AuditActionInvoiceRejected,
			targetType: "invoice",
			targetID:   "INV-002",
			success:   false,
			details:   map[string]interface{}{"reason": "invalid data"},
			ctx:       WithTenantContext(context.Background(), "tenant-1", "user-1", models.RoleUser, "Jane Doe"),
			wantErr:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockAuditRepository()
			logger := NewAuditLogger(repo)

			err := logger.LogAction(tt.ctx, tt.action, tt.targetType, tt.targetID, tt.success, tt.details)

			if (err != nil) != tt.wantErr {
				t.Errorf("LogAction() error = %v, wantErr %v", err, tt.wantErr)
			}

			if !tt.wantErr {
				// Verify the entry was created with correct fields
				found := false
				for _, entry := range repo.entries {
					if entry.Action == tt.action && entry.TargetID == tt.targetID {
						found = true
						if entry.Success != tt.success {
							t.Errorf("LogAction() success = %v, want %v", entry.Success, tt.success)
						}
					}
				}
				if !found {
					t.Error("LogAction() entry was not created in repository")
				}
			}
		})
	}
}

func TestAuditLogger_LogWithState(t *testing.T) {
	ctx := WithTenantContext(context.Background(), "tenant-1", "user-1", models.RoleOwner, "John Doe")
	repo := newMockAuditRepository()
	logger := NewAuditLogger(repo)

	beforeState := map[string]interface{}{"status": "draft"}
	afterState := map[string]interface{}{"status": "sent"}

	err := logger.LogWithState(ctx, models.AuditActionInvoiceSent, "invoice", "INV-001", true, nil, beforeState, afterState)

	if err != nil {
		t.Fatalf("LogWithState() error = %v", err)
	}

	// Verify the entry was created with state tracking
	found := false
	for _, entry := range repo.entries {
		if entry.Action == models.AuditActionInvoiceSent {
			found = true
			if entry.BeforeState == nil || entry.BeforeState["status"] != "draft" {
				t.Error("LogWithState() BeforeState not set correctly")
			}
			if entry.AfterState == nil || entry.AfterState["status"] != "sent" {
				t.Error("LogWithState() AfterState not set correctly")
			}
		}
	}
	if !found {
		t.Error("LogWithState() entry was not created in repository")
	}
}

func TestAuditService_GetByID(t *testing.T) {
	tests := []struct {
		name      string
		entryID   string
		ctx       context.Context
		setupRepo func(*mockAuditRepository)
		wantErr   error
	}{
		{
			name:    "valid entry retrieval",
			entryID: "audit-001",
			ctx:     WithTenantContext(context.Background(), "tenant-1", "user-1", models.RoleOwner, "John Doe"),
			setupRepo: func(r *mockAuditRepository) {
				r.entries["audit-001"] = &models.AuditLog{
					ID:        "audit-001",
					TenantID:  "tenant-1",
					ActorID:   "user-1",
					ActorName: "John Doe",
					Action:    models.AuditActionInvoiceCreated,
				}
			},
			wantErr: nil,
		},
		{
			name:    "unauthorized - different tenant",
			entryID: "audit-002",
			ctx:     WithTenantContext(context.Background(), "tenant-2", "user-2", models.RoleOwner, "Jane Doe"),
			setupRepo: func(r *mockAuditRepository) {
				r.entries["audit-002"] = &models.AuditLog{
					ID:        "audit-002",
					TenantID:  "tenant-1", // Different tenant
					ActorID:   "user-1",
					Action:    models.AuditActionInvoiceCreated,
				}
			},
			wantErr: errors.ErrUnauthorized,
		},
		{
			name:    "no tenant context",
			entryID: "audit-003",
			ctx:     context.Background(),
			setupRepo: func(r *mockAuditRepository) {
				r.entries["audit-003"] = &models.AuditLog{
					ID:       "audit-003",
					TenantID: "tenant-1",
					Action:   models.AuditActionInvoiceCreated,
				}
			},
			wantErr: errors.ErrUnauthorized,
		},
		{
			name:    "entry not found",
			entryID: "audit-999",
			ctx:     WithTenantContext(context.Background(), "tenant-1", "user-1", models.RoleOwner, "John Doe"),
			setupRepo: func(r *mockAuditRepository) {
				// No entry added
			},
			wantErr: errors.ErrAuditLogNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockAuditRepository()
			if tt.setupRepo != nil {
				tt.setupRepo(repo)
			}
			service := NewAuditService(repo)

			entry, err := service.GetByID(tt.ctx, tt.entryID)

			if tt.wantErr != nil {
				if err == nil {
					t.Errorf("GetByID() expected error %v, got nil", tt.wantErr)
				} else if !errors.Is(err, tt.wantErr) && err.Error() != tt.wantErr.Error() {
					t.Errorf("GetByID() error = %v, want %v", err, tt.wantErr)
				}
			} else {
				if err != nil {
					t.Errorf("GetByID() unexpected error = %v", err)
				}
				if entry == nil {
					t.Error("GetByID() expected entry, got nil")
				}
			}
		})
	}
}

func TestAuditService_List(t *testing.T) {
	repo := newMockAuditRepository()
	// Add some test entries
	repo.entries["audit-001"] = &models.AuditLog{
		ID:        "audit-001",
		TenantID:  "tenant-1",
		ActorID:   "user-1",
		ActorName: "John Doe",
		Action:    models.AuditActionInvoiceCreated,
		TargetID:  "INV-001",
	}
	repo.entries["audit-002"] = &models.AuditLog{
		ID:        "audit-002",
		TenantID:  "tenant-1",
		ActorID:   "user-1",
		ActorName: "John Doe",
		Action:    models.AuditActionInvoiceSent,
		TargetID:  "INV-001",
	}
	repo.entries["audit-003"] = &models.AuditLog{
		ID:        "audit-003",
		TenantID:  "tenant-2", // Different tenant
		ActorID:   "user-2",
		Action:    models.AuditActionInvoiceCreated,
		TargetID:  "INV-002",
	}

	service := NewAuditService(repo)
	ctx := WithTenantContext(context.Background(), "tenant-1", "user-1", models.RoleOwner, "John Doe")

	entries, err := service.List(ctx, repo.AuditFilter{})

	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	// Should only return entries for tenant-1
	if len(entries) != 2 {
		t.Errorf("List() returned %d entries, want 2", len(entries))
	}

	for _, entry := range entries {
		if entry.TenantID != "tenant-1" {
			t.Errorf("List() returned entry from different tenant: %s", entry.TenantID)
		}
	}
}

func TestIsMaterialAction(t *testing.T) {
	tests := []struct {
		action models.AuditAction
		want   bool
	}{
		{models.AuditActionInvoiceCreated, true},
		{models.AuditActionInvoiceSent, true},
		{models.AuditActionInvoiceRejected, true},
		{models.AuditActionFiscalizationSubmitted, true},
		{models.AuditActionReportSubmitted, true},
		{models.AuditActionExportGenerated, true},
		{models.AuditActionUserInvited, true},
		{models.AuditActionConfigUpdated, true},
		{models.AuditActionUserLogin, false},
		{models.AuditActionUserLogout, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.action), func(t *testing.T) {
			if got := IsMaterialAction(tt.action); got != tt.want {
				t.Errorf("IsMaterialAction() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestShouldLogAction(t *testing.T) {
	tests := []struct {
		name    string
		action  models.AuditAction
		success bool
		want    bool
	}{
		{"material action success", models.AuditActionInvoiceCreated, true, true},
		{"material action failure", models.AuditActionInvoiceCreated, false, true},
		{"non-material action success", models.AuditActionUserLogin, true, false},
		{"non-material action failure", models.AuditActionUserLogin, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ShouldLogAction(tt.action, tt.success); got != tt.want {
				t.Errorf("ShouldLogAction() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseAuditAction(t *testing.T) {
	tests := []struct {
		input    string
		want     models.AuditAction
		wantErr  bool
	}{
		{"invoice.created", models.AuditActionInvoiceCreated, false},
		{"invoice.sent", models.AuditActionInvoiceSent, false},
		{"fiscalization.submitted", models.AuditActionFiscalizationSubmitted, false},
		{"invalid.action", "", true},
		{"", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ParseAuditAction(tt.input)

			if (err != nil) != tt.wantErr {
				t.Errorf("ParseAuditAction() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if got != tt.want {
				t.Errorf("ParseAuditAction() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFormatAuditTarget(t *testing.T) {
	tests := []struct {
		targetType string
		targetID   string
		want       string
	}{
		{"invoice", "INV-001", "invoice:INV-001"},
		{"tenant", "T-001", "tenant:T-001"},
		{"user", "", "user"},
		{"", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := FormatAuditTarget(tt.targetType, tt.targetID); got != tt.want {
				t.Errorf("FormatAuditTarget() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseAuditTarget(t *testing.T) {
	tests := []struct {
		input         string
		wantType      string
		wantID        string
	}{
		{"invoice:INV-001", "invoice", "INV-001"},
		{"tenant:T-001", "tenant", "T-001"},
		{"user", "user", ""},
		{"", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			targetType, targetID := ParseAuditTarget(tt.input)

			if targetType != tt.wantType {
				t.Errorf("ParseAuditTarget() targetType = %v, want %v", targetType, tt.wantType)
			}
			if targetID != tt.wantID {
				t.Errorf("ParseAuditTarget() targetID = %v, want %v", targetID, tt.wantID)
			}
		})
	}
}

func TestAuditLogToCSVRow(t *testing.T) {
	entry := &models.AuditLog{
		CreatedAt:  time.Date(2026, 1, 20, 10, 30, 0, 0, time.UTC),
		ActorName:  "John Doe",
		Action:     models.AuditActionInvoiceCreated,
		TargetType: "invoice",
		TargetID:   "INV-001",
		Details:    map[string]interface{}{"amount": 100.0},
		Success:    true,
	}

	row := auditLogToCSVRow(entry)

	expected := []string{
		"2026-01-20T10:30:00Z",
		"John Doe",
		"invoice.created",
		"invoice:INV-001",
		`{"amount":100}`,
		"true",
	}

	if len(row) != len(expected) {
		t.Fatalf("auditLogToCSVRow() returned %d fields, want %d", len(row), len(expected))
	}

	for i := range expected {
		if row[i] != expected[i] {
			t.Errorf("auditLogToCSVRow() field %d = %v, want %v", i, row[i], expected[i])
		}
	}
}
