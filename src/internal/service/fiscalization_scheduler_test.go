package service

import (
	"context"
	"testing"
	"time"

	"fisky/src/internal/models"
	"fisky/src/internal/queue"
	"fisky/src/internal/repo"
	"fisky/src/pkg/logging"
)

// mockInvoiceRepository is a mock implementation of InvoiceRepository for testing
type mockInvoiceRepository struct{}

func (m *mockInvoiceRepository) Create(ctx context.Context, invoice *models.Invoice) error {
	return nil
}

func (m *mockInvoiceRepository) Update(ctx context.Context, invoice *models.Invoice) error {
	return nil
}

func (m *mockInvoiceRepository) GetByID(ctx context.Context, tenantID, invoiceID string) (*models.Invoice, error) {
	return &models.Invoice{
		ID:                          invoiceID,
		TenantID:                    "tenant_123",
		Direction:                   models.InvoiceDirectionInbound,
		InvoiceNumber:               "INV-2024-001",
		StatusFiscalizationRecipient: models.FiscalizationStatusPending,
		IssueDate:                   time.Now().Add(-24 * time.Hour),
	}, nil
}

func (m *mockInvoiceRepository) GetByInvoiceNumber(ctx context.Context, tenantID string, number string) (*models.Invoice, error) {
	return nil, nil
}

func (m *mockInvoiceRepository) List(ctx context.Context, tenantID string, filter repo.InvoiceFilter) ([]*models.Invoice, error) {
	return nil, nil
}

func (m *mockInvoiceRepository) Count(ctx context.Context, tenantID string, filter repo.InvoiceFilter) (int64, error) {
	return 0, nil
}

func (m *mockInvoiceRepository) Delete(ctx context.Context, tenantID, invoiceID string) error {
	return nil
}

func (m *mockInvoiceRepository) ExistsByNumber(ctx context.Context, tenantID string, number string, excludeID string) (bool, error) {
	return false, nil
}

// mockQueue is a mock implementation of the job queue for testing
type mockQueue struct {
	enqueueFunc func(ctx context.Context, job *models.Job) error
}

func (m *mockQueue) Enqueue(ctx context.Context, job *models.Job) error {
	if m.enqueueFunc != nil {
		return m.enqueueFunc(ctx, job)
	}
	return nil
}

func (m *mockQueue) RegisterHandler(jobType models.JobType, handler queue.JobHandler) {}

func (m *mockQueue) Start(ctx context.Context) error {
	return nil
}

func (m *mockQueue) Shutdown(ctx context.Context) error {
	return nil
}

// mockAuditLogger is a mock implementation of AuditLogger for testing
type fiscalization_schedulerMockAuditLogger struct{}

func (m *fiscalization_schedulerMockAuditLogger) Log(ctx context.Context, entry *models.AuditLog) error {
	return nil
}

func (m *fiscalization_schedulerMockAuditLogger) Query(ctx context.Context, filter repo.AuditFilter) ([]*models.AuditLog, error) {
	return nil, nil
}

// TestRecipientFiscalizationScheduler_Schedule tests scheduling a recipient fiscalization
func TestRecipientFiscalizationScheduler_Schedule(t *testing.T) {
	// Setup
	ctx := context.Background()
	baseLogger := logging.NewBaseLogger(nil)
	schedulerLogger := logging.NewSchedulerLogger(baseLogger)

	fiscalizationService := &FiscalizationService{}
	invoiceRepo := &mockInvoiceRepository{}
	mockQ := &mockQueue{}
	auditLogger := &fiscalization_schedulerMockAuditLogger{}

	scheduler := NewRecipientFiscalizationScheduler(
		fiscalizationService,
		invoiceRepo,
		mockQ,
		auditLogger,
		models.DefaultSLAConfig(),
		schedulerLogger,
	)

	// Create a test inbound invoice
	invoice := &models.Invoice{
		ID:                          "inv_test_001",
		TenantID:                    "tenant_123",
		Direction:                   models.InvoiceDirectionInbound,
		InvoiceNumber:               "INV-2024-001",
		StatusFiscalizationRecipient: models.FiscalizationStatusPending,
		IssueDate:                   time.Now(),
	}

	receivedAt := time.Now().Add(-2 * time.Hour) // Received 2 hours ago

	// Track the enqueued job
	var enqueuedJob *models.Job
	mockQ.enqueueFunc = func(ctx context.Context, job *models.Job) error {
		enqueuedJob = job
		return nil
	}

	// Execute
	err := scheduler.ScheduleRecipientFiscalization(ctx, invoice, receivedAt)

	// Assert
	if err != nil {
		t.Fatalf("ScheduleRecipientFiscalization failed: %v", err)
	}

	if enqueuedJob == nil {
		t.Fatal("No job was enqueued")
	}

	if enqueuedJob.Type != models.JobTypeFiscalizationRecipient {
		t.Errorf("Expected job type %s, got %s", models.JobTypeFiscalizationRecipient, enqueuedJob.Type)
	}

	if enqueuedJob.TenantID != invoice.TenantID {
		t.Errorf("Expected tenant ID %s, got %s", invoice.TenantID, enqueuedJob.TenantID)
	}

	if enqueuedJob.Priority != 10 {
		t.Errorf("Expected priority 10, got %d", enqueuedJob.Priority)
	}

	expectedIdempotencyKey := "recipient-fiscalization-" + invoice.ID
	if enqueuedJob.IdempotencyKey != expectedIdempotencyKey {
		t.Errorf("Expected idempotency key %s, got %s", expectedIdempotencyKey, enqueuedJob.IdempotencyKey)
	}
}

// TestRecipientFiscalizationScheduler_ScheduleAlreadyFiscalized tests that already fiscalized invoices are not scheduled
func TestRecipientFiscalizationScheduler_ScheduleAlreadyFiscalized(t *testing.T) {
	// Setup
	ctx := context.Background()
	baseLogger := logging.NewBaseLogger(nil)
	schedulerLogger := logging.NewSchedulerLogger(baseLogger)

	fiscalizationService := &FiscalizationService{}
	invoiceRepo := &mockInvoiceRepository{}
	mockQ := &mockQueue{}
	auditLogger := &fiscalization_schedulerMockAuditLogger{}

	scheduler := NewRecipientFiscalizationScheduler(
		fiscalizationService,
		invoiceRepo,
		mockQ,
		auditLogger,
		models.DefaultSLAConfig(),
		schedulerLogger,
	)

	// Create a test inbound invoice that is already fiscalized
	invoice := &models.Invoice{
		ID:                          "inv_test_001",
		TenantID:                    "tenant_123",
		Direction:                   models.InvoiceDirectionInbound,
		InvoiceNumber:               "INV-2024-001",
		StatusFiscalizationRecipient: models.FiscalizationStatusAccepted,
		IssueDate:                   time.Now(),
	}

	receivedAt := time.Now().Add(-2 * time.Hour)

	// Track if enqueue was called
	enqueueCalled := false
	mockQ.enqueueFunc = func(ctx context.Context, job *models.Job) error {
		enqueueCalled = true
		return nil
	}

	// Execute
	err := scheduler.ScheduleRecipientFiscalization(ctx, invoice, receivedAt)

	// Assert
	if err != nil {
		t.Fatalf("ScheduleRecipientFiscalization failed: %v", err)
	}

	if enqueueCalled {
		t.Error("Job should not be enqueued for already fiscalized invoice")
	}
}

// TestRecipientFiscalizationScheduler_OutboundInvoiceRejected tests that outbound invoices are rejected
func TestRecipientFiscalizationScheduler_OutboundInvoiceRejected(t *testing.T) {
	// Setup
	ctx := context.Background()
	baseLogger := logging.NewBaseLogger(nil)
	schedulerLogger := logging.NewSchedulerLogger(baseLogger)

	fiscalizationService := &FiscalizationService{}
	invoiceRepo := &mockInvoiceRepository{}
	mockQ := &mockQueue{}
	auditLogger := &fiscalization_schedulerMockAuditLogger{}

	scheduler := NewRecipientFiscalizationScheduler(
		fiscalizationService,
		invoiceRepo,
		mockQ,
		auditLogger,
		models.DefaultSLAConfig(),
		schedulerLogger,
	)

	// Create an outbound invoice (should be rejected)
	invoice := &models.Invoice{
		ID:                          "inv_test_001",
		TenantID:                    "tenant_123",
		Direction:                   models.InvoiceDirectionOutbound,
		InvoiceNumber:               "INV-2024-001",
		StatusFiscalizationRecipient: models.FiscalizationStatusPending,
		IssueDate:                   time.Now(),
	}

	receivedAt := time.Now()

	// Execute
	err := scheduler.ScheduleRecipientFiscalization(ctx, invoice, receivedAt)

	// Assert - should fail
	if err == nil {
		t.Fatal("Expected error for outbound invoice, got nil")
	}
}

// TestRecipientFiscalizationScheduler_StartStop tests starting and stopping the scheduler
func TestRecipientFiscalizationScheduler_StartStop(t *testing.T) {
	// Setup
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	baseLogger := logging.NewBaseLogger(nil)
	schedulerLogger := logging.NewSchedulerLogger(baseLogger)

	fiscalizationService := &FiscalizationService{}
	invoiceRepo := &mockInvoiceRepository{}
	mockQ := &mockQueue{}
	auditLogger := &fiscalization_schedulerMockAuditLogger{}

	scheduler := NewRecipientFiscalizationScheduler(
		fiscalizationService,
		invoiceRepo,
		mockQ,
		auditLogger,
		models.DefaultSLAConfig(),
		schedulerLogger,
	)

	// Start the scheduler
	err := scheduler.Start(ctx)
	if err != nil {
		t.Fatalf("Failed to start scheduler: %v", err)
	}

	// Try to start again (should fail)
	err = scheduler.Start(ctx)
	if err == nil {
		t.Error("Expected error when starting already running scheduler")
	}

	// Stop the scheduler
	err = scheduler.Stop(ctx)
	if err != nil {
		t.Fatalf("Failed to stop scheduler: %v", err)
	}

	// Stop again (should be idempotent)
	err = scheduler.Stop(ctx)
	if err != nil {
		t.Fatalf("Second stop should be idempotent: %v", err)
	}
}

// TestRecipientFiscalizationScheduler_GetSLAStatus tests getting SLA status for an invoice
func TestRecipientFiscalizationScheduler_GetSLAStatus(t *testing.T) {
	// Setup
	ctx := context.Background()
	baseLogger := logging.NewBaseLogger(nil)
	schedulerLogger := logging.NewSchedulerLogger(baseLogger)

	fiscalizationService := &FiscalizationService{}
	invoiceRepo := &mockInvoiceRepository{}
	mockQ := &mockQueue{}
	auditLogger := &fiscalization_schedulerMockAuditLogger{}

	scheduler := NewRecipientFiscalizationScheduler(
		fiscalizationService,
		invoiceRepo,
		mockQ,
		auditLogger,
		models.DefaultSLAConfig(),
		schedulerLogger,
	)

	// Get SLA status
	sla, err := scheduler.GetSLAStatus(ctx, "tenant_123", "inv_test_001")

	// Assert
	if err != nil {
		t.Fatalf("GetSLAStatus failed: %v", err)
	}

	if sla == nil {
		t.Fatal("SLA status is nil")
	}

	if sla.InvoiceID != "inv_test_001" {
		t.Errorf("Expected invoice ID inv_test_001, got %s", sla.InvoiceID)
	}

	if sla.TenantID != "tenant_123" {
		t.Errorf("Expected tenant ID tenant_123, got %s", sla.TenantID)
	}

	// Status should be one of the valid SLA statuses
	validStatuses := map[models.SLAStatus]bool{
		models.SLAStatusOK:         true,
		models.SLAStatusAtRisk:     true,
		models.SLAStatusOverdue:    true,
		models.SLAStatusFiscalized: true,
		models.SLAStatusFailed:     true,
	}

	if !validStatuses[sla.Status] {
		t.Errorf("Invalid SLA status: %s", sla.Status)
	}
}
