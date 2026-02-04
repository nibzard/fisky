package service

import (
	"context"
	"testing"
	"time"

	"fisky/src/internal/models"
	"fisky/src/internal/repo"
	"fisky/src/pkg/errors"
)

// mockInvoiceRepository is a mock implementation of InvoiceRepository
type paymentMockInvoiceRepository struct {
	invoices map[string]*models.Invoice
}

func newPaymentMockInvoiceRepository() *paymentMockInvoiceRepository {
	return &paymentMockInvoiceRepository{
		invoices: make(map[string]*models.Invoice),
	}
}

func (m *paymentMockInvoiceRepository) Create(ctx context.Context, invoice *models.Invoice) error {
	m.invoices[invoice.ID] = invoice
	return nil
}

func (m *paymentMockInvoiceRepository) GetByID(ctx context.Context, tenantID, invoiceID string) (*models.Invoice, error) {
	inv, ok := m.invoices[invoiceID]
	if !ok {
		return nil, &errors.ErrInvoiceNotFound{InvoiceID: invoiceID}
	}
	return inv, nil
}

func (m *paymentMockInvoiceRepository) List(ctx context.Context, tenantID string, filter repo.InvoiceFilter) ([]*models.Invoice, error) {
	result := make([]*models.Invoice, 0, len(m.invoices))
	for _, inv := range m.invoices {
		if inv.TenantID == tenantID {
			result = append(result, inv)
		}
	}
	return result, nil
}

func (m *paymentMockInvoiceRepository) Update(ctx context.Context, invoice *models.Invoice) error {
	m.invoices[invoice.ID] = invoice
	return nil
}

func (m *paymentMockInvoiceRepository) Delete(ctx context.Context, tenantID, invoiceID string) error {
	delete(m.invoices, invoiceID)
	return nil
}

func (m *paymentMockInvoiceRepository) GetByInvoiceNumber(ctx context.Context, tenantID, number string) (*models.Invoice, error) {
	for _, inv := range m.invoices {
		if inv.TenantID == tenantID && inv.InvoiceNumber == number {
			return inv, nil
		}
	}
	return nil, &errors.ErrInvoiceNotFound{InvoiceID: number}
}

func (m *paymentMockInvoiceRepository) GetNextInvoiceNumber(ctx context.Context, tenantID, schemeID string) (string, error) {
	return "INV-0001", nil
}

// mockTransactionRepository is a mock implementation of BankTransactionRepository
type mockTransactionRepository struct {
	transactions map[string]*models.BankTransaction
}

func newMockTransactionRepository() *mockTransactionRepository {
	return &mockTransactionRepository{
		transactions: make(map[string]*models.BankTransaction),
	}
}

func (m *mockTransactionRepository) Create(ctx context.Context, transaction *models.BankTransaction) error {
	m.transactions[transaction.ID] = transaction
	return nil
}

func (m *mockTransactionRepository) CreateBatch(ctx context.Context, transactions []*models.BankTransaction) error {
	for _, tx := range transactions {
		m.transactions[tx.ID] = tx
	}
	return nil
}

func (m *mockTransactionRepository) GetByID(ctx context.Context, tenantID, transactionID string) (*models.BankTransaction, error) {
	tx, ok := m.transactions[transactionID]
	if !ok {
		return nil, errors.ErrTransactionNotFound
	}
	return tx, nil
}

func (m *mockTransactionRepository) GetByStatementID(ctx context.Context, tenantID, statementID string) ([]*models.BankTransaction, error) {
	result := make([]*models.BankTransaction, 0)
	for _, tx := range m.transactions {
		if tx.StatementID == statementID {
			result = append(result, tx)
		}
	}
	return result, nil
}

func (m *mockTransactionRepository) Update(ctx context.Context, transaction *models.BankTransaction) error {
	m.transactions[transaction.ID] = transaction
	return nil
}

func (m *mockTransactionRepository) Delete(ctx context.Context, tenantID, transactionID string) error {
	delete(m.transactions, transactionID)
	return nil
}

func (m *mockTransactionRepository) List(ctx context.Context, tenantID string, filter repo.BankTransactionFilter) ([]*models.BankTransaction, error) {
	result := make([]*models.BankTransaction, 0, len(m.transactions))
	for _, tx := range m.transactions {
		if tx.TenantID == tenantID {
			result = append(result, tx)
		}
	}
	return result, nil
}

func (m *mockTransactionRepository) Count(ctx context.Context, tenantID string, filter repo.BankTransactionFilter) (int64, error) {
	return int64(len(m.transactions)), nil
}

func (m *mockTransactionRepository) GetUnmatched(ctx context.Context, tenantID string, bankAccountID string, limit int) ([]*models.BankTransaction, error) {
	result := make([]*models.BankTransaction, 0)
	for _, tx := range m.transactions {
		if tx.TenantID == tenantID && !tx.Matched {
			result = append(result, tx)
		}
	}
	return result, nil
}

func (m *mockTransactionRepository) UpdateMatch(ctx context.Context, tenantID, transactionID, invoiceID string, confidence string) error {
	tx, ok := m.transactions[transactionID]
	if !ok {
		return errors.ErrTransactionNotFound
	}
	tx.Matched = invoiceID != ""
	tx.MatchedInvoiceID = invoiceID
	tx.MatchConfidence = confidence
	now := time.Now()
	tx.MatchedAt = &now
	return nil
}

// mockPaymentRepository is a mock implementation of PaymentRepository
type mockPaymentRepository struct {
	payments map[string]*models.Payment
}

func newMockPaymentRepository() *mockPaymentRepository {
	return &mockPaymentRepository{
		payments: make(map[string]*models.Payment),
	}
}

func (m *mockPaymentRepository) Create(ctx context.Context, payment *models.Payment) error {
	m.payments[payment.ID] = payment
	return nil
}

func (m *mockPaymentRepository) GetByID(ctx context.Context, tenantID, paymentID string) (*models.Payment, error) {
	p, ok := m.payments[paymentID]
	if !ok {
		return nil, errors.ErrPaymentNotFound
	}
	return p, nil
}

func (m *mockPaymentRepository) GetByInvoiceID(ctx context.Context, tenantID, invoiceID string) ([]*models.Payment, error) {
	result := make([]*models.Payment, 0)
	for _, p := range m.payments {
		if p.InvoiceID == invoiceID {
			result = append(result, p)
		}
	}
	return result, nil
}

func (m *mockPaymentRepository) Update(ctx context.Context, payment *models.Payment) error {
	m.payments[payment.ID] = payment
	return nil
}

func (m *mockPaymentRepository) Delete(ctx context.Context, tenantID, paymentID string) error {
	delete(m.payments, paymentID)
	return nil
}

func (m *mockPaymentRepository) List(ctx context.Context, tenantID string, filter repo.PaymentFilter) ([]*models.Payment, error) {
	result := make([]*models.Payment, 0, len(m.payments))
	for _, p := range m.payments {
		if p.TenantID == tenantID {
			result = append(result, p)
		}
	}
	return result, nil
}

func (m *mockPaymentRepository) Count(ctx context.Context, tenantID string, filter repo.PaymentFilter) (int64, error) {
	return int64(len(m.payments)), nil
}

func (m *mockPaymentRepository) GetPendingForReporting(ctx context.Context, tenantID string, period string, paidBefore time.Time) ([]*models.Payment, error) {
	result := make([]*models.Payment, 0)
	for _, p := range m.payments {
		if p.TenantID == tenantID && !p.Reported {
			result = append(result, p)
		}
	}
	return result, nil
}

func (m *mockPaymentRepository) GetTotalPaidForInvoice(ctx context.Context, tenantID, invoiceID string) (float64, error) {
	total := 0.0
	for _, p := range m.payments {
		if p.InvoiceID == invoiceID {
			total += p.Amount
		}
	}
	return total, nil
}

type paymentMockAuditLogger struct {
	entries []*models.AuditLog
}
// mockAuditLogger is a mock implementation of AuditLogger
type payment_matchingMockAuditLogger struct {
	entries []*models.AuditLog
}

func newpayment_matchingMockAuditLogger() *payment_matchingMockAuditLogger {
	return &payment_matchingMockAuditLogger{
		entries: make([]*models.AuditLog, 0),
	}
}

func (m *payment_matchingMockAuditLogger) Log(ctx context.Context, entry *models.AuditLog) error {
	m.entries = append(m.entries, entry)
	return nil
}

// Test helper functions
func createTestInvoice(tenantID, invoiceNumber string, amount float64) *models.Invoice {
	now := time.Now()
	dueDate := now.Add(30 * 24 * time.Hour)
	return &models.Invoice{
		ID:        "inv-" + invoiceNumber,
		TenantID:  tenantID,
		Direction: models.InvoiceDirectionOutbound,
		Type:      models.InvoiceTypeStandard,
		InvoiceNumber: invoiceNumber,
		IssueDate: now,
		DueDate:   &dueDate,
		Currency:  "EUR",
		Supplier: models.Party{
			Name: "Test Company d.o.o.",
			OIB:  "12345678901",
		},
		Customer: models.Party{
			Name: "Customer d.o.o.",
			OIB:  "98765432109",
		},
		Payment: models.Payment{
			BankAccount: models.BankAccount{
				IBAN: "HR1223400000000123456",
			},
			VirtualAccount: "123-456",
			Reference:      invoiceNumber,
		},
		Totals: models.InvoiceTotals{
			LineTotal:   amount / 1.25,
			TaxTotal:    amount - (amount / 1.25),
			GrossAmount: amount,
			DueAmount:   amount,
		},
		StatusDelivery: models.DeliveryStatusSent,
	}
}

func createTestTransaction(tenantID, id string, amount float64, bookingDate time.Time) *models.BankTransaction {
	return &models.BankTransaction{
		ID:              "txn-" + id,
		TenantID:        tenantID,
		BookingDate:     bookingDate,
		ValueDate:       bookingDate,
		Amount:          amount,
		AmountCurrency:  "EUR",
		Direction:       "credit",
		PaymentType:     "TRF",
		PaymentReference: "REF-123-456",
		DebtorName:      "Customer d.o.o.",
		Description:     "Payment for invoice " + id,
	}
}

func TestPaymentMatchingService_MatchTransactions(t *testing.T) {
	tenantID := "tenant-1"
	actorID := "user-1"
	now := time.Now()

	// Setup
	invoiceRepo := newPaymentMockInvoiceRepository()
	transactionRepo := newMockTransactionRepository()
	paymentRepo := newMockPaymentRepository()
	auditLogger := newpayment_matchingMockAuditLogger()

	service := NewPaymentMatchingService(
		invoiceRepo,
		transactionRepo,
		paymentRepo,
		auditLogger,
	)

	// Create test invoices
	invoice1 := createTestInvoice(tenantID, "INV-2024-001", 1000.00)
	invoice2 := createTestInvoice(tenantID, "INV-2024-002", 500.00)
	invoiceRepo.Create(context.Background(), invoice1)
	invoiceRepo.Create(context.Background(), invoice2)

	// Create test transactions
	txn1 := createTestTransaction(tenantID, "001", 1000.00, now.Add(1*24*time.Hour))
	txn1.PaymentReference = "INV-2024-001" // Invoice number in reference
	txn1.DebtorName = "Customer d.o.o."

	txn2 := createTestTransaction(tenantID, "002", 500.00, now.Add(2*24*time.Hour))
	txn2.PaymentReference = "INV-2024-002"
	txn2.DebtorName = "Customer d.o.o."

	txn3 := createTestTransaction(tenantID, "003", 250.00, now.Add(3*24*time.Hour))
	txn3.PaymentReference = "PARTIAL"
	txn3.DebtorName = "Customer d.o.o."

	transactionRepo.Create(context.Background(), txn1)
	transactionRepo.Create(context.Background(), txn2)
	transactionRepo.Create(context.Background(), txn3)

	// Test matching
	opts := MatchingOptions{
		MinConfidence:         MatchConfidenceStrong,
		IncludeAlreadyMatched: false,
	}

	results, summary, err := service.MatchTransactions(
		context.Background(),
		tenantID,
		actorID,
		opts,
	)

	if err != nil {
		t.Fatalf("MatchTransactions failed: %v", err)
	}

	// Verify results
	if summary == nil {
		t.Fatal("summary is nil")
	}

	if summary.TotalTransactions != 3 {
		t.Errorf("expected 3 total transactions, got %d", summary.TotalTransactions)
	}

	// Should find at least 1 strong/exact match (txn1 with exact amount and invoice number)
	if summary.ExactMatches+summary.StrongMatches < 1 {
		t.Errorf("expected at least 1 strong/exact match, got exact=%d strong=%d",
			summary.ExactMatches, summary.StrongMatches)
	}

	// Check results
	if results == nil {
		t.Fatal("results is nil")
	}

	// Verify best match for txn1 (should match invoice INV-2024-001)
	var bestMatch *MatchResult
	for _, r := range results {
		if r.Transaction.ID == txn1.ID {
			bestMatch = r
			break
		}
	}

	if bestMatch == nil {
		t.Fatal("no match found for txn1")
	}

	if bestMatch.Invoice.ID != invoice1.ID {
		t.Errorf("expected match to invoice %s, got %s", invoice1.ID, bestMatch.Invoice.ID)
	}

	if bestMatch.Score < 50 {
		t.Errorf("expected score >= 50 for good match, got %d", bestMatch.Score)
	}

	// Verify reasons include invoice number match
	hasInvoiceRefReason := false
	for _, reason := range bestMatch.Reasons {
		if reason == "invoice_number_reference" {
			hasInvoiceRefReason = true
			break
		}
	}
	if !hasInvoiceRefReason {
		t.Error("expected invoice_number_reference in match reasons")
	}
}

func TestPaymentMatchingService_ScoreMatch(t *testing.T) {
	tenantID := "tenant-1"
	now := time.Now()

	service := &PaymentMatchingService{}

	invoice := createTestInvoice(tenantID, "INV-001", 1000.00)

	tests := []struct {
		name             string
		transaction      *models.BankTransaction
		minExpectedScore int
		checkReasons     []string
	}{
		{
			name: "exact amount + invoice number in reference",
			transaction: func() *models.BankTransaction {
				tx := createTestTransaction(tenantID, "001", 1000.00, now)
				tx.PaymentReference = "INV-001"
				return tx
			}(),
			minExpectedScore: 70, // 50 (amount) + 30 (invoice number)
			checkReasons:     []string{"exact_amount_match", "invoice_number_reference"},
		},
		{
			name: "partial payment",
			transaction: func() *models.BankTransaction {
				tx := createTestTransaction(tenantID, "002", 500.00, now)
				tx.PaymentReference = "INV-001"
				return tx
			}(),
			minExpectedScore: 55, // 25 (partial) + 30 (invoice number)
			checkReasons:     []string{"partial_payment"},
		},
		{
			name: "virtual account match",
			transaction: func() *models.BankTransaction {
				tx := createTestTransaction(tenantID, "003", 1000.00, now)
				tx.PaymentReference = "123-456"
				return tx
			}(),
			minExpectedScore: 90, // 50 (amount) + 40 (virtual account)
			checkReasons:     []string{"exact_amount_match", "virtual_account_match"},
		},
		{
			name: "customer name match",
			transaction: func() *models.BankTransaction {
				tx := createTestTransaction(tenantID, "004", 1000.00, now)
				tx.DebtorName = "Customer d.o.o."
				return tx
			}(),
			minExpectedScore: 60, // 50 (amount) + at least some name points
			checkReasons:     []string{"exact_amount_match"},
		},
		{
			name: "OIB in reference",
			transaction: func() *models.BankTransaction {
				tx := createTestTransaction(tenantID, "005", 1000.00, now)
				tx.PaymentReference = "98765432109"
				return tx
			}(),
			minExpectedScore: 70, // 50 (amount) + 20 (OIB)
			checkReasons:     []string{"oib_reference"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			match := service.scoreMatch(tt.transaction, invoice)
			if match == nil {
				t.Fatal("scoreMatch returned nil")
			}

			if match.Score < tt.minExpectedScore {
				t.Errorf("expected score >= %d, got %d", tt.minExpectedScore, match.Score)
			}

			for _, expectedReason := range tt.checkReasons {
				found := false
				for _, reason := range match.Reasons {
					if reason == expectedReason {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected reason %s not found in %v", expectedReason, match.Reasons)
				}
			}
		})
	}
}

func TestPaymentMatchingService_ConfirmMatch(t *testing.T) {
	tenantID := "tenant-1"
	actorID := "user-1"
	now := time.Now()

	// Setup
	invoiceRepo := newPaymentMockInvoiceRepository()
	transactionRepo := newMockTransactionRepository()
	paymentRepo := newMockPaymentRepository()
	auditLogger := newpayment_matchingMockAuditLogger()

	service := NewPaymentMatchingService(
		invoiceRepo,
		transactionRepo,
		paymentRepo,
		auditLogger,
	)

	// Create test invoice
	invoice := createTestInvoice(tenantID, "INV-001", 1000.00)
	invoiceRepo.Create(context.Background(), invoice)

	// Create test transaction
	txn := createTestTransaction(tenantID, "001", 1000.00, now)
	txn.PaymentReference = "INV-001"
	transactionRepo.Create(context.Background(), txn)

	// Create match result
	match := &MatchResult{
		Transaction: txn,
		Invoice:     invoice,
		Confidence:  MatchConfidenceStrong,
		Score:       80,
		Reasons:     []string{"exact_amount_match", "invoice_number_reference"},
	}

	// Confirm match
	payment, err := service.ConfirmMatch(context.Background(), tenantID, actorID, match)
	if err != nil {
		t.Fatalf("ConfirmMatch failed: %v", err)
	}

	// Verify payment was created
	if payment == nil {
		t.Fatal("payment is nil")
	}

	if payment.InvoiceID != invoice.ID {
		t.Errorf("expected invoice ID %s, got %s", invoice.ID, payment.InvoiceID)
	}

	if payment.Amount != 1000.00 {
		t.Errorf("expected amount 1000.00, got %.2f", payment.Amount)
	}

	if payment.RecordedBy != actorID {
		t.Errorf("expected recorded by %s, got %s", actorID, payment.RecordedBy)
	}

	// Verify transaction was marked as matched
	updatedTxn, err := transactionRepo.GetByID(context.Background(), tenantID, txn.ID)
	if err != nil {
		t.Fatalf("failed to get updated transaction: %v", err)
	}

	if !updatedTxn.Matched {
		t.Error("expected transaction to be marked as matched")
	}

	if updatedTxn.MatchedInvoiceID != invoice.ID {
		t.Errorf("expected matched invoice ID %s, got %s", invoice.ID, updatedTxn.MatchedInvoiceID)
	}

	// Verify audit log was created
	if len(auditLogger.entries) == 0 {
		t.Error("expected audit log entry")
	}
}

func TestPaymentMatchingService_ConfirmMatchAlreadyMatched(t *testing.T) {
	tenantID := "tenant-1"
	actorID := "user-1"
	now := time.Now()

	// Setup
	invoiceRepo := newPaymentMockInvoiceRepository()
	transactionRepo := newMockTransactionRepository()
	paymentRepo := newMockPaymentRepository()
	auditLogger := newpayment_matchingMockAuditLogger()

	service := NewPaymentMatchingService(
		invoiceRepo,
		transactionRepo,
		paymentRepo,
		auditLogger,
	)

	// Create test invoice
	invoice := createTestInvoice(tenantID, "INV-001", 1000.00)
	invoiceRepo.Create(context.Background(), invoice)

	// Create already matched transaction
	txn := createTestTransaction(tenantID, "001", 1000.00, now)
	txn.Matched = true
	txn.MatchedInvoiceID = "other-invoice"
	transactionRepo.Create(context.Background(), txn)

	// Create match result
	match := &MatchResult{
		Transaction: txn,
		Invoice:     invoice,
		Confidence:  MatchConfidenceStrong,
		Score:       80,
	}

	// Try to confirm match - should fail
	_, err := service.ConfirmMatch(context.Background(), tenantID, actorID, match)
	if err == nil {
		t.Fatal("expected error when confirming already matched transaction")
	}

	// Check error - can't use errors.Is with custom error type
	// Verify the error message contains "already matched"
	errMsg := err.Error()
	if !containsIgnoreCase(errMsg, "already matched") && !containsIgnoreCase(errMsg, "already") {
		t.Errorf("expected error about already matched, got: %v", err)
	}
}

// containsIgnoreCase checks if a string contains a substring (case insensitive)
func containsIgnoreCase(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}

func TestPaymentMatchingService_RejectMatch(t *testing.T) {
	tenantID := "tenant-1"
	actorID := "user-1"
	now := time.Now()

	// Setup
	transactionRepo := newMockTransactionRepository()
	auditLogger := newpayment_matchingMockAuditLogger()

	service := NewPaymentMatchingService(nil, transactionRepo, nil, auditLogger)

	// Create matched transaction
	txn := createTestTransaction(tenantID, "001", 1000.00, now)
	txn.Matched = true
	txn.MatchedInvoiceID = "inv-123"
	transactionRepo.Create(context.Background(), txn)

	// Reject match
	err := service.RejectMatch(context.Background(), tenantID, txn.ID, actorID, "incorrect match")
	if err != nil {
		t.Fatalf("RejectMatch failed: %v", err)
	}

	// Verify transaction was unmarked
	updatedTxn, err := transactionRepo.GetByID(context.Background(), tenantID, txn.ID)
	if err != nil {
		t.Fatalf("failed to get updated transaction: %v", err)
	}

	if updatedTxn.Matched {
		t.Error("expected transaction to be unmarked")
	}

	if updatedTxn.MatchedInvoiceID != "" {
		t.Errorf("expected empty matched invoice ID, got %s", updatedTxn.MatchedInvoiceID)
	}

	// Verify audit log was created
	if len(auditLogger.entries) == 0 {
		t.Error("expected audit log entry")
	}

	entry := auditLogger.entries[0]
	if entry.Action != models.AuditActionPaymentMatchRejected {
		t.Errorf("expected action %s, got %s",
			models.AuditActionPaymentMatchRejected, entry.Action)
	}
}

func TestPaymentMatchingService_ConfirmMatches(t *testing.T) {
	tenantID := "tenant-1"
	actorID := "user-1"
	now := time.Now()

	// Setup
	invoiceRepo := newPaymentMockInvoiceRepository()
	transactionRepo := newMockTransactionRepository()
	paymentRepo := newMockPaymentRepository()
	auditLogger := newpayment_matchingMockAuditLogger()

	service := NewPaymentMatchingService(
		invoiceRepo,
		transactionRepo,
		paymentRepo,
		auditLogger,
	)

	// Create test invoices
	invoice1 := createTestInvoice(tenantID, "INV-001", 1000.00)
	invoice2 := createTestInvoice(tenantID, "INV-002", 500.00)
	invoiceRepo.Create(context.Background(), invoice1)
	invoiceRepo.Create(context.Background(), invoice2)

	// Create test transactions
	txn1 := createTestTransaction(tenantID, "001", 1000.00, now)
	txn1.PaymentReference = "INV-001"
	txn2 := createTestTransaction(tenantID, "002", 500.00, now)
	txn2.PaymentReference = "INV-002"
	transactionRepo.Create(context.Background(), txn1)
	transactionRepo.Create(context.Background(), txn2)

	// Create match results
	matches := []*MatchResult{
		{
			Transaction: txn1,
			Invoice:     invoice1,
			Confidence:  MatchConfidenceStrong,
			Score:       80,
		},
		{
			Transaction: txn2,
			Invoice:     invoice2,
			Confidence:  MatchConfidenceStrong,
			Score:       80,
		},
	}

	// Confirm matches
	payments, err := service.ConfirmMatches(context.Background(), tenantID, actorID, matches)
	if err != nil {
		t.Fatalf("ConfirmMatches failed: %v", err)
	}

	if len(payments) != 2 {
		t.Errorf("expected 2 payments, got %d", len(payments))
	}
}

func TestInferPaymentMethod(t *testing.T) {
	tests := []struct {
		name     string
		paymentType string
		expected string
	}{
		{"card payment", "CARD", "card"},
		{"credit card", "CREDIT_CARD", "card"},
		{"debit card", "DEBIT_CARD", "card"},
		{"transfer", "TRF", "bank_transfer"},
		{"bank transfer", "BANK_TRANSFER", "bank_transfer"},
		{"check", "CHK", "check"},
		{"cash", "CASH", "cash"},
		{"direct debit", "DD", "direct_debit"},
		{"unknown", "UNKNOWN", "bank_transfer"},
		{"empty", "", "bank_transfer"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			txn := &models.BankTransaction{PaymentType: tt.paymentType}
			result := inferPaymentMethod(txn)
			if result != tt.expected {
				t.Errorf("expected %s, got %s", tt.expected, result)
			}
		})
	}
}

func TestAmountsEqual(t *testing.T) {
	tests := []struct {
		name     string
		a        float64
		b        float64
		expected bool
	}{
		{"exact match", 100.00, 100.00, true},
		{"small difference", 100.00, 100.005, true},
		{"within epsilon", 100.00, 100.009, true},
		{"just outside epsilon", 100.00, 100.011, false},
		{"large difference", 100.00, 110.00, false},
		{"zero match", 0.00, 0.00, true},
		{"negative match", -100.00, -100.00, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := amountsEqual(tt.a, tt.b)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}
