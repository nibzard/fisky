package service

import (
	"context"
	"testing"
	"time"

	"fisky/src/internal/models"
	"fisky/src/internal/repo"
)

// MockFiscalizationRepository is a mock implementation for testing
type MockFiscalizationRepositoryDashboard struct {
	atRiskItems   []*models.RecipientFiscalization
	overdueItems  []*models.RecipientFiscalization
	issuerItems   map[string]*models.IssuerFiscalization
	recipientItems map[string]*models.RecipientFiscalization
}

func (m *MockFiscalizationRepositoryDashboard) GetSLARiskFiscalizations(ctx context.Context, tenantID string, threshold time.Duration) ([]*models.RecipientFiscalization, error) {
	return m.atRiskItems, nil
}

func (m *MockFiscalizationRepositoryDashboard) GetOverdueFiscalizations(ctx context.Context, tenantID string) ([]*models.RecipientFiscalization, error) {
	return m.overdueItems, nil
}

func (m *MockFiscalizationRepositoryDashboard) CreateIssuer(ctx context.Context, fisc *models.IssuerFiscalization) error {
	return nil
}

func (m *MockFiscalizationRepositoryDashboard) UpdateIssuer(ctx context.Context, fisc *models.IssuerFiscalization) error {
	return nil
}

func (m *MockFiscalizationRepositoryDashboard) GetIssuerByID(ctx context.Context, tenantID string, id string) (*models.IssuerFiscalization, error) {
	if m.issuerItems != nil {
		if item, ok := m.issuerItems[id]; ok {
			return item, nil
		}
	}
	return nil, &models.ErrFiscalizationNotFound{}
}

func (m *MockFiscalizationRepositoryDashboard) GetIssuerByInvoiceID(ctx context.Context, tenantID string, invoiceID string) (*models.IssuerFiscalization, error) {
	return nil, nil
}

func (m *MockFiscalizationRepositoryDashboard) CreateRecipient(ctx context.Context, fisc *models.RecipientFiscalization) error {
	return nil
}

func (m *MockFiscalizationRepositoryDashboard) UpdateRecipient(ctx context.Context, fisc *models.RecipientFiscalization) error {
	return nil
}

func (m *MockFiscalizationRepositoryDashboard) GetRecipientByID(ctx context.Context, tenantID string, id string) (*models.RecipientFiscalization, error) {
	if m.recipientItems != nil {
		if item, ok := m.recipientItems[id]; ok {
			return item, nil
		}
	}
	return nil, &models.ErrFiscalizationNotFound{}
}

func (m *MockFiscalizationRepositoryDashboard) GetRecipientByInvoiceID(ctx context.Context, tenantID string, invoiceID string) (*models.RecipientFiscalization, error) {
	return nil, nil
}

func (m *MockFiscalizationRepositoryDashboard) GetPendingRecipientFiscalizations(ctx context.Context, deadlineBefore time.Time) ([]*models.RecipientFiscalization, error) {
	return nil, nil
}

// MockInvoiceRepositoryDashboard is a mock implementation for testing
type MockInvoiceRepositoryDashboard struct{}

func (m *MockInvoiceRepositoryDashboard) Create(ctx context.Context, invoice *models.Invoice) error {
	return nil
}

func (m *MockInvoiceRepositoryDashboard) Update(ctx context.Context, invoice *models.Invoice) error {
	return nil
}

func (m *MockInvoiceRepositoryDashboard) GetByID(ctx context.Context, tenantID, invoiceID string) (*models.Invoice, error) {
	return nil, nil
}

func (m *MockInvoiceRepositoryDashboard) GetByInvoiceNumber(ctx context.Context, tenantID string, number string) (*models.Invoice, error) {
	return nil, nil
}

func (m *MockInvoiceRepositoryDashboard) List(ctx context.Context, tenantID string, filter repo.InvoiceFilter) ([]*models.Invoice, error) {
	return nil, nil
}

func (m *MockInvoiceRepositoryDashboard) Count(ctx context.Context, tenantID string, filter repo.InvoiceFilter) (int64, error) {
	return 0, nil
}

func (m *MockInvoiceRepositoryDashboard) Delete(ctx context.Context, tenantID, invoiceID string) error {
	return nil
}

func (m *MockInvoiceRepositoryDashboard) ExistsByNumber(ctx context.Context, tenantID string, number string, excludeID string) (bool, error) {
	return false, nil
}

// TestGetDashboardSummary tests the dashboard summary functionality
func TestGetDashboardSummary(t *testing.T) {
	now := time.Now()
	deadline := now.Add(12 * time.Hour) // At risk (less than 24 hours)

	tests := []struct {
		name          string
		atRiskItems   []*models.RecipientFiscalization
		overdueItems  []*models.RecipientFiscalization
		wantAtRisk    int
		wantOverdue   int
		wantProblematic int
	}{
		{
			name:         "no items",
			atRiskItems:  []*models.RecipientFiscalization{},
			overdueItems: []*models.RecipientFiscalization{},
			wantAtRisk:   0,
			wantOverdue:  0,
			wantProblematic: 0,
		},
		{
			name: "at risk pending items",
			atRiskItems: []*models.RecipientFiscalization{
				{
					ID:            "rfc_1",
					TenantID:      "tenant_1",
					InvoiceID:     "inv_1",
					InvoiceNumber: "INV-001",
					Status:        models.FiscalizationStatusPending,
					ReceivedAt:    now.Add(-5 * 24 * time.Hour),
					DeadlineAt:    deadline,
				},
				{
					ID:            "rfc_2",
					TenantID:      "tenant_1",
					InvoiceID:     "inv_2",
					InvoiceNumber: "INV-002",
					Status:        models.FiscalizationStatusSubmitted,
					ReceivedAt:    now.Add(-5 * 24 * time.Hour),
					DeadlineAt:    deadline,
				},
			},
			overdueItems: []*models.RecipientFiscalization{},
			wantAtRisk:   2,
			wantOverdue:  0,
			wantProblematic: 2,
		},
		{
			name: "overdue items",
			atRiskItems: []*models.RecipientFiscalization{},
			overdueItems: []*models.RecipientFiscalization{
				{
					ID:            "rfc_3",
					TenantID:      "tenant_1",
					InvoiceID:     "inv_3",
					InvoiceNumber: "INV-003",
					Status:        models.FiscalizationStatusPending,
					ReceivedAt:    now.Add(-10 * 24 * time.Hour),
					DeadlineAt:    now.Add(-1 * time.Hour),
				},
			},
			wantAtRisk:   0,
			wantOverdue:  1,
			wantProblematic: 1,
		},
		{
			name: "accepted items should not count as problematic",
			atRiskItems: []*models.RecipientFiscalization{
				{
					ID:            "rfc_4",
					TenantID:      "tenant_1",
					InvoiceID:     "inv_4",
					InvoiceNumber: "INV-004",
					Status:        models.FiscalizationStatusAccepted,
					ReceivedAt:    now.Add(-5 * 24 * time.Hour),
					DeadlineAt:    deadline,
				},
			},
			overdueItems: []*models.RecipientFiscalization{},
			wantAtRisk:   1,
			wantOverdue:  0,
			wantProblematic: 0, // Accepted items are not problematic
		},
		{
			name: "failed items count as problematic",
			atRiskItems: []*models.RecipientFiscalization{
				{
					ID:            "rfc_5",
					TenantID:      "tenant_1",
					InvoiceID:     "inv_5",
					InvoiceNumber: "INV-005",
					Status:        models.FiscalizationStatusFailed,
					ReceivedAt:    now.Add(-5 * 24 * time.Hour),
					DeadlineAt:    deadline,
				},
			},
			overdueItems: []*models.RecipientFiscalization{},
			wantAtRisk:   1,
			wantOverdue:  0,
			wantProblematic: 1, // Failed items are problematic
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &MockFiscalizationRepositoryDashboard{
				atRiskItems:   tt.atRiskItems,
				overdueItems:  tt.overdueItems,
			}

			service := NewFiscalizationDashboardService(
				mockRepo,
				&MockInvoiceRepositoryDashboard{},
				nil,
				nil,
			)

			ctx := context.Background()
			summary, err := service.GetDashboardSummary(ctx, "tenant_1")

			if err != nil {
				t.Fatalf("GetDashboardSummary() error = %v", err)
			}

			if summary.RecipientAtRisk != tt.wantAtRisk {
				t.Errorf("RecipientAtRisk = %v, want %v", summary.RecipientAtRisk, tt.wantAtRisk)
			}

			if summary.RecipientOverdue != tt.wantOverdue {
				t.Errorf("RecipientOverdue = %v, want %v", summary.RecipientOverdue, tt.wantOverdue)
			}

			if summary.TotalProblematic != tt.wantProblematic {
				t.Errorf("TotalProblematic = %v, want %v", summary.TotalProblematic, tt.wantProblematic)
			}

			if summary.TenantID != "tenant_1" {
				t.Errorf("TenantID = %v, want tenant_1", summary.TenantID)
			}

			if summary.GeneratedAt.IsZero() {
				t.Error("GeneratedAt should not be zero")
			}
		})
	}
}

// TestGetSLARiskItems tests retrieval of SLA risk items
func TestGetSLARiskItems(t *testing.T) {
	now := time.Now()
	deadline := now.Add(12 * time.Hour)

	atRiskItems := []*models.RecipientFiscalization{
		{
			ID:            "rfc_1",
			TenantID:      "tenant_1",
			InvoiceID:     "inv_1",
			InvoiceNumber: "INV-001",
			Status:        models.FiscalizationStatusPending,
			ReceivedAt:    now.Add(-4 * 24 * time.Hour),
			DeadlineAt:    deadline,
		},
		{
			ID:            "rfc_2",
			TenantID:      "tenant_1",
			InvoiceID:     "inv_2",
			InvoiceNumber: "INV-002",
			Status:        models.FiscalizationStatusSubmitted,
			ReceivedAt:    now.Add(-4 * 24 * time.Hour),
			DeadlineAt:    deadline,
		},
	}

	mockRepo := &MockFiscalizationRepositoryDashboard{
		atRiskItems: atRiskItems,
	}

	service := NewFiscalizationDashboardService(
		mockRepo,
		&MockInvoiceRepositoryDashboard{},
		nil,
		nil,
	)

	ctx := context.Background()
	items, err := service.GetSLARiskItems(ctx, "tenant_1", 24*time.Hour)

	if err != nil {
		t.Fatalf("GetSLARiskItems() error = %v", err)
	}

	if len(items) != 2 {
		t.Fatalf("Got %d items, want 2", len(items))
	}

	// Check first item
	if items[0].Type != "recipient" {
		t.Errorf("Type = %v, want recipient", items[0].Type)
	}
	if items[0].Direction != "inbound" {
		t.Errorf("Direction = %v, want inbound", items[0].Direction)
	}
	if items[0].SLAStatus != models.SLAStatusAtRisk {
		t.Errorf("SLAStatus = %v, want at_risk", items[0].SLAStatus)
	}
	if items[0].TimeRemaining == nil {
		t.Error("TimeRemaining should not be nil")
	}
}

// TestGetOverdueItems tests retrieval of overdue items
func TestGetOverdueItems(t *testing.T) {
	now := time.Now()

	overdueItems := []*models.RecipientFiscalization{
		{
			ID:            "rfc_3",
			TenantID:      "tenant_1",
			InvoiceID:     "inv_3",
			InvoiceNumber: "INV-003",
			Status:        models.FiscalizationStatusPending,
			ReceivedAt:    now.Add(-10 * 24 * time.Hour),
			DeadlineAt:    now.Add(-2 * time.Hour),
		},
	}

	mockRepo := &MockFiscalizationRepositoryDashboard{
		overdueItems: overdueItems,
	}

	service := NewFiscalizationDashboardService(
		mockRepo,
		&MockInvoiceRepositoryDashboard{},
		nil,
		nil,
	)

	ctx := context.Background()
	items, err := service.GetOverdueItems(ctx, "tenant_1")

	if err != nil {
		t.Fatalf("GetOverdueItems() error = %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("Got %d items, want 1", len(items))
	}

	if items[0].SLAStatus != models.SLAStatusOverdue {
		t.Errorf("SLAStatus = %v, want overdue", items[0].SLAStatus)
	}

	if items[0].TimeRemaining == nil {
		t.Error("TimeRemaining should not be nil")
	}
	if *items[0].TimeRemaining != "Overdue" {
		t.Errorf("TimeRemaining = %v, want Overdue", *items[0].TimeRemaining)
	}
}

// TestGetFiscalizationDetail tests retrieval of specific fiscalization details
func TestGetFiscalizationDetail(t *testing.T) {
	now := time.Now()

	issuerFisc := &models.IssuerFiscalization{
		ID:            "ifc_1",
		TenantID:      "tenant_1",
		InvoiceID:     "inv_1",
		InvoiceNumber: "INV-001",
		Status:        models.FiscalizationStatusAccepted,
		AttemptCount:  1,
		LastAttemptAt: &now,
		Response: &models.FiscalizationResponse{
			ResponseID:   "resp_1",
			RequestID:    "req_1",
			FiscalizationID: "fisc_1",
			JIR:          "JIR-12345",
			SerialNumber: "SN-67890",
			IsAccepted:   true,
		},
		CreatedAt: now,
		UpdatedAt: now,
	}

	mockRepo := &MockFiscalizationRepositoryDashboard{
		issuerItems: map[string]*models.IssuerFiscalization{
			"ifc_1": issuerFisc,
		},
	}

	service := NewFiscalizationDashboardService(
		mockRepo,
		&MockInvoiceRepositoryDashboard{},
		nil,
		nil,
	)

	ctx := context.Background()
	item, err := service.GetFiscalizationDetail(ctx, "tenant_1", "ifc_1", "issuer")

	if err != nil {
		t.Fatalf("GetFiscalizationDetail() error = %v", err)
	}

	if item.ID != "ifc_1" {
		t.Errorf("ID = %v, want ifc_1", item.ID)
	}
	if item.Type != "issuer" {
		t.Errorf("Type = %v, want issuer", item.Type)
	}
	if item.Direction != "outbound" {
		t.Errorf("Direction = %v, want outbound", item.Direction)
	}
	if item.JIR != "JIR-12345" {
		t.Errorf("JIR = %v, want JIR-12345", item.JIR)
	}
	if item.SerialNumber != "SN-67890" {
		t.Errorf("SerialNumber = %v, want SN-67890", item.SerialNumber)
	}
}

// TestRecipientFiscalizationToItem tests conversion of recipient fiscalization to dashboard item
func TestRecipientFiscalizationToItem(t *testing.T) {
	now := time.Now()
	deadline := now.Add(12 * time.Hour)

	fisc := &models.RecipientFiscalization{
		ID:            "rfc_1",
		TenantID:      "tenant_1",
		InvoiceID:     "inv_1",
		InvoiceNumber: "INV-001",
		Status:        models.FiscalizationStatusPending,
		ReceivedAt:    now.Add(-4 * 24 * time.Hour),
		DeadlineAt:    deadline,
		AttemptCount:  2,
		LastError:     "connection timeout",
		LastAttemptAt: &now,
		Response: &models.FiscalizationResponse{
			ResponseID: "resp_1",
			JIR:        "JIR-54321",
		},
		CreatedAt: now,
		UpdatedAt: now,
	}

	service := NewFiscalizationDashboardService(
		&MockFiscalizationRepositoryDashboard{},
		&MockInvoiceRepositoryDashboard{},
		nil,
		nil,
	)

	item := service.recipientFiscalizationToItem(fisc)

	if item.ID != "rfc_1" {
		t.Errorf("ID = %v, want rfc_1", item.ID)
	}
	if item.Type != "recipient" {
		t.Errorf("Type = %v, want recipient", item.Type)
	}
	if item.Direction != "inbound" {
		t.Errorf("Direction = %v, want inbound", item.Direction)
	}
	if item.Status != models.FiscalizationStatusPending {
		t.Errorf("Status = %v, want %v", item.Status, models.FiscalizationStatusPending)
	}
	if item.SLAStatus != models.SLAStatusAtRisk {
		t.Errorf("SLAStatus = %v, want at_risk", item.SLAStatus)
	}
	if item.LastError != "connection timeout" {
		t.Errorf("LastError = %v, want connection timeout", item.LastError)
	}
	if item.AttemptCount != 2 {
		t.Errorf("AttemptCount = %v, want 2", item.AttemptCount)
	}
	if item.JIR != "JIR-54321" {
		t.Errorf("JIR = %v, want JIR-54321", item.JIR)
	}
	if item.TimeRemaining == nil {
		t.Error("TimeRemaining should not be nil")
	}
}

// TestFormatDuration tests duration formatting
func TestFormatDuration(t *testing.T) {
	tests := []struct {
		name      string
		duration  time.Duration
		want      string
	}{
		{
			name:     "overdue",
			duration: -1 * time.Hour,
			want:     "Overdue",
		},
		{
			name:     "2 days",
			duration: 48 * time.Hour,
			want:     "2d 0h",
		},
		{
			name:     "1 day 5 hours",
			duration: 29 * time.Hour,
			want:     "1d 5h",
		},
		{
			name:     "5 hours",
			duration: 5 * time.Hour,
			want:     "5h 0m",
		},
		{
			name:     "2 hours 30 minutes",
			duration: 150 * time.Minute,
			want:     "2h 30m",
		},
		{
			name:     "45 minutes",
			duration: 45 * time.Minute,
			want:     "45m",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatDuration(tt.duration)
			if result == nil {
				t.Fatal("formatDuration() returned nil")
			}
			if *result != tt.want {
				t.Errorf("formatDuration() = %v, want %v", *result, tt.want)
			}
		})
	}
}
