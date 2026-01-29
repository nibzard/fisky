package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"fisky/src/internal/models"
	"fisky/src/internal/repo"
	"fisky/src/pkg/errors"
)

// PaymentMatchingService matches bank transactions to outbound invoices.
// It uses multiple matching strategies with confidence scoring to automate
// payment reconciliation for monthly payment reporting.
type PaymentMatchingService struct {
	invoiceRepo     repo.InvoiceRepository
	transactionRepo repo.BankTransactionRepository
	paymentRepo     repo.PaymentRepository
	auditLogger     AuditLogger
	now             func() time.Time
}

// NewPaymentMatchingService creates a new payment matching service.
func NewPaymentMatchingService(
	invoiceRepo repo.InvoiceRepository,
	transactionRepo repo.BankTransactionRepository,
	paymentRepo repo.PaymentRepository,
	auditLogger AuditLogger,
) *PaymentMatchingService {
	return &PaymentMatchingService{
		invoiceRepo:     invoiceRepo,
		transactionRepo: transactionRepo,
		paymentRepo:     paymentRepo,
		auditLogger:     auditLogger,
		now:             time.Now,
	}
}

// MatchConfidence represents the confidence level of a payment match.
type MatchConfidence string

const (
	// MatchConfidenceExact: All criteria match perfectly
	MatchConfidenceExact MatchConfidence = "exact"
	// MatchConfidenceStrong: Multiple criteria match with high confidence
	MatchConfidenceStrong MatchConfidence = "strong"
	// MatchConfidenceWeak: Some criteria match but manual review recommended
	MatchConfidenceWeak MatchConfidence = "weak"
)

// MatchResult represents a potential match between a transaction and invoice.
type MatchResult struct {
	// Transaction being matched
	Transaction *models.BankTransaction
	// Invoice being matched
	Invoice *models.Invoice
	// Confidence level of the match
	Confidence MatchConfidence
	// Score indicating match strength (0-100)
	Score int
	// Reasons explaining why this match was suggested
	Reasons []string
	// Warnings indicating potential issues
	Warnings []string
}

// MatchingOptions configures the matching behavior.
type MatchingOptions struct {
	// BankAccountID limits matching to a specific bank account
	BankAccountID string
	// DateFrom limits matching to transactions after this date
	DateFrom *time.Time
	// DateTo limits matching to transactions before this date
	DateTo *time.Time
	// MinConfidence filters results by minimum confidence level
	MinConfidence MatchConfidence
	// IncludeAlreadyMatched includes transactions that are already matched
	IncludeAlreadyMatched bool
	// Limit is the maximum number of results to return
	Limit int
}

// MatchingSummary provides statistics about matching results.
type MatchingSummary struct {
	// Total transactions processed
	TotalTransactions int
	// Exact matches found
	ExactMatches int
	// Strong matches found
	StrongMatches int
	// Weak matches found
	WeakMatches int
	// Unmatched transactions
	Unmatched int
	// Partial payment matches (multiple transactions for one invoice)
	PartialPayments int
}

// MatchTransactions matches bank transactions to outbound invoices.
// Returns match results and a summary of the matching process.
func (s *PaymentMatchingService) MatchTransactions(
	ctx context.Context,
	tenantID, actorID string,
	opts MatchingOptions,
) ([]*MatchResult, *MatchingSummary, error) {

	// Build filter for transactions
	filter := repo.BankTransactionFilter{
		BankAccountID:  opts.BankAccountID,
		BookingDateFrom: opts.DateFrom,
		BookingDateTo:   opts.DateTo,
		Direction:       "credit", // Only incoming payments
		Limit:           opts.Limit,
	}

	// Only fetch unmatched unless explicitly requested
	if !opts.IncludeAlreadyMatched {
		unmatched := false
		filter.Matched = &unmatched
	}

	// Get transactions to match
	transactions, err := s.transactionRepo.List(ctx, tenantID, filter)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load transactions: %w", err)
	}

	// Get outstanding outbound invoices
	invoices, err := s.getOutstandingInvoices(ctx, tenantID)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load invoices: %w", err)
	}

	// Match each transaction
	results := make([]*MatchResult, 0, len(transactions))
	summary := &MatchingSummary{
		TotalTransactions: len(transactions),
	}

	for _, txn := range transactions {
		if txn == nil {
			continue
		}

		// Skip already matched transactions (unless requested)
		if txn.Matched && !opts.IncludeAlreadyMatched {
			summary.Unmatched++
			continue
		}

		// Find best match for this transaction
		match := s.findBestMatch(txn, invoices)
		if match != nil {
			// Filter by minimum confidence
			if s.meetsMinConfidence(match.Confidence, opts.MinConfidence) {
				results = append(results, match)
			}

			// Update summary counts
			switch match.Confidence {
			case MatchConfidenceExact:
				summary.ExactMatches++
			case MatchConfidenceStrong:
				summary.StrongMatches++
			case MatchConfidenceWeak:
				summary.WeakMatches++
			}

			if len(match.Warnings) > 0 {
				summary.PartialPayments++
			}
		} else {
			summary.Unmatched++
		}
	}

	// Log audit event
	if s.auditLogger != nil {
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:    actorID,
			TenantID:   tenantID,
			Action:     models.AuditActionPaymentMatched,
			TargetType: "payment_matching",
			Success:    true,
			Details: map[string]interface{}{
				"total_transactions": summary.TotalTransactions,
				"exact_matches":      summary.ExactMatches,
				"strong_matches":     summary.StrongMatches,
				"weak_matches":       summary.WeakMatches,
				"unmatched":          summary.Unmatched,
			},
		})
	}

	return results, summary, nil
}

// findBestMatch finds the best matching invoice for a transaction.
func (s *PaymentMatchingService) findBestMatch(
	transaction *models.BankTransaction,
	invoices []*models.Invoice,
) *MatchResult {
	var bestMatch *MatchResult
	bestScore := -1

	for _, invoice := range invoices {
		if invoice == nil {
			continue
		}

		match := s.scoreMatch(transaction, invoice)
		if match != nil && match.Score > bestScore {
			bestMatch = match
			bestScore = match.Score
		}
	}

	// Only return matches with minimum score of 30 (weak but plausible)
	if bestMatch != nil && bestScore < 30 {
		return nil
	}

	return bestMatch
}

// scoreMatch scores a potential transaction-invoice match.
func (s *PaymentMatchingService) scoreMatch(
	transaction *models.BankTransaction,
	invoice *models.Invoice,
) *MatchResult {
	if transaction == nil || invoice == nil {
		return nil
	}

	// Skip inbound invoices (we're matching payments for outbound invoices)
	if !invoice.IsOutbound() {
		return nil
	}

	// Skip draft invoices
	if invoice.IsDraft() {
		return nil
	}

	score := 0
	reasons := make([]string, 0)
	warnings := make([]string, 0)

	// Strategy 1: Exact amount match (highest weight)
	txnAmount := transaction.GetAmount()
	invoiceAmount := invoice.Totals.DueAmount
	if invoiceAmount == 0 {
		invoiceAmount = invoice.Totals.GrossAmount
	}

	// Check for exact amount match
	if amountsEqual(txnAmount, invoiceAmount) {
		score += 50
		reasons = append(reasons, "exact_amount_match")
	} else if txnAmount < invoiceAmount {
		// Partial payment
		score += 25
		reasons = append(reasons, "partial_payment")
		warnings = append(warnings, fmt.Sprintf("partial payment: %.2f of %.2f", txnAmount, invoiceAmount))
	} else {
		// Overpayment
		score += 15
		warnings = append(warnings, fmt.Sprintf("overpayment: %.2f of %.2f", txnAmount, invoiceAmount))
	}

	// Strategy 2: Virtual account reference (Croatian specific)
	virtualAccount := strings.TrimSpace(invoice.PaymentTerms.VirtualAccount)
	if virtualAccount != "" {
		// Check payment reference
		if strings.Contains(strings.ToUpper(transaction.PaymentReference), strings.ToUpper(virtualAccount)) {
			score += 40
			reasons = append(reasons, "virtual_account_match")
		}
		// Check end-to-end ID
		if strings.Contains(strings.ToUpper(transaction.EndToEndID), strings.ToUpper(virtualAccount)) {
			score += 40
			reasons = append(reasons, "virtual_account_e2e_match")
		}
		// Check bank reference
		if strings.Contains(strings.ToUpper(transaction.BankReference), strings.ToUpper(virtualAccount)) {
			score += 35
			reasons = append(reasons, "virtual_account_bank_ref_match")
		}
	}

	// Strategy 3: Invoice number in reference
	invoiceNumber := strings.TrimSpace(invoice.InvoiceNumber)
	if invoiceNumber != "" {
		if strings.Contains(strings.ToUpper(transaction.PaymentReference), strings.ToUpper(invoiceNumber)) {
			score += 30
			reasons = append(reasons, "invoice_number_reference")
		}
		if strings.Contains(strings.ToUpper(transaction.Description), strings.ToUpper(invoiceNumber)) {
			score += 25
			reasons = append(reasons, "invoice_number_description")
		}
	}

	// Strategy 4: Customer OIB in reference (Croatian specific)
	customerOIB := strings.TrimSpace(invoice.Customer.OIB)
	if customerOIB != "" {
		if strings.Contains(transaction.PaymentReference, customerOIB) {
			score += 20
			reasons = append(reasons, "oib_reference")
		}
		if strings.Contains(transaction.DebtorName, customerOIB) {
			score += 15
			reasons = append(reasons, "oib_payer_name")
		}
	}

	// Strategy 5: Payer name matches customer name
	payerName := strings.TrimSpace(transaction.DebtorName)
	customerName := strings.TrimSpace(invoice.Customer.Name)
	if payerName != "" && customerName != "" {
		// Check for exact match
		if strings.EqualFold(payerName, customerName) {
			score += 15
			reasons = append(reasons, "payer_name_exact")
		} else if strings.Contains(strings.ToUpper(payerName), strings.ToUpper(customerName)) ||
			strings.Contains(strings.ToUpper(customerName), strings.ToUpper(payerName)) {
			// Partial name match
			score += 10
			reasons = append(reasons, "payer_name_partial")
		}
	}

	// Strategy 6: Date reasonableness check
	if invoice.DueDate != nil {
		daysAfterDue := transaction.BookingDate.Sub(*invoice.DueDate).Hours() / 24
		if daysAfterDue >= 0 && daysAfterDue <= 90 {
			// Payment within 90 days of due date is reasonable
			score += 10
			reasons = append(reasons, "reasonable_payment_date")
		} else if daysAfterDue < 0 {
			// Payment before due date
			score += 10
			reasons = append(reasons, "early_payment")
		} else {
			warnings = append(warnings, fmt.Sprintf("payment %.0f days after due date", daysAfterDue))
		}
	}

	// Determine confidence level based on score
	confidence := s.determineConfidence(score, reasons, warnings)

	return &MatchResult{
		Transaction: transaction,
		Invoice:     invoice,
		Confidence:  confidence,
		Score:       score,
		Reasons:     reasons,
		Warnings:    warnings,
	}
}

// determineConfidence determines the confidence level from the score and match details.
func (s *PaymentMatchingService) determineConfidence(
	score int,
	reasons, warnings []string,
) MatchConfidence {
	// Exact match: high score + no warnings
	if score >= 100 && len(warnings) == 0 {
		return MatchConfidenceExact
	}

	// Strong match: high score or exact amount with good reference match
	if score >= 70 {
		return MatchConfidenceStrong
	}

	// Strong match: exact amount with virtual account
	if score >= 60 {
		hasStrongReason := false
		for _, r := range reasons {
			if r == "virtual_account_match" || r == "virtual_account_e2e_match" {
				hasStrongReason = true
				break
			}
		}
		if hasStrongReason {
			return MatchConfidenceStrong
		}
	}

	// Weak match: moderate score
	if score >= 40 {
		return MatchConfidenceStrong
	}

	// Weak match: lower score but still plausible
	if score >= 30 {
		return MatchConfidenceWeak
	}

	return MatchConfidenceWeak
}

// meetsMinConfidence checks if a confidence level meets the minimum requirement.
func (s *PaymentMatchingService) meetsMinConfidence(
	confidence, min MatchConfidence,
) bool {
	levels := map[MatchConfidence]int{
		MatchConfidenceWeak:   1,
		MatchConfidenceStrong: 2,
		MatchConfidenceExact:  3,
	}

	minLevel := levels[min]
	confLevel := levels[confidence]

	return confLevel >= minLevel
}

// getOutstandingInvoices gets outbound invoices that may have outstanding payments.
func (s *PaymentMatchingService) getOutstandingInvoices(
	ctx context.Context,
	tenantID string,
) ([]*models.Invoice, error) {
	// Get sent/delivered outbound invoices
	// In a real implementation, this would query for invoices with specific statuses
	// For now, we'll use the invoice repository list with appropriate filters

	outboundDir := models.InvoiceDirectionOutbound
	invoices, err := s.invoiceRepo.List(ctx, tenantID, repo.InvoiceFilter{
		Direction: &outboundDir,
		Limit:     1000,
	})
	if err != nil {
		return nil, err
	}

	// Filter to only include invoices that could have payments
	outstanding := make([]*models.Invoice, 0)
	for _, inv := range invoices {
		if inv == nil {
			continue
		}
		// Skip drafts
		if inv.IsDraft() {
			continue
		}
		// Skip fully paid invoices
		if inv.Totals.PaidAmount >= inv.Totals.GrossAmount {
			continue
		}
		outstanding = append(outstanding, inv)
	}

	return outstanding, nil
}

// ConfirmMatch confirms a match and creates the payment record.
// This marks the transaction as matched and records the payment.
func (s *PaymentMatchingService) ConfirmMatch(
	ctx context.Context,
	tenantID, actorID string,
	match *MatchResult,
) (*models.Payment, error) {
	if match == nil {
		return nil, fmt.Errorf("match is required")
	}
	if match.Transaction == nil {
		return nil, fmt.Errorf("match transaction is required")
	}
	if match.Invoice == nil {
		return nil, fmt.Errorf("match invoice is required")
	}

	now := s.nowUTC()

	// Check if transaction is already matched
	if match.Transaction.Matched {
		return nil, errors.ErrTransactionAlreadyMatched
	}

	// Create payment record
	payment := &models.Payment{
		ID:          generatePaymentID(),
		TenantID:    tenantID,
		InvoiceID:   match.Invoice.ID,
		Amount:      match.Transaction.GetAmount(),
		PaidAt:      match.Transaction.BookingDate,
		Method:      inferPaymentMethod(match.Transaction),
		Reference:   match.Transaction.EntryReference,
		BankAccount: match.Transaction.BankAccountID,
		PayerName:   match.Transaction.DebtorName,
		PayerOIB:    "", // OIB would need to be extracted from transaction description
		RecordedBy:  actorID,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	// Store payment
	if s.paymentRepo != nil {
		if err := s.paymentRepo.Create(ctx, payment); err != nil {
			return nil, fmt.Errorf("failed to create payment: %w", err)
		}
	}

	// Mark transaction as matched
	confidenceStr := string(match.Confidence)
	if s.transactionRepo != nil {
		if err := s.transactionRepo.UpdateMatch(
			ctx,
			tenantID,
			match.Transaction.ID,
			match.Invoice.ID,
			confidenceStr,
		); err != nil {
			return nil, fmt.Errorf("failed to update transaction match: %w", err)
		}
	}

	// Log audit event
	if s.auditLogger != nil {
		details := map[string]interface{}{
			"invoice_id":  match.Invoice.ID,
			"invoice_number": match.Invoice.InvoiceNumber,
			"amount":      payment.Amount,
			"confidence":  match.Confidence,
			"score":       match.Score,
			"reasons":     match.Reasons,
		}
		if len(match.Warnings) > 0 {
			details["warnings"] = match.Warnings
		}
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:    actorID,
			TenantID:   tenantID,
			Action:     models.AuditActionPaymentRecorded,
			TargetType: "payment",
			TargetID:   payment.ID,
			Success:    true,
			Details:    details,
		})
	}

	return payment, nil
}

// ConfirmMatches confirms multiple matches in batch.
func (s *PaymentMatchingService) ConfirmMatches(
	ctx context.Context,
	tenantID, actorID string,
	matches []*MatchResult,
) ([]*models.Payment, error) {
	payments := make([]*models.Payment, 0, len(matches))

	for _, match := range matches {
		payment, err := s.ConfirmMatch(ctx, tenantID, actorID, match)
		if err != nil {
			return payments, fmt.Errorf("failed to confirm match for transaction %s: %w",
				match.Transaction.ID, err)
		}
		payments = append(payments, payment)
	}

	return payments, nil
}

// GetMatchesForInvoice returns all payment matches for a specific invoice.
func (s *PaymentMatchingService) GetMatchesForInvoice(
	ctx context.Context,
	tenantID, invoiceID string,
) ([]*models.PaymentMatch, error) {
	// Get transactions matched to this invoice
	filter := repo.BankTransactionFilter{
		Limit: 100,
	}

	transactions, err := s.transactionRepo.List(ctx, tenantID, filter)
	if err != nil {
		return nil, fmt.Errorf("failed to load transactions: %w", err)
	}

	matches := make([]*models.PaymentMatch, 0)
	for _, txn := range transactions {
		if txn.Matched && txn.MatchedInvoiceID == invoiceID {
			match := &models.PaymentMatch{
				ID:            fmt.Sprintf("match-%s", txn.ID),
				TenantID:      tenantID,
				InvoiceID:     invoiceID,
				Amount:        txn.GetAmount(),
				PaidAt:        txn.BookingDate,
				Method:        inferPaymentMethod(txn),
				Reference:     txn.EntryReference,
				TransactionID: txn.ID,
				BankAccount:   txn.BankAccountID,
				PayerName:     txn.DebtorName,
				MatchedAt:     getTimeValue(txn.MatchedAt),
				MatchedBy:     "system", // System match
			}
			matches = append(matches, match)
		}
	}

	return matches, nil
}

// RejectMatch rejects a match for a transaction, marking it as unmatched.
func (s *PaymentMatchingService) RejectMatch(
	ctx context.Context,
	tenantID, transactionID, actorID, reason string,
) error {
	// Clear the match on the transaction
	if s.transactionRepo != nil {
		if err := s.transactionRepo.UpdateMatch(ctx, tenantID, transactionID, "", ""); err != nil {
			return fmt.Errorf("failed to clear transaction match: %w", err)
		}
	}

	// Log audit event
	if s.auditLogger != nil {
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:    actorID,
			TenantID:   tenantID,
			Action:     models.AuditActionPaymentMatchRejected,
			TargetType: "bank_transaction",
			TargetID:   transactionID,
			Success:    true,
			Details: map[string]interface{}{
				"reason": reason,
			},
		})
	}

	return nil
}

// inferPaymentMethod infers the payment method from transaction details.
func inferPaymentMethod(txn *models.BankTransaction) string {
	if txn == nil {
		return "unknown"
	}

	switch strings.ToUpper(txn.PaymentType) {
	case "CARD", "CREDIT_CARD", "DEBIT_CARD":
		return "card"
	case "TRF", "TRANSFER", "BANK_TRANSFER":
		return "bank_transfer"
	case "CHK", "CHECK":
		return "check"
	case "CASH":
		return "cash"
	case "DD", "DIRECT_DEBIT":
		return "direct_debit"
	default:
		return "bank_transfer" // Default for bank transactions
	}
}

// amountsEqual checks if two amounts are equal (with floating point tolerance).
func amountsEqual(a, b float64) bool {
	const epsilon = 0.01
	diff := a - b
	if diff < 0 {
		diff = -diff
	}
	return diff < epsilon
}

// getTimeValue safely dereferences a time pointer, returning zero time if nil.
func getTimeValue(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return *t
}

func (s *PaymentMatchingService) nowUTC() time.Time {
	if s.now == nil {
		return time.Now().UTC()
	}
	return s.now().UTC()
}

func generatePaymentID() string {
	return fmt.Sprintf("pay_%d", time.Now().UnixNano())
}
