package service

import (
	"context"
	"testing"
	"time"

	"fisky/src/internal/models"
	"fisky/src/internal/repo"
)

// mockStatementStorage is a mock implementation of StatementStorage.
type mockStatementStorage struct {
	storeFunc  func(ctx context.Context, statementID string, data []byte) (location string, hash string, err error)
	getFunc    func(ctx context.Context, location string) ([]byte, error)
}

func (m *mockStatementStorage) StoreStatement(ctx context.Context, statementID string, data []byte) (string, string, error) {
	if m.storeFunc != nil {
		return m.storeFunc(ctx, statementID, data)
	}
	return "storage://" + statementID, "", nil
}

func (m *mockStatementStorage) GetStatement(ctx context.Context, location string) ([]byte, error) {
	if m.getFunc != nil {
		return m.getFunc(ctx, location)
	}
	return nil, nil
}

// mockBankStatementRepository is a mock implementation of BankStatementRepository.
type mockBankStatementRepository struct {
	createFunc  func(ctx context.Context, statement *models.BankStatement) error
	getByHashFunc func(ctx context.Context, tenantID string, hash string) (*models.BankStatement, error)
}

func (m *mockBankStatementRepository) Create(ctx context.Context, statement *models.BankStatement) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, statement)
	}
	return nil
}

func (m *mockBankStatementRepository) GetByID(ctx context.Context, tenantID, statementID string) (*models.BankStatement, error) {
	return nil, nil
}

func (m *mockBankStatementRepository) GetByHash(ctx context.Context, tenantID, hash string) (*models.BankStatement, error) {
	if m.getByHashFunc != nil {
		return m.getByHashFunc(ctx, tenantID, hash)
	}
	return nil, nil
}

func (m *mockBankStatementRepository) Update(ctx context.Context, statement *models.BankStatement) error {
	return nil
}

func (m *mockBankStatementRepository) Delete(ctx context.Context, tenantID, statementID string) error {
	return nil
}

func (m *mockBankStatementRepository) List(ctx context.Context, tenantID string, filter repo.BankStatementFilter) ([]*models.BankStatement, error) {
	return nil, nil
}

func (m *mockBankStatementRepository) Count(ctx context.Context, tenantID string, filter repo.BankStatementFilter) (int64, error) {
	return 0, nil
}

func (m *mockBankStatementRepository) GetPendingProcessing(ctx context.Context, tenantID string) ([]*models.BankStatement, error) {
	return nil, nil
}

// mockBankTransactionRepository is a mock implementation of BankTransactionRepository.
type mockBankTransactionRepository struct {
	createFunc func(ctx context.Context, transaction *models.BankTransaction) error
}

func (m *mockBankTransactionRepository) Create(ctx context.Context, transaction *models.BankTransaction) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, transaction)
	}
	return nil
}

func (m *mockBankTransactionRepository) CreateBatch(ctx context.Context, transactions []*models.BankTransaction) error {
	return nil
}

func (m *mockBankTransactionRepository) GetByID(ctx context.Context, tenantID, transactionID string) (*models.BankTransaction, error) {
	return nil, nil
}

func (m *mockBankTransactionRepository) GetByStatementID(ctx context.Context, tenantID, statementID string) ([]*models.BankTransaction, error) {
	return nil, nil
}

func (m *mockBankTransactionRepository) Update(ctx context.Context, transaction *models.BankTransaction) error {
	return nil
}

func (m *mockBankTransactionRepository) Delete(ctx context.Context, tenantID, transactionID string) error {
	return nil
}

func (m *mockBankTransactionRepository) List(ctx context.Context, tenantID string, filter repo.BankTransactionFilter) ([]*models.BankTransaction, error) {
	return nil, nil
}

func (m *mockBankTransactionRepository) Count(ctx context.Context, tenantID string, filter repo.BankTransactionFilter) (int64, error) {
	return 0, nil
}

func (m *mockBankTransactionRepository) GetUnmatched(ctx context.Context, tenantID string, bankAccountID string, limit int) ([]*models.BankTransaction, error) {
	return nil, nil
}

func (m *mockBankTransactionRepository) UpdateMatch(ctx context.Context, tenantID, transactionID, invoiceID string, confidence string) error {
	return nil
}

func TestStatementIngestionService_IngestCSV(t *testing.T) {
	tests := []struct {
		name           string
		csvData        string
		filename       string
		wantSuccess    bool
		wantTxnCount   int
		wantErr        bool
		duplicateHash  string
	}{
		{
			name: "valid CSV with standard columns",
			csvData: `booking_date,amount,reference,description,debtor_name,creditor_name
2026-01-15,1000.00,REF-001,Payment for invoice INV-001,Company ABC,
2026-01-16,-50.00,REF-002,Office Supplies,Office Depot Inc`,
			filename:     "statement.csv",
			wantSuccess:  true,
			wantTxnCount: 2,
		},
		{
			name: "valid CSV with debit/credit columns",
			csvData: `date,debit,credit,description,payer
2026-01-15,,1000.00,Invoice payment,Company ABC
2026-01-16,50.00,,Office supply purchase,`,
			filename:     "statement.csv",
			wantSuccess:  true,
			wantTxnCount: 2,
		},
		{
			name: "empty CSV returns error",
			csvData: `date,amount,description`,
			filename:    "empty.csv",
			wantSuccess: false,
			wantErr:     true,
		},
		{
			name: "duplicate statement detection",
			csvData: `booking_date,amount,reference
2026-01-15,1000.00,REF-001`,
			filename:      "statement.csv",
			wantSuccess:   true,
			wantTxnCount:  1,
			duplicateHash: "test-hash-123",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()

			mockStorage := &mockStatementStorage{}
			mockStmtRepo := &mockBankStatementRepository{}
			mockTxnRepo := &mockBankTransactionRepository{}
			mockAudit := &mockAuditLogger{}

			// Set up duplicate detection
			if tt.duplicateHash != "" {
				mockStmtRepo.getByHashFunc = func(ctx context.Context, tenantID, hash string) (*models.BankStatement, error) {
					return &models.BankStatement{
						ID:        "existing-stmt-123",
						TenantID:  tenantID,
						StatementHash: tt.duplicateHash,
					}, nil
				}
			}

			svc := NewStatementIngestionService(
				nil, // bankAccountRepo not needed for CSV
				mockStmtRepo,
				mockTxnRepo,
				mockStorage,
				mockAudit,
			)

			data := []byte(tt.csvData)
			result, err := svc.IngestCSV(ctx, "tenant-001", "bank-account-001", "user-001", data, tt.filename)

			if tt.wantErr {
				if err == nil {
					t.Errorf("IngestCSV() expected error but got none")
				}
				return
			}

			if err != nil && !tt.wantErr {
				t.Errorf("IngestCSV() unexpected error: %v", err)
				return
			}

			if result.Success != tt.wantSuccess {
				t.Errorf("IngestCSV() Success = %v, want %v", result.Success, tt.wantSuccess)
			}

			if tt.duplicateHash != "" && !result.Duplicate {
				t.Errorf("IngestCSV() expected duplicate detection but got none")
			}

			if result.TransactionCount != tt.wantTxnCount {
				t.Errorf("IngestCSV() TransactionCount = %v, want %v", result.TransactionCount, tt.wantTxnCount)
			}
		})
	}
}

func TestStatementIngestionService_IngestCAMT053(t *testing.T) {
	tests := []struct {
		name         string
		xmlData      string
		wantSuccess  bool
		wantTxnCount int
		wantErr      bool
		invalidXML   bool
	}{
		{
			name: "valid CAMT.053 XML",
			xmlData: `<?xml version="1.0" encoding="UTF-8"?>
<Document xmlns="urn:iso:std:iso:20022:tech:xsd:camt.053.001.02">
	<BkToCstmrStmt>
		<GrpHdr>
			<MsgId>MSG-001</MsgId>
			<CreDtTm>2026-01-15T10:00:00Z</CreDtTm>
		</GrpHdr>
		<Stmt>
			<Id>STMT-001</Id>
			<CreDtTm>2026-01-15T10:00:00Z</CreDtTm>
			<Acct>
				<Id>
					<IBAN>HR1223400991834567890</IBAN>
				</Id>
				<Ccy>EUR</Ccy>
			</Acct>
			<Bal>
				<Tp>
					<CdOrPrtry>
						<Cd>OPBD</Cd>
					</CdOrPrtry>
				</Tp>
				<Amt Ccy="EUR">5000.00</Amt>
				<CdtDbtInd>DBIT</CdtDbtInd>
			</Bal>
			<Bal>
				<Tp>
					<CdOrPrtry>
						<Cd>CLBD</Cd>
					</CdOrPrtry>
				</Tp>
				<Amt Ccy="EUR">6000.00</Amt>
				<CdtDbtInd>DBIT</CdtDbtInd>
			</Bal>
			<Entry>
				<Amt Ccy="EUR">1000.00</Amt>
				<CdtDbtInd>CRDT</CdtDbtInd>
				<Sts>BOOK</Sts>
				<BookDt>
					<Dt>2026-01-15</Dt>
				</BookDt>
				<ValDt>
					<Dt>2026-01-15</Dt>
				</ValDt>
				<NtryDtls>
					<TxDtls>
						<Refs>
							<AcctSvcrRef>TXN-001</AcctSvcrRef>
							<PmtRef>REF-001</PmtRef>
						</Refs>
						<RltdPties>
							<Dbtr>
								<Nm>Company ABC</Nm>
							</Dbtr>
							<DbtrAcct>
								<Id>
									<IBAN>HR1723600001101234567</IBAN>
								</Id>
							</DbtrAcct>
						</RltdPties>
						<RmtInf>
							<Ustrd>Invoice INV-001 payment</Ustrd>
						</RmtInf>
					</TxDtls>
				</NtryDtls>
			</Entry>
		</Stmt>
	</BkToCstmrStmt>
</Document>`,
			wantSuccess:  true,
			wantTxnCount: 1,
		},
		{
			name: "invalid XML structure",
			xmlData: `<?xml version="1.0" encoding="UTF-8"?>
<Invalid></Invalid>`,
			wantSuccess: false,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()

			mockStorage := &mockStatementStorage{}
			mockStmtRepo := &mockBankStatementRepository{}
			mockTxnRepo := &mockBankTransactionRepository{}
			mockAudit := &mockAuditLogger{}

			svc := NewStatementIngestionService(
				nil,
				mockStmtRepo,
				mockTxnRepo,
				mockStorage,
				mockAudit,
			)

			data := []byte(tt.xmlData)
			result, err := svc.IngestCAMT053(ctx, "tenant-001", "bank-account-001", "user-001", data, "statement.xml")

			if tt.wantErr {
				if err == nil {
					t.Errorf("IngestCAMT053() expected error but got none")
				}
				return
			}

			if err != nil && !tt.wantErr {
				t.Errorf("IngestCAMT053() unexpected error: %v", err)
				return
			}

			if result.Success != tt.wantSuccess {
				t.Errorf("IngestCAMT053() Success = %v, want %v", result.Success, tt.wantSuccess)
			}

			if result.TransactionCount != tt.wantTxnCount {
				t.Errorf("IngestCAMT053() TransactionCount = %v, want %v", result.TransactionCount, tt.wantTxnCount)
			}
		})
	}
}

func TestParseCSVDate(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:  "ISO format",
			input: "2026-01-15",
		},
		{
			name:  "European format",
			input: "15.01.2026",
		},
		{
			name:  "US format",
			input: "01/15/2026",
		},
		{
			name:    "invalid format",
			input:   "invalid",
			wantErr: true,
		},
		{
			name:    "empty string",
			input:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseCSVDate(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseCSVDate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestParseCSVAmount(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    float64
		wantErr bool
	}{
		{
			name:  "simple decimal",
			input: "100.50",
			want:  100.50,
		},
		{
			name:  "comma as decimal separator",
			input: "100,50",
			want:  100.50,
		},
		{
			name:  "with thousand separator space",
			input: "1 000.50",
			want:  1000.50,
		},
		{
			name:  "with thousand separator apostrophe",
			input: "1'000.50",
			want:  1000.50,
		},
		{
			name:  "negative amount",
			input: "-50.25",
			want:  -50.25,
		},
		{
			name:    "invalid amount",
			input:   "invalid",
			wantErr: true,
		},
		{
			name:    "empty string",
			input:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseCSVAmount(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseCSVAmount() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("parseCSVAmount() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMaskIBAN(t *testing.T) {
	tests := []struct {
		name string
		iban string
		want string
	}{
		{
			name: "full IBAN",
			iban: "HR1223400991834567890",
			want: "HR12****7890",
		},
		{
			name: "IBAN with spaces",
			iban: "HR12 2340 0991 8345 6789 0",
			want: "HR12****7890",
		},
		{
			name: "short IBAN (<= 8 chars)",
			iban: "HR123456",
			want: "HR123456",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maskIBAN(tt.iban); got != tt.want {
				t.Errorf("maskIBAN() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBankTransaction_IsCredit(t *testing.T) {
	tests := []struct {
		name     string
		amount   float64
		direction string
		want     bool
	}{
		{"positive amount", 100.0, "", true},
		{"negative amount", -50.0, "", false},
		{"zero amount", 0, "", false},
		{"explicit credit direction", -50.0, "credit", true},
		{"explicit debit direction", 100.0, "debit", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := &models.BankTransaction{
				Amount:    tt.amount,
				Direction: tt.direction,
			}
			if got := tr.IsCredit(); got != tt.want {
				t.Errorf("BankTransaction.IsCredit() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBankTransaction_GetAmount(t *testing.T) {
	tests := []struct {
		name   string
		amount float64
		want   float64
	}{
		{"positive amount", 100.50, 100.50},
		{"negative amount", -50.25, 50.25},
		{"zero amount", 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := &models.BankTransaction{Amount: tt.amount}
			if got := tr.GetAmount(); got != tt.want {
				t.Errorf("BankTransaction.GetAmount() = %v, want %v", got, tt.want)
			}
		})
	}
}
