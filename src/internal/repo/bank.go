package repo

import (
	"context"
	"fisky/src/internal/models"
	"time"
)

// BankAccountRepository defines database operations for bank accounts
type BankAccountRepository interface {
	// Create stores a new bank account
	Create(ctx context.Context, account *models.BankAccount) error

	// GetByID retrieves a bank account by ID
	GetByID(ctx context.Context, tenantID, accountID string) (*models.BankAccount, error)

	// GetByIBAN retrieves a bank account by IBAN
	GetByIBAN(ctx context.Context, tenantID, iban string) (*models.BankAccount, error)

	// GetByProviderAccountID retrieves a bank account by provider-specific account ID
	GetByProviderAccountID(ctx context.Context, tenantID, provider, accountID string) (*models.BankAccount, error)

	// Update updates an existing bank account
	Update(ctx context.Context, account *models.BankAccount) error

	// Delete soft-deletes a bank account
	Delete(ctx context.Context, tenantID, accountID string) error

	// List retrieves bank accounts with filtering
	List(ctx context.Context, tenantID string, filter BankAccountFilter) ([]*models.BankAccount, error)

	// Count returns the count of bank accounts matching the filter
	Count(ctx context.Context, tenantID string, filter BankAccountFilter) (int64, error)
}

// BankAccountFilter defines filtering options for listing bank accounts
type BankAccountFilter struct {
	Status         string
	Provider       string
	IncludeDeleted bool
	Limit          int
	Offset         int
	SortBy         string
	SortOrder      string
}

// BankStatementRepository defines database operations for bank statements
type BankStatementRepository interface {
	// Create stores a new bank statement
	Create(ctx context.Context, statement *models.BankStatement) error

	// GetByID retrieves a bank statement by ID
	GetByID(ctx context.Context, tenantID, statementID string) (*models.BankStatement, error)

	// GetByHash retrieves a bank statement by its hash (for duplicate detection)
	GetByHash(ctx context.Context, tenantID, hash string) (*models.BankStatement, error)

	// Update updates an existing bank statement
	Update(ctx context.Context, statement *models.BankStatement) error

	// Delete soft-deletes a bank statement
	Delete(ctx context.Context, tenantID, statementID string) error

	// List retrieves bank statements with filtering
	List(ctx context.Context, tenantID string, filter BankStatementFilter) ([]*models.BankStatement, error)

	// Count returns the count of bank statements matching the filter
	Count(ctx context.Context, tenantID string, filter BankStatementFilter) (int64, error)

	// GetPendingProcessing retrieves statements pending processing
	GetPendingProcessing(ctx context.Context, tenantID string) ([]*models.BankStatement, error)
}

// BankStatementFilter defines filtering options for listing bank statements
type BankStatementFilter struct {
	BankAccountID  string
	Source         string
	Status         string
	StartDateFrom  *time.Time
	StartDateTo    *time.Time
	EndDateFrom    *time.Time
	EndDateTo      *time.Time
	IncludeDeleted bool
	Limit          int
	Offset         int
	SortBy         string
	SortOrder      string
}

// BankTransactionRepository defines database operations for bank transactions
type BankTransactionRepository interface {
	// Create stores a new bank transaction
	Create(ctx context.Context, transaction *models.BankTransaction) error

	// CreateBatch stores multiple bank transactions efficiently
	CreateBatch(ctx context.Context, transactions []*models.BankTransaction) error

	// GetByID retrieves a bank transaction by ID
	GetByID(ctx context.Context, tenantID, transactionID string) (*models.BankTransaction, error)

	// GetByStatementID retrieves all transactions for a statement
	GetByStatementID(ctx context.Context, tenantID, statementID string) ([]*models.BankTransaction, error)

	// Update updates an existing bank transaction
	Update(ctx context.Context, transaction *models.BankTransaction) error

	// Delete soft-deletes a bank transaction
	Delete(ctx context.Context, tenantID, transactionID string) error

	// List retrieves bank transactions with filtering
	List(ctx context.Context, tenantID string, filter BankTransactionFilter) ([]*models.BankTransaction, error)

	// Count returns the count of bank transactions matching the filter
	Count(ctx context.Context, tenantID string, filter BankTransactionFilter) (int64, error)

	// GetUnmatched retrieves unmatched transactions for matching
	GetUnmatched(ctx context.Context, tenantID string, bankAccountID string, limit int) ([]*models.BankTransaction, error)

	// UpdateMatch updates the match status of a transaction
	UpdateMatch(ctx context.Context, tenantID, transactionID, invoiceID string, confidence string) error
}

// BankTransactionFilter defines filtering options for listing bank transactions
type BankTransactionFilter struct {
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

// StatementStorage stores original bank statement files for evidence retention.
type StatementStorage interface {
	// StoreStatement stores the original statement file
	StoreStatement(ctx context.Context, statementID string, data []byte) (location string, hash string, err error)

	// GetStatement retrieves the stored statement file
	GetStatement(ctx context.Context, location string) ([]byte, error)
}
