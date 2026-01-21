package service

import (
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"strings"
	"time"

	"fisky/src/internal/models"
	"fisky/src/internal/repo"
	"fisky/src/pkg/errors"
)

// StatementIngestionService handles bank statement ingestion and normalization.
// It supports CAMT.053 (ISO 20022) and CSV formats, normalizing transactions
// into a canonical internal model for payment matching and reconciliation.
type StatementIngestionService struct {
	bankAccountRepo    repo.BankAccountRepository
	statementRepo      repo.BankStatementRepository
	transactionRepo    repo.BankTransactionRepository
	statementStorage   repo.StatementStorage
	auditLogger        AuditLogger
	now                func() time.Time
}

// NewStatementIngestionService creates a new statement ingestion service.
func NewStatementIngestionService(
	bankAccountRepo repo.BankAccountRepository,
	statementRepo repo.BankStatementRepository,
	transactionRepo repo.BankTransactionRepository,
	statementStorage repo.StatementStorage,
	auditLogger AuditLogger,
) *StatementIngestionService {
	return &StatementIngestionService{
		bankAccountRepo:  bankAccountRepo,
		statementRepo:    statementRepo,
		transactionRepo:  transactionRepo,
		statementStorage: statementStorage,
		auditLogger:      auditLogger,
		now:              time.Now,
	}
}

// NewStatementIngestionServiceLite creates a minimal service for testing.
func NewStatementIngestionServiceLite() *StatementIngestionService {
	return &StatementIngestionService{}
}

// IngestionResult contains the result of a statement ingestion.
type IngestionResult struct {
	// Success indicates if the ingestion was successful
	Success bool

	// StatementID is the ID of the created statement
	StatementID string

	// TransactionCount is the number of transactions ingested
	TransactionCount int

	// Duplicate indicates if this was a duplicate statement
	Duplicate bool

	// OriginalStatementID is the ID of the original statement (if duplicate)
	OriginalStatementID string

	// Error contains any error message
	Error string

	// Timestamp is when the ingestion occurred
	Timestamp time.Time
}

// IngestCAMT053 ingests a CAMT.053 format bank statement (ISO 20022).
// CAMT.053 is the standard format for bank-to-customer statement reporting.
func (s *StatementIngestionService) IngestCAMT053(
	ctx context.Context,
	tenantID, bankAccountID, actorID string,
	data []byte,
	filename string,
) (*IngestionResult, error) {
	now := s.nowUTC()
	result := &IngestionResult{
		Timestamp: now,
	}

	// Calculate hash for duplicate detection
	hash := sha256.Sum256(data)
	hashStr := hex.EncodeToString(hash[:])

	// Check for duplicate statement
	if s.statementRepo != nil {
		existing, err := s.statementRepo.GetByHash(ctx, tenantID, hashStr)
		if err == nil && existing != nil {
			result.Duplicate = true
			result.OriginalStatementID = existing.ID
			result.Success = true
			return result, &errors.ErrStatementDuplicate{
				StatementID: existing.ID,
			}
		}
	}

	// Parse CAMT.053 XML
	stmt, transactions, err := s.parseCAMT053(data)
	if err != nil {
		result.Error = fmt.Sprintf("failed to parse CAMT.053: %v", err)
		return result, errors.NewStatementParseError("camt053", err)
	}

	// Store original statement
	var location string
	if s.statementStorage != nil {
		storedLocation, storedHash, err := s.statementStorage.StoreStatement(ctx, stmt.ID, data)
		if err != nil {
			result.Error = fmt.Sprintf("failed to store statement: %v", err)
			return result, fmt.Errorf("failed to store statement: %w", err)
		}
		location = storedLocation
		if storedHash != "" {
			stmt.StatementHash = storedHash
		}
	}

	// Populate statement metadata
	stmt.TenantID = tenantID
	stmt.BankAccountID = bankAccountID
	stmt.SourceType = "camt053"
	stmt.Source = "manual_upload"
	stmt.OriginalFileName = filename
	stmt.StatementLocation = location
	stmt.StatementHash = hashStr
	stmt.StatementHashAlgo = "SHA-256"
	stmt.Status = models.StatementStatusCompleted
	stmt.TransactionCount = len(transactions)
	stmt.ProcessedAt = &now
	stmt.IngestedBy = actorID
	stmt.CreatedAt = now
	stmt.UpdatedAt = now

	// Validate statement period
	if err := stmt.ValidatePeriod(); err != nil {
		result.Error = fmt.Sprintf("invalid statement period: %v", err)
		return result, err
	}

	// Store statement
	if s.statementRepo != nil {
		if err := s.statementRepo.Create(ctx, stmt); err != nil {
			result.Error = fmt.Sprintf("failed to store statement: %v", err)
			return result, fmt.Errorf("failed to store statement: %w", err)
		}
	}

	// Normalize and store transactions
	for _, tx := range transactions {
		tx.TenantID = tenantID
		tx.StatementID = stmt.ID
		tx.BankAccountID = bankAccountID
		tx.CreatedAt = now
		tx.UpdatedAt = now

		if s.transactionRepo != nil {
			if err := s.transactionRepo.Create(ctx, tx); err != nil {
				result.Error = fmt.Sprintf("failed to store transaction: %v", err)
				return result, fmt.Errorf("failed to store transaction: %w", err)
			}
		}
	}

	result.Success = true
	result.StatementID = stmt.ID
	result.TransactionCount = len(transactions)

	// Log audit event
	if s.auditLogger != nil {
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:    actorID,
			TenantID:   tenantID,
			Action:     models.AuditActionBankStatementIngested,
			TargetType: "bank_statement",
			TargetID:   stmt.ID,
			Success:    true,
			Details: map[string]interface{}{
				"source":           "manual_upload",
				"source_type":      "camt053",
				"transaction_count": len(transactions),
				"start_date":       stmt.StartDate.UTC().Format(time.RFC3339),
				"end_date":         stmt.EndDate.UTC().Format(time.RFC3339),
				"hash":             stmt.StatementHash,
			},
		})
	}

	return result, nil
}

// IngestCSV ingests a CSV format bank statement.
// The CSV format is inferred based on column headers.
func (s *StatementIngestionService) IngestCSV(
	ctx context.Context,
	tenantID, bankAccountID, actorID string,
	data []byte,
	filename string,
) (*IngestionResult, error) {
	now := s.nowUTC()
	result := &IngestionResult{
		Timestamp: now,
	}

	// Calculate hash for duplicate detection
	hash := sha256.Sum256(data)
	hashStr := hex.EncodeToString(hash[:])

	// Check for duplicate statement
	if s.statementRepo != nil {
		existing, err := s.statementRepo.GetByHash(ctx, tenantID, hashStr)
		if err == nil && existing != nil {
			result.Duplicate = true
			result.OriginalStatementID = existing.ID
			result.Success = true
			return result, &errors.ErrStatementDuplicate{
				StatementID: existing.ID,
			}
		}
	}

	// Parse CSV
	stmt, transactions, err := s.parseCSV(data, filename)
	if err != nil {
		result.Error = fmt.Sprintf("failed to parse CSV: %v", err)
		return result, errors.NewStatementParseError("csv", err)
	}

	// Store original statement
	var location string
	if s.statementStorage != nil {
		storedLocation, storedHash, err := s.statementStorage.StoreStatement(ctx, stmt.ID, data)
		if err != nil {
			result.Error = fmt.Sprintf("failed to store statement: %v", err)
			return result, fmt.Errorf("failed to store statement: %w", err)
		}
		location = storedLocation
		if storedHash != "" {
			stmt.StatementHash = storedHash
		}
	}

	// Populate statement metadata
	stmt.TenantID = tenantID
	stmt.BankAccountID = bankAccountID
	stmt.SourceType = "csv"
	stmt.Source = "manual_upload"
	stmt.OriginalFileName = filename
	stmt.StatementLocation = location
	stmt.StatementHash = hashStr
	stmt.StatementHashAlgo = "SHA-256"
	stmt.Status = models.StatementStatusCompleted
	stmt.TransactionCount = len(transactions)
	stmt.ProcessedAt = &now
	stmt.IngestedBy = actorID
	stmt.CreatedAt = now
	stmt.UpdatedAt = now

	// Validate statement period
	if err := stmt.ValidatePeriod(); err != nil {
		result.Error = fmt.Sprintf("invalid statement period: %v", err)
		return result, err
	}

	// Store statement
	if s.statementRepo != nil {
		if err := s.statementRepo.Create(ctx, stmt); err != nil {
			result.Error = fmt.Sprintf("failed to store statement: %v", err)
			return result, fmt.Errorf("failed to store statement: %w", err)
		}
	}

	// Normalize and store transactions
	for _, tx := range transactions {
		tx.TenantID = tenantID
		tx.StatementID = stmt.ID
		tx.BankAccountID = bankAccountID
		tx.CreatedAt = now
		tx.UpdatedAt = now

		if s.transactionRepo != nil {
			if err := s.transactionRepo.Create(ctx, tx); err != nil {
				result.Error = fmt.Sprintf("failed to store transaction: %v", err)
				return result, fmt.Errorf("failed to store transaction: %w", err)
			}
		}
	}

	result.Success = true
	result.StatementID = stmt.ID
	result.TransactionCount = len(transactions)

	// Log audit event
	if s.auditLogger != nil {
		_ = s.auditLogger.Log(ctx, &models.AuditLog{
			ActorID:    actorID,
			TenantID:   tenantID,
			Action:     models.AuditActionBankStatementIngested,
			TargetType: "bank_statement",
			TargetID:   stmt.ID,
			Success:    true,
			Details: map[string]interface{}{
				"source":           "manual_upload",
				"source_type":      "csv",
				"transaction_count": len(transactions),
				"start_date":       stmt.StartDate.UTC().Format(time.RFC3339),
				"end_date":         stmt.EndDate.UTC().Format(time.RFC3339),
				"hash":             stmt.StatementHash,
			},
		})
	}

	return result, nil
}

// CAMT053Document represents a parsed CAMT.053 ISO 20022 document.
type CAMT053Document struct {
	XMLName    xml.Name          `xml:"Document"`
	Namespace  string            `xml:"xmlns,attr"`
	CstmCdtTrfNtfctn *CAML053Stmt `xml:"BkToCstmrStmt"`
}

type CAML053Stmt struct {
	GrpHdr    *CAMLGroupHeader     `xml:"GrpHdr"`
	Stmt      []CAMLStatement       `xml:"Stmt"`
}

type CAMLGroupHeader struct {
	MsgID    string `xml:"MsgId"`
	CreDtTm  string `xml:"CreDtTm"`
	MsgNm    string `xml:"MsgNm"`
}

type CAMLStatement struct {
	ID        string           `xml:"Id"`
	ElctrncSeqNb string         `xml:"ElctrncSeqNb"`
	CreDtTm   string           `xml:"CreDtTm"`
	Acct      *CAMLEntry        `xml:"Acct"`
	Bal       []CAMLBalance     `xml:"Bal"`
	Txs       *CAMLTransactions `xml:"Entry"`
}

type CAMLEntry struct {
	ID        string `xml:"Id"`
	IBAN      string `xml:"Id>IBAN"`
	Ccy       string `xml:"Ccy"`
	Nm        string `xml:"Nm"`
	Ownr      *CAMLParty `xml:"Ownr"`
	Svcr      *CAMLParty `xml:"Svcr"`
}

type CAMLParty struct {
	Nm string `xml:"Nm"`
	PstlAdr *CAMLPostalAddress `xml:"PstlAdr"`
}

type CAMLPostalAddress struct {
	Ctry string `xml:"Ctry"`
}

type CAMLBalance struct {
	Tp        *CAMLBalanceType1Code `xml:"Tp"`
	Amt       *CAMLAmt              `xml:"Amt"`
	CdtDbtInd string                `xml:"CdtDbtInd"`
	Dt        *CAMLDate             `xml:"Dt"`
}

type CAMLBalanceType1Code struct {
	CdOrPrtry *CAMLBalanceTypeChoice `xml:"CdOrPrtry"`
}

type CAMLBalanceTypeChoice struct {
	Cd string `xml:"Cd"`
}

type CAMLAmt struct {
	Value float64 `xml:",chardata"`
	Ccy   string  `xml:"currency,attr"`
}

type CAMLDate struct {
	Dt string `xml:"Dt"`
}

type CAMLTransactions struct {
	Entry []CAMLNtry `xml:"Ntry"`
}

type CAMLNtry struct {
	Amt       *CAMLAmt       `xml:"Amt"`
	CdtDbtInd string         `xml:"CdtDbtInd"`
	Sts       string         `xml:"Sts"`
	BookDt    *CAMLDate      `xml:"BookDt"`
	ValDt     *CAMLDate      `xml:"ValDt"`
	TxDtls    *CAMLTxDetails `xml:"NtryDtls"`
}

type CAMLTxDetails struct {
	TxDtls []CAMLTxDetail `xml:"TxDtls"`
}

type CAMLTxDetail struct {
	Refs   *CAMLReferences   `xml:"Refs"`
	AmtDtls *CAMLAmountDetails `xml:"AmtDtls"`
	RltdPties *CAMLRelatedParties `xml:"RltdPties"`
	RmtInf  *CAMLRemittanceInfo `xml:"RmtInf"`
}

type CAMLReferences struct {
	AcctSvcrRef string `xml:"AcctSvcrRef"`
	PmtRef      string `xml:"PmtRef"`
	EndToEndId   string `xml:"EndToEndId"`
	MndtId      string `xml:"MndtId"`
	TxId        string `xml:"TxId"`
}

type CAMLAmountDetails struct {
	TxAmt *CAMLAmt `xml:"TxAmt"`
}

type CAMLRelatedParties struct {
	Dbtr *CAMLParty `xml:"Dbtr"`
	DbtrAcct *CAMLAccount `xml:"DbtrAcct"`
	Cdtr *CAMLParty `xml:"Cdtr"`
	CdtrAcct *CAMLAccount `xml:"CdtrAcct"`
}

type CAMLAccount struct {
	ID *CAMLAccountID `xml:"Id"`
}

type CAMLAccountID struct {
	IBAN string `xml:"IBAN"`
	Othr *CAMLOtherIdentification `xml:"Othr"`
}

type CAMLOtherIdentification struct {
	Id string `xml:"Id"`
}

type CAMLRemittanceInfo struct {
	Ustrd string `xml:"Ustrd"`
}

// parseCAMT053 parses a CAMT.053 format statement and normalizes transactions.
func (s *StatementIngestionService) parseCAMT053(data []byte) (*models.BankStatement, []*models.BankTransaction, error) {
	var doc CAMT053Document
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, nil, fmt.Errorf("failed to parse CAMT.053 XML: %w", err)
	}

	if doc.CstmCdtTrfNtfctn == nil || len(doc.CstmCdtTrfNtfctn.Stmt) == 0 {
		return nil, nil, fmt.Errorf("no statement found in CAMT.053 document")
	}

	camtStmt := doc.CstmCdtTrfNtfctn.Stmt[0]

	// Parse statement dates
	statementDate, err := parseISODateTime(camtStmt.CreDtTm)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid statement date: %w", err)
	}

	// Extract account details
	var iban, currency string
	if camtStmt.Acct != nil {
		iban = camtStmt.Acct.IBAN
		currency = camtStmt.Acct.Ccy
	}

	// Parse balances
	var openingBalance, closingBalance float64
	for _, bal := range camtStmt.Bal {
		if bal.Tp != nil && bal.Tp.CdOrPrtry != nil && bal.Tp.CdOrPrtry.Cd == "OPBD" {
			openingBalance = bal.Amt.Value
			if bal.CdtDbtInd == "DBIT" {
				openingBalance = -openingBalance
			}
		}
		if bal.Tp != nil && bal.Tp.CdOrPrtry != nil && bal.Tp.CdOrPrtry.Cd == "CLBD" {
			closingBalance = bal.Amt.Value
			if bal.CdtDbtInd == "DBIT" {
				closingBalance = -closingBalance
			}
		}
	}

	// Create statement
	stmt := &models.BankStatement{
		ID:             generateStatementID(),
		StatementDate:  statementDate,
		OpeningBalance: openingBalance,
		ClosingBalance: closingBalance,
		Currency:       currency,
	}

	// Parse transactions
	transactions := make([]*models.BankTransaction, 0)
	var startDate, endDate time.Time

	for _, entry := range camtStmt.Txs.Entry {
		tx := s.parseCAMLEntry(entry, iban, currency)
		if tx != nil {
			transactions = append(transactions, tx)

			// Track date range
			if startDate.IsZero() || tx.BookingDate.Before(startDate) {
				startDate = tx.BookingDate
			}
			if endDate.IsZero() || tx.BookingDate.After(endDate) {
				endDate = tx.BookingDate
			}
		}
	}

	if len(transactions) == 0 {
		return nil, nil, &errors.ErrStatementEmpty
	}

	stmt.StartDate = startDate
	stmt.EndDate = endDate

	return stmt, transactions, nil
}

// parseCAMLEntry parses a CAMT entry into a normalized transaction.
func (s *StatementIngestionService) parseCAMLEntry(entry CAMLNtry, accountIBAN, currency string) *models.BankTransaction {
	if entry.Amt == nil {
		return nil
	}

	// Determine direction and amount
	direction := "credit"
	amount := entry.Amt.Value
	if entry.CdtDbtInd == "DBIT" {
		direction = "debit"
		amount = -amount
	}

	// Parse booking date
	bookingDate := time.Now()
	if entry.BookDt != nil && entry.BookDt.Dt != "" {
		if dt, err := time.Parse("2006-01-02", entry.BookDt.Dt); err == nil {
			bookingDate = dt
		}
	}

	// Parse value date
	valueDate := bookingDate
	if entry.ValDt != nil && entry.ValDt.Dt != "" {
		if dt, err := time.Parse("2006-01-02", entry.ValDt.Dt); err == nil {
			valueDate = dt
		}
	}

	tx := &models.BankTransaction{
		ID:              generateTransactionID(),
		BookingDate:     bookingDate,
		ValueDate:       valueDate,
		Amount:          amount,
		AmountCurrency:  currency,
		Direction:       direction,
		TransactionID:   entry.Sts,
	}

	// Parse transaction details
	if entry.TxDtls != nil {
		for _, txDtls := range entry.TxDtls.TxDtls {
			// Extract references
			if tx.Refs == nil && txDtls.Refs != nil {
				refs := txDtls.Refs
				tx.EntryReference = refs.AcctSvcrRef
				tx.PaymentReference = refs.PmtRef
				tx.EndToEndID = refs.EndToEndId
				tx.MandateID = refs.MndtId
				tx.TransactionID = refs.TxId
			}

			// Extract counterparty info
			if txDtls.RltdPties != nil {
				if direction == "credit" {
					// Incoming payment - debtor is the payer
					if txDtls.RltdPties.Dbtr != nil {
						tx.DebtorName = txDtls.RltdPties.Dbtr.Nm
					}
					if txDtls.RltdPties.DbtrAcct != nil && txDtls.RltdPties.DbtrAcct.ID != nil {
						if txDtls.RltdPties.DbtrAcct.ID.IBAN != "" {
							tx.DebtorAccount = maskIBAN(txDtls.RltdPties.DbtrAcct.ID.IBAN)
						} else if txDtls.RltdPties.DbtrAcct.ID.Othr != nil {
							tx.DebtorAccount = txDtls.RltdPties.DbtrAcct.ID.Othr.Id
						}
					}
				} else {
					// Outgoing payment - creditor is the payee
					if txDtls.RltdPties.Cdtr != nil {
						tx.CreditorName = txDtls.RltdPties.Cdtr.Nm
					}
					if txDtls.RltdPties.CdtrAcct != nil && txDtls.RltdPties.CdtrAcct.ID != nil {
						if txDtls.RltdPties.CdtrAcct.ID.IBAN != "" {
							tx.CreditorAccount = maskIBAN(txDtls.RltdPties.CdtrAcct.ID.IBAN)
						} else if txDtls.RltdPties.CdtrAcct.ID.Othr != nil {
							tx.CreditorAccount = txDtls.RltdPties.CdtrAcct.ID.Othr.Id
						}
					}
				}
			}

			// Extract remittance info (description)
			if tx.Description == "" && txDtls.RmtInf != nil && txDtls.RmtInf.Ustrd != "" {
				tx.Description = txDtls.RmtInf.Ustrd
			}

			// Only process first details entry
			break
		}
	}

	// Set description from reference if not available
	if tx.Description == "" {
		tx.Description = tx.PaymentReference
	}

	return tx
}

// parseCSV parses a CSV format statement and normalizes transactions.
// It infers the format from column headers.
func (s *StatementIngestionService) parseCSV(data []byte, filename string) (*models.BankStatement, []*models.BankTransaction, error) {
	reader := csv.NewReader(strings.NewReader(string(data)))
	records, err := reader.ReadAll()
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(records) < 2 {
		return nil, nil, fmt.Errorf("CSV must contain header and at least one data row")
	}

	// Detect format from headers
	headers := records[0]
	format := detectCSVFormat(headers)

	// Parse transactions
	transactions := make([]*models.BankTransaction, 0, len(records)-1)
	var startDate, endDate time.Time
	var openingBalance, closingBalance float64
	currency := "EUR" // Default

	for i, record := range records[1:] {
		tx, err := s.parseCSVRow(record, format, i)
		if err != nil {
			continue // Skip invalid rows
		}
		if tx != nil {
			transactions = append(transactions, tx)

			// Track date range
			if startDate.IsZero() || tx.BookingDate.Before(startDate) {
				startDate = tx.BookingDate
			}
			if endDate.IsZero() || tx.BookingDate.After(endDate) {
				endDate = tx.BookingDate
			}

			// Track balance (last row has closing balance)
			closingBalance += tx.Amount
		}
	}

	if len(transactions) == 0 {
		return nil, nil, &errors.ErrStatementEmpty
	}

	stmt := &models.BankStatement{
		ID:             generateStatementID(),
		StartDate:      startDate,
		EndDate:        endDate,
		StatementDate:  endDate,
		OpeningBalance: openingBalance,
		ClosingBalance: closingBalance,
		Currency:       currency,
	}

	return stmt, transactions, nil
}

// CSVFormat defines the column mapping for a CSV format.
type CSVFormat struct {
	// Date columns
	BookingDate    int
	ValueDate      int
	TransactionDate int

	// Amount columns
	Amount         int
	DebitAmount    int
	CreditAmount   int
	Currency       int

	// Reference columns
	Reference      int
	PaymentRef     int
	TransactionID  int
	EndToEndID     int

	// Counterparty columns
	CreditorName   int
	CreditorAccount int
	DebtorName     int
	DebtorAccount  int

	// Description columns
	Description    int
	PaymentPurpose int

	// Balance columns
	OpeningBalance int
	ClosingBalance int
}

// detectCSVFormat detects the CSV format from headers.
func detectCSVFormat(headers []string) CSVFormat {
	format := CSVFormat{}
	for i, header := range headers {
		h := strings.ToLower(strings.TrimSpace(header))
		switch {
		case h == "booking_date" || h == "date" || h == "datum":
			format.BookingDate = i
		case h == "value_date" || h == "valuta":
			format.ValueDate = i
		case h == "amount" || h == "betrag" || h == "iznos":
			format.Amount = i
		case h == "debit" || h == "debit_amount":
			format.DebitAmount = i
		case h == "credit" || h == "credit_amount":
			format.CreditAmount = i
		case h == "currency" || h == "ccy":
			format.Currency = i
		case h == "reference" || h == "ref" || h == "referenca":
			format.Reference = i
		case h == "payment_reference" || h == "payment_ref":
			format.PaymentRef = i
		case h == "transaction_id" || h == "txn_id":
			format.TransactionID = i
		case h == "end_to_end_id" || h == "e2e_id":
			format.EndToEndID = i
		case h == "creditor_name" || h == "beneficiary":
			format.CreditorName = i
		case h == "creditor_account" || h == "beneficiary_account":
			format.CreditorAccount = i
		case h == "debtor_name" || h == "payer":
			format.DebtorName = i
		case h == "debtor_account" || h == "payer_account":
			format.DebtorAccount = i
		case h == "description" || h == "desc" || h == "opis":
			format.Description = i
		case h == "payment_purpose":
			format.PaymentPurpose = i
		}
	}
	return format
}

// parseCSVRow parses a CSV row into a normalized transaction.
func (s *StatementIngestionService) parseCSVRow(record []string, format CSVFormat, index int) (*models.BankTransaction, error) {
	if len(record) == 0 {
		return nil, nil
	}

	tx := &models.BankTransaction{
		ID: generateTransactionID(),
	}

	// Parse dates
	if format.BookingDate > 0 && format.BookingDate < len(record) {
		if dt, err := parseCSVDate(record[format.BookingDate]); err == nil {
			tx.BookingDate = dt
			tx.ValueDate = dt
		}
	}
	if format.ValueDate > 0 && format.ValueDate < len(record) {
		if dt, err := parseCSVDate(record[format.ValueDate]); err == nil {
			tx.ValueDate = dt
		}
	}

	// Parse amount
	var amount float64
	var currency string

	if format.Amount > 0 && format.Amount < len(record) {
		if amt, err := parseCSVAmount(record[format.Amount]); err == nil {
			amount = amt
		}
	} else if format.DebitAmount > 0 && format.DebitAmount < len(record) && record[format.DebitAmount] != "" {
		if amt, err := parseCSVAmount(record[format.DebitAmount]); err == nil {
			amount = -amt
		}
	} else if format.CreditAmount > 0 && format.CreditAmount < len(record) && record[format.CreditAmount] != "" {
		if amt, err := parseCSVAmount(record[format.CreditAmount]); err == nil {
			amount = amt
		}
	}

	if format.Currency > 0 && format.Currency < len(record) {
		currency = strings.TrimSpace(record[format.Currency])
	}
	if currency == "" {
		currency = "EUR"
	}

	tx.Amount = amount
	tx.AmountCurrency = currency
	tx.Direction = "debit"
	if amount > 0 {
		tx.Direction = "credit"
	}

	// Parse references
	if format.Reference > 0 && format.Reference < len(record) {
		tx.EntryReference = strings.TrimSpace(record[format.Reference])
	}
	if format.PaymentRef > 0 && format.PaymentRef < len(record) {
		tx.PaymentReference = strings.TrimSpace(record[format.PaymentRef])
	}
	if format.TransactionID > 0 && format.TransactionID < len(record) {
		tx.TransactionID = strings.TrimSpace(record[format.TransactionID])
	}
	if format.EndToEndID > 0 && format.EndToEndID < len(record) {
		tx.EndToEndID = strings.TrimSpace(record[format.EndToEndID])
	}

	// Parse counterparty info
	if tx.Direction == "credit" {
		if format.DebtorName > 0 && format.DebtorName < len(record) {
			tx.DebtorName = strings.TrimSpace(record[format.DebtorName])
		}
		if format.DebtorAccount > 0 && format.DebtorAccount < len(record) {
			tx.DebtorAccount = maskIBAN(strings.TrimSpace(record[format.DebtorAccount]))
		}
	} else {
		if format.CreditorName > 0 && format.CreditorName < len(record) {
			tx.CreditorName = strings.TrimSpace(record[format.CreditorName])
		}
		if format.CreditorAccount > 0 && format.CreditorAccount < len(record) {
			tx.CreditorAccount = maskIBAN(strings.TrimSpace(record[format.CreditorAccount]))
		}
	}

	// Parse description
	if format.Description > 0 && format.Description < len(record) {
		tx.Description = strings.TrimSpace(record[format.Description])
	}
	if format.PaymentPurpose > 0 && format.PaymentPurpose < len(record) {
		purpose := strings.TrimSpace(record[format.PaymentPurpose])
		if purpose != "" {
			if tx.Description != "" {
				tx.PaymentPurpose = purpose
			} else {
				tx.Description = purpose
			}
		}
	}

	// Validate required fields
	if tx.BookingDate.IsZero() {
		return nil, fmt.Errorf("missing booking date")
	}

	return tx, nil
}

// parseISODateTime parses an ISO 8601 datetime string.
func parseISODateTime(s string) (time.Time, error) {
	// Try various formats
	formats := []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02T15:04:05",
		"2006-01-02T15:04:05Z",
		"2006-01-02",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid datetime format: %s", s)
}

// parseCSVDate parses a date from CSV format.
func parseCSVDate(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, fmt.Errorf("empty date")
	}

	// Try various formats
	formats := []string{
		"2006-01-02",
		"02.01.2006",
		"02/01/2006",
		"01/02/2006", // US format
		"20060102",
	}
	for _, f := range formats {
		if t, err := time.Parse(f, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid date format: %s", s)
}

// parseCSVAmount parses an amount from CSV format.
func parseCSVAmount(s string) (float64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty amount")
	}

	// Remove common formatting
	s = strings.ReplaceAll(s, ",", ".")
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "'", "")

	// Parse as float
	var amount float64
	_, err := fmt.Sscanf(s, "%f", &amount)
	return amount, err
}

// maskIBAN masks an IBAN for privacy, showing first 4 and last 4 characters.
func maskIBAN(iban string) string {
	iban = strings.ReplaceAll(iban, " ", "")
	if len(iban) <= 8 {
		return iban
	}
	return iban[:4] + "****" + iban[len(iban)-4:]
}

func (s *StatementIngestionService) nowUTC() time.Time {
	if s.now == nil {
		return time.Now().UTC()
	}
	return s.now().UTC()
}

func generateStatementID() string {
	return fmt.Sprintf("stmt_%d", time.Now().UnixNano())
}

func generateTransactionID() string {
	return fmt.Sprintf("txn_%d", time.Now().UnixNano())
}

// Statement status constants
const (
	StatementStatusPending    = "pending"
	StatementStatusProcessing = "processing"
	StatementStatusCompleted  = "completed"
	StatementStatusFailed     = "failed"
)
