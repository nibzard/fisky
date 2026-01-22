package models

import "time"

// BankAccount represents a connected bank account for a tenant.
type BankAccount struct {
	// Primary key
	ID string `json:"id" db:"id"`

	// Tenant (multi-tenancy)
	TenantID string `json:"tenant_id" db:"tenant_id"`

	// Account details
	AccountID     string `json:"account_id,omitempty" db:"account_id"`      // Provider-specific account ID
	Provider      string `json:"provider,omitempty" db:"provider"`           // nordigen, manual, etc.
	AccountNumber string `json:"account_number,omitempty" db:"account_number"` // Masked for display
	IBAN          string `json:"iban,omitempty" db:"iban"`
	BIC           string `json:"bic,omitempty" db:"bic"`
	BankName      string `json:"bank_name,omitempty" db:"bank_name"`
	AccountName   string `json:"account_name,omitempty" db:"account_name"`
	Currency      string `json:"currency,omitempty" db:"currency"`

	// Connection status
	Status    string    `json:"status" db:"status"`              // active, inactive, error, revoked
	ValidFrom time.Time `json:"valid_from" db:"valid_from"`
	ValidUntil *time.Time `json:"valid_until,omitempty" db:"valid_until"`

	// User who linked the account
	LinkedBy string `json:"linked_by" db:"linked_by"`

	// Metadata
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt time.Time  `json:"updated_at" db:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

// BankStatement represents an ingested bank statement.
type BankStatement struct {
	// Primary key
	ID string `json:"id" db:"id"`

	// Tenant (multi-tenancy)
	TenantID string `json:"tenant_id" db:"tenant_id"`

	// Bank account reference
	BankAccountID string `json:"bank_account_id" db:"bank_account_id"`

	// Statement source
	Source        string `json:"source" db:"source"`           // manual_upload, nordigen, etc.
	SourceType    string `json:"source_type" db:"source_type"` // camt053, csv, iso20022
	OriginalFileName string `json:"original_file_name,omitempty" db:"original_file_name"`

	// Statement period
	StartDate    time.Time `json:"start_date" db:"start_date"`
	EndDate      time.Time `json:"end_date" db:"end_date"`
	StatementDate time.Time `json:"statement_date" db:"statement_date"` // Date statement was generated

	// Opening/closing balances
	OpeningBalance float64 `json:"opening_balance" db:"opening_balance"`
	ClosingBalance float64 `json:"closing_balance" db:"closing_balance"`
	Currency       string  `json:"currency" db:"currency"`

	// Transaction counts
	TransactionCount int `json:"transaction_count" db:"transaction_count"`

	// Storage location for original statement
	StatementLocation string `json:"statement_location,omitempty" db:"statement_location"`
	StatementHash     string `json:"statement_hash,omitempty" db:"statement_hash"`
	StatementHashAlgo string `json:"statement_hash_algo,omitempty" db:"statement_hash_algo"`

	// Processing status
	Status        string    `json:"status" db:"status"`                // pending, processing, completed, failed
	ProcessedAt   *time.Time `json:"processed_at,omitempty" db:"processed_at"`
	ErrorMessage  string    `json:"error_message,omitempty" db:"error_message"`

	// User who uploaded/triggered ingestion
	IngestedBy string `json:"ingested_by" db:"ingested_by"`

	// Metadata
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// BankTransaction represents a normalized bank transaction from an ingested statement.
// This model is used for payment matching and reconciliation.
type BankTransaction struct {
	// Primary key
	ID string `json:"id" db:"id"`

	// Tenant (multi-tenancy)
	TenantID string `json:"tenant_id" db:"tenant_id"`

	// Statement reference
	StatementID string `json:"statement_id" db:"statement_id"`
	BankAccountID string `json:"bank_account_id" db:"bank_account_id"`

	// Transaction identification
	TransactionID string `json:"transaction_id,omitempty" db:"transaction_id"`   // Bank's transaction ID
	EntryReference string `json:"entry_reference,omitempty" db:"entry_reference"` // Reference from statement
	InternalRef    string `json:"internal_ref,omitempty" db:"internal_ref"`       // Internal reference

	// Transaction details
	BookingDate    time.Time `json:"booking_date" db:"booking_date"`       // Date posted to account
	ValueDate      time.Time `json:"value_date" db:"value_date"`           // Date value was transferred
	TransactionDate *time.Time `json:"transaction_date,omitempty" db:"transaction_date"` // Original transaction date

	// Amounts (negative = debit/outflow, positive = credit/inflow)
	Amount        float64 `json:"amount" db:"amount"`
	AmountCurrency string `json:"amount_currency,omitempty" db:"amount_currency"`

	// Exchange info (for foreign transactions)
	ExchangeRate     float64 `json:"exchange_rate,omitempty" db:"exchange_rate"`
	OriginalAmount   float64 `json:"original_amount,omitempty" db:"original_amount"`
	OriginalCurrency string  `json:"original_currency,omitempty" db:"original_currency"`

	// Counterparty information
	CreditorName     string `json:"creditor_name,omitempty" db:"creditor_name"`
	CreditorAccount  string `json:"creditor_account,omitempty" db:"creditor_account"`
	CreditorBIC      string `json:"creditor_bic,omitempty" db:"creditor_bic"`
	DebtorName       string `json:"debtor_name,omitempty" db:"debtor_name"`
	DebtorAccount    string `json:"debtor_account,omitempty" db:"debtor_account"`
	DebtorBIC        string `json:"debtor_bic,omitempty" db:"debtor_bic"`

	// Payment details
	PaymentType      string `json:"payment_type,omitempty" db:"payment_type"`         // TRF, CHK, CARD, etc.
	PaymentPurpose   string `json:"payment_purpose,omitempty" db:"payment_purpose"`
	PaymentReference string `json:"payment_reference,omitempty" db:"payment_reference"` // OIB, invoice number, etc.
	BankReference    string `json:"bank_reference,omitempty" db:"bank_reference"`
	EndToEndID       string `json:"end_to_end_id,omitempty" db:"end_to_end_id"`
	MandateID        string `json:"mandate_id,omitempty" db:"mandate_id"`

	// Transaction classification
	Direction string `json:"direction" db:"direction"` // credit (inflow), debit (outflow)
	Category  string `json:"category,omitempty" db:"category"` // payment, fee, interest, transfer, etc.

	// Description and details
	Description    string `json:"description,omitempty" db:"description"`
	Unstructured   string `json:"unstructured,omitempty" db:"unstructured"`
	AdditionalInfo string `json:"additional_info,omitempty" db:"additional_info"`

	// Reconciliation status
	Matched         bool      `json:"matched" db:"matched"`
	MatchedInvoiceID string   `json:"matched_invoice_id,omitempty" db:"matched_invoice_id"`
	MatchedAt       *time.Time `json:"matched_at,omitempty" db:"matched_at"`
	MatchConfidence string    `json:"match_confidence,omitempty" db:"match_confidence"` // exact, strong, weak

	// Metadata
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// IsCredit returns true if this is a credit (inflow) transaction.
// Prefers explicit Direction when set, falls back to amount sign.
func (t *BankTransaction) IsCredit() bool {
	if t.Direction != "" {
		return t.Direction == "credit"
	}
	return t.Amount > 0
}

// IsDebit returns true if this is a debit (outflow) transaction.
// Prefers explicit Direction when set, falls back to amount sign.
func (t *BankTransaction) IsDebit() bool {
	if t.Direction != "" {
		return t.Direction == "debit"
	}
	return t.Amount < 0
}

// GetAmount returns the absolute value of the transaction amount.
func (t *BankTransaction) GetAmount() float64 {
	if t.Amount < 0 {
		return -t.Amount
	}
	return t.Amount
}

// BankAccountRepositoryFilter defines filtering options for listing bank accounts
type BankAccountRepositoryFilter struct {
	Status        string
	Provider      string
	IncludeDeleted bool
	Limit         int
	Offset        int
}

// BankStatementRepositoryFilter defines filtering options for listing statements
type BankStatementRepositoryFilter struct {
	BankAccountID string
	Source        string
	Status        string
	StartDateFrom *time.Time
	StartDateTo   *time.Time
	EndDateFrom   *time.Time
	EndDateTo     *time.Time
	IncludeDeleted bool
	Limit         int
	Offset        int
	SortBy        string
	SortOrder     string
}

// BankTransactionRepositoryFilter defines filtering options for listing transactions
type BankTransactionRepositoryFilter struct {
	StatementID    string
	BankAccountID  string
	Matched        *bool
	Direction      string
	BookingDateFrom *time.Time
	BookingDateTo   *time.Time
	AmountFrom     *float64
	AmountTo       *float64
	IncludeDeleted bool
	Limit          int
	Offset         int
	SortBy         string
	SortOrder      string
}

// ValidatePeriod checks that the statement period is valid.
func (s *BankStatement) ValidatePeriod() error {
	if s.StartDate.IsZero() {
		return &ValidationError{Field: "start_date", Message: "start date is required"}
	}
	if s.EndDate.IsZero() {
		return &ValidationError{Field: "end_date", Message: "end date is required"}
	}
	if s.EndDate.Before(s.StartDate) {
		return &ValidationError{Field: "end_date", Message: "end date cannot be before start date"}
	}
	return nil
}

// ValidationError represents a validation error for a specific field.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}
