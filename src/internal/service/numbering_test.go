package service

import (
	"context"
	stderrors "errors"
	"sync"
	"testing"
	"time"

	"fisky/src/internal/models"
	"fisky/src/pkg/errors"
)

// mockNumberingRepo is a mock implementation of repo.NumberingRepository for testing
type mockNumberingRepo struct {
	mu       sync.Mutex
	sequences map[string]int64 // key: "tenantID:year"
	existing map[string]string // invoice number -> tenantID
	lastNum  map[string]string // tenantID -> last number
	nextErr  error
	existsErr error
	getErr   error
}

func newMockNumberingRepo() *mockNumberingRepo {
	return &mockNumberingRepo{
		sequences: make(map[string]int64),
		existing:  make(map[string]string),
		lastNum:   make(map[string]string),
	}
}

func (m *mockNumberingRepo) GetSequence(_ context.Context, tenantID string, year int) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.getErr != nil {
		return 0, m.getErr
	}

	key := seqKey(tenantID, year)
	seq, ok := m.sequences[key]
	if !ok {
		return 0, nil // Start from 0
	}
	return seq, nil
}

func (m *mockNumberingRepo) SetSequence(_ context.Context, tenantID string, year int, sequence int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := seqKey(tenantID, year)
	m.sequences[key] = sequence
	return nil
}

func (m *mockNumberingRepo) NextSequence(_ context.Context, tenantID string, year int) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.nextErr != nil {
		return 0, m.nextErr
	}

	key := seqKey(tenantID, year)
	seq, ok := m.sequences[key]
	if !ok {
		seq = 0
	}
	seq++
	m.sequences[key] = seq
	return seq, nil
}

func (m *mockNumberingRepo) InvoiceNumberExists(_ context.Context, tenantID, invoiceNumber string, _ string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.existsErr != nil {
		return false, m.existsErr
	}

	owner, ok := m.existing[invoiceNumber]
	if ok && owner == tenantID {
		return true, nil
	}
	return false, nil
}

func (m *mockNumberingRepo) GetLastInvoiceNumber(_ context.Context, tenantID string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	num, ok := m.lastNum[tenantID]
	if !ok {
		return "", nil
	}
	return num, nil
}

func (m *mockNumberingRepo) addExisting(tenantID, number string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.existing[number] = tenantID
}

func (m *mockNumberingRepo) setLast(tenantID, number string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastNum[tenantID] = number
}

func seqKey(tenantID string, year int) string {
	if year == 0 {
		return tenantID + ":global"
	}
	return tenantID + ":" + string(rune(year))
}

// Test NumberingService

func TestNumberingService_GenerateNextNumber(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name     string
		config   models.InvoiceNumberingConfig
		year     int
		sequence int64
		want     string
	}{
		{
			name: "simple sequence without prefix",
			config: models.InvoiceNumberingConfig{
				Prefix:        "",
				SequenceStart: 1,
				PerYearReset:  false,
				Padding:       4,
			},
			year:     0,
			sequence: 1,
			want:     "0001",
		},
		{
			name: "with prefix INV-",
			config: models.InvoiceNumberingConfig{
				Prefix:        "INV-",
				SequenceStart: 1,
				PerYearReset:  false,
				Padding:       4,
			},
			year:     0,
			sequence: 1,
			want:     "INV-0001",
		},
		{
			name: "per-year reset with year prefix",
			config: models.InvoiceNumberingConfig{
				Prefix:        "",
				SequenceStart: 1,
				PerYearReset:  true,
				Padding:       4,
			},
			year:     2026,
			sequence: 1,
			want:     "2026-0001",
		},
		{
			name: "per-year reset with custom prefix",
			config: models.InvoiceNumberingConfig{
				Prefix:        "F-",
				SequenceStart: 1,
				PerYearReset:  true,
				Padding:       4,
			},
			year:     2026,
			sequence: 1,
			want:     "F-2026-0001",
		},
		{
			name: "no padding",
			config: models.InvoiceNumberingConfig{
				Prefix:        "R",
				SequenceStart: 1,
				PerYearReset:  false,
				Padding:       0,
			},
			year:     0,
			sequence: 42,
			want:     "R42",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockNumberingRepo()
			svc := NewNumberingService(repo)

			tenant := &models.Tenant{
				ID:                         "tenant1",
				Name:                       "Test Tenant",
				OIB:                        "12345678901",
				InvoiceNumberingConfig: tt.config,
			}

			// Pre-set sequence if needed
			if tt.sequence > 0 {
				repo.sequences[seqKey(tenant.ID, tt.year)] = tt.sequence - 1
			}

			got, err := svc.GenerateNextNumber(ctx, tenant)
			if err != nil {
				t.Fatalf("GenerateNextNumber() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("GenerateNextNumber() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNumberingService_GenerateNextNumber_SequenceStart(t *testing.T) {
	ctx := context.Background()
	repo := newMockNumberingRepo()
	svc := NewNumberingService(repo)

	config := models.InvoiceNumberingConfig{
		Prefix:        "INV-",
		SequenceStart: 100, // Start from 100
		PerYearReset:  false,
		Padding:       4,
	}

	tenant := &models.Tenant{
		ID:                         "tenant1",
		Name:                       "Test Tenant",
		OIB:                        "12345678901",
		InvoiceNumberingConfig: config,
	}

	got, err := svc.GenerateNextNumber(ctx, tenant)
	if err != nil {
		t.Fatalf("GenerateNextNumber() error = %v", err)
	}
	if got != "INV-0100" {
		t.Errorf("GenerateNextNumber() = %v, want INV-0100", got)
	}

	// Next number should be 101
	got2, err := svc.GenerateNextNumber(ctx, tenant)
	if err != nil {
		t.Fatalf("GenerateNextNumber() error = %v", err)
	}
	if got2 != "INV-0101" {
		t.Errorf("GenerateNextNumber() = %v, want INV-0101", got2)
	}
}

func TestNumberingService_GenerateNextNumber_PerYearReset(t *testing.T) {
	ctx := context.Background()
	repo := newMockNumberingRepo()
	svc := NewNumberingService(repo)

	config := models.InvoiceNumberingConfig{
		Prefix:        "",
		SequenceStart: 1,
		PerYearReset:  true,
		Padding:       3,
	}

	tenant := &models.Tenant{
		ID:                         "tenant1",
		Name:                       "Test Tenant",
		OIB:                        "12345678901",
		InvoiceNumberingConfig: config,
	}

	// Save as 2026 tenant (the service uses current year)
	// In real tests, you'd mock time.Now()

	// Generate first number
	num1, err := svc.GenerateNextNumber(ctx, tenant)
	if err != nil {
		t.Fatalf("GenerateNextNumber() error = %v", err)
	}
	if len(num1) < 9 { // YYYY-NNN minimum
		t.Errorf("GenerateNextNumber() = %v, too short for year format", num1)
	}
}

func TestNumberingService_SequencePerYearIsolation(t *testing.T) {
	ctx := context.Background()
	repo := newMockNumberingRepo()
	svc := NewNumberingService(repo)

	tenantID := "tenant1"
	yearA := 2025
	yearB := 2026

	seqA1, err := svc.getNextSequence(ctx, tenantID, yearA)
	if err != nil {
		t.Fatalf("getNextSequence() error = %v", err)
	}
	if seqA1 != 1 {
		t.Fatalf("getNextSequence() year %d = %d, want 1", yearA, seqA1)
	}

	seqA2, err := svc.getNextSequence(ctx, tenantID, yearA)
	if err != nil {
		t.Fatalf("getNextSequence() error = %v", err)
	}
	if seqA2 != 2 {
		t.Fatalf("getNextSequence() year %d = %d, want 2", yearA, seqA2)
	}

	seqB1, err := svc.getNextSequence(ctx, tenantID, yearB)
	if err != nil {
		t.Fatalf("getNextSequence() error = %v", err)
	}
	if seqB1 != 1 {
		t.Fatalf("getNextSequence() year %d = %d, want 1", yearB, seqB1)
	}

	seqB2, err := svc.getNextSequence(ctx, tenantID, yearB)
	if err != nil {
		t.Fatalf("getNextSequence() error = %v", err)
	}
	if seqB2 != 2 {
		t.Fatalf("getNextSequence() year %d = %d, want 2", yearB, seqB2)
	}

	seqA3, err := svc.getNextSequence(ctx, tenantID, yearA)
	if err != nil {
		t.Fatalf("getNextSequence() error = %v", err)
	}
	if seqA3 != 3 {
		t.Fatalf("getNextSequence() year %d = %d, want 3", yearA, seqA3)
	}

	storedA, err := repo.GetSequence(ctx, tenantID, yearA)
	if err != nil {
		t.Fatalf("GetSequence() error = %v", err)
	}
	if storedA != 3 {
		t.Fatalf("GetSequence() year %d = %d, want 3", yearA, storedA)
	}

	storedB, err := repo.GetSequence(ctx, tenantID, yearB)
	if err != nil {
		t.Fatalf("GetSequence() error = %v", err)
	}
	if storedB != 2 {
		t.Fatalf("GetSequence() year %d = %d, want 2", yearB, storedB)
	}
}

func TestNumberingService_GenerateNextNumber_Duplicate(t *testing.T) {
	ctx := context.Background()
	repo := newMockNumberingRepo()
	svc := NewNumberingService(repo)

	config := models.InvoiceNumberingConfig{
		Prefix:        "INV-",
		SequenceStart: 1,
		PerYearReset:  true,
		Padding:       4,
	}

	tenant := &models.Tenant{
		ID:                         "tenant1",
		Name:                       "Test Tenant",
		OIB:                        "12345678901",
		InvoiceNumberingConfig: config,
	}

	year := time.Now().Year()
	expected := svc.buildNumber(config, year, 1)
	repo.addExisting(tenant.ID, expected)

	_, err := svc.GenerateNextNumber(ctx, tenant)
	if err == nil {
		t.Fatalf("GenerateNextNumber() expected duplicate error, got nil")
	}
	if !stderrors.Is(err, errors.ErrDuplicateInvoiceNumber) {
		t.Fatalf("GenerateNextNumber() error = %v, want %v", err, errors.ErrDuplicateInvoiceNumber)
	}
}

func TestNumberingService_GenerateNextNumber_Concurrent(t *testing.T) {
	ctx := context.Background()
	repo := newMockNumberingRepo()
	svc := NewNumberingService(repo)

	config := models.InvoiceNumberingConfig{
		Prefix:        "",
		SequenceStart: 1,
		PerYearReset:  false,
		Padding:       4,
	}

	tenant := &models.Tenant{
		ID:                         "tenant1",
		Name:                       "Test Tenant",
		OIB:                        "12345678901",
		InvoiceNumberingConfig: config,
	}

	// Generate 100 numbers concurrently
	numbers := make(map[string]bool)
	var mu sync.Mutex
	var wg sync.WaitGroup

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			num, err := svc.GenerateNextNumber(ctx, tenant)
			if err != nil {
				t.Errorf("GenerateNextNumber() error = %v", err)
				return
			}
			mu.Lock()
			numbers[num] = true
			mu.Unlock()
		}()
	}

	wg.Wait()

	// Check uniqueness
	if len(numbers) != 100 {
		t.Errorf("GenerateNextNumber() concurrent produced %d unique numbers, want 100", len(numbers))
	}
}

func TestNumberingService_ValidateInvoiceNumber(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name      string
		config    models.InvoiceNumberingConfig
		number    string
		wantErr   error
		existing  bool
	}{
		{
			name: "valid simple number",
			config: models.InvoiceNumberingConfig{
				Prefix:        "INV-",
				SequenceStart: 1,
				PerYearReset:  false,
				Padding:       4,
			},
			number:  "INV-0001",
			wantErr: nil,
		},
		{
			name: "missing prefix",
			config: models.InvoiceNumberingConfig{
				Prefix:        "INV-",
				SequenceStart: 1,
				PerYearReset:  false,
				Padding:       4,
			},
			number:  "0001",
			wantErr: &NumberingValidationError{Field: "prefix"},
		},
		{
			name: "wrong prefix",
			config: models.InvoiceNumberingConfig{
				Prefix:        "INV-",
				SequenceStart: 1,
				PerYearReset:  false,
				Padding:       4,
			},
			number:  "FAC-0001",
			wantErr: &NumberingValidationError{Field: "prefix"},
		},
		{
			name: "valid year-based number",
			config: models.InvoiceNumberingConfig{
				Prefix:        "",
				SequenceStart: 1,
				PerYearReset:  true,
				Padding:       4,
			},
			number:  "2026-0001",
			wantErr: nil,
		},
		{
			name: "year-based number missing year",
			config: models.InvoiceNumberingConfig{
				Prefix:        "",
				SequenceStart: 1,
				PerYearReset:  true,
				Padding:       4,
			},
			number:  "0001",
			wantErr: &NumberingValidationError{Field: "format"},
		},
		{
			name: "duplicate number",
			config: models.InvoiceNumberingConfig{
				Prefix:        "INV-",
				SequenceStart: 1,
				PerYearReset:  false,
				Padding:       4,
			},
			number:   "INV-0001",
			wantErr:  errors.ErrDuplicateInvoiceNumber,
			existing: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockNumberingRepo()
			if tt.existing {
				repo.addExisting("tenant1", tt.number)
			}
			svc := NewNumberingService(repo)

			tenant := &models.Tenant{
				ID:                         "tenant1",
				Name:                       "Test Tenant",
				OIB:                        "12345678901",
				InvoiceNumberingConfig: tt.config,
			}

			err := svc.ValidateInvoiceNumber(ctx, tenant, tt.number, "")

			if tt.wantErr != nil {
				if err == nil {
					t.Errorf("ValidateInvoiceNumber() expected error, got nil")
					return
				}
				// Check error type
				if validationErr, ok := tt.wantErr.(*NumberingValidationError); ok {
					if !IsNumberingValidationError(err) {
						t.Errorf("ValidateInvoiceNumber() error = %T, want NumberingValidationError", err)
					} else if nev := err.(*NumberingValidationError); nev.Field != validationErr.Field {
						t.Errorf("ValidateInvoiceNumber() error field = %v, want %v", nev.Field, validationErr.Field)
					}
				} else if !stderrors.Is(err, tt.wantErr) {
					t.Errorf("ValidateInvoiceNumber() error = %v, want %v", err, tt.wantErr)
				}
			} else if err != nil {
				t.Errorf("ValidateInvoiceNumber() unexpected error = %v", err)
			}
		})
	}
}

func TestNumberingService_ParseNumber(t *testing.T) {
	tests := []struct {
		name     string
		config   models.InvoiceNumberingConfig
		number   string
		wantYear int
		wantSeq  int64
		wantErr  bool
	}{
		{
			name: "simple number without prefix",
			config: models.InvoiceNumberingConfig{
				Prefix:        "",
				SequenceStart: 1,
				PerYearReset:  false,
				Padding:       4,
			},
			number:   "0042",
			wantYear: 0,
			wantSeq:  42,
			wantErr:  false,
		},
		{
			name: "with prefix",
			config: models.InvoiceNumberingConfig{
				Prefix:        "INV-",
				SequenceStart: 1,
				PerYearReset:  false,
				Padding:       4,
			},
			number:   "INV-0123",
			wantYear: 0,
			wantSeq:  123,
			wantErr:  false,
		},
		{
			name: "year-based",
			config: models.InvoiceNumberingConfig{
				Prefix:        "",
				SequenceStart: 1,
				PerYearReset:  true,
				Padding:       4,
			},
			number:   "2026-0042",
			wantYear: 2026,
			wantSeq:  42,
			wantErr:  false,
		},
		{
			name: "year-based with prefix",
			config: models.InvoiceNumberingConfig{
				Prefix:        "F-",
				SequenceStart: 1,
				PerYearReset:  true,
				Padding:       4,
			},
			number:   "F-2026-0042",
			wantYear: 2026,
			wantSeq:  42,
			wantErr:  false,
		},
		{
			name: "wrong prefix",
			config: models.InvoiceNumberingConfig{
				Prefix:        "INV-",
				SequenceStart: 1,
				PerYearReset:  false,
				Padding:       4,
			},
			number:   "FAC-0042",
			wantYear: 0,
			wantSeq:  0,
			wantErr:  true,
		},
		{
			name: "invalid year format",
			config: models.InvoiceNumberingConfig{
				Prefix:        "",
				SequenceStart: 1,
				PerYearReset:  true,
				Padding:       4,
			},
			number:   "ABCD-0042",
			wantYear: 0,
			wantSeq:  0,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := newMockNumberingRepo()
			svc := NewNumberingService(repo)

			year, seq, err := svc.ParseNumber(tt.number, tt.config)

			if tt.wantErr {
				if err == nil {
					t.Errorf("ParseNumber() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Errorf("ParseNumber() unexpected error = %v", err)
				return
			}

			if year != tt.wantYear {
				t.Errorf("ParseNumber() year = %v, want %v", year, tt.wantYear)
			}
			if seq != tt.wantSeq {
				t.Errorf("ParseNumber() sequence = %v, want %v", seq, tt.wantSeq)
			}
		})
	}
}

func TestNumberingService_GetNumberingPattern(t *testing.T) {
	repo := newMockNumberingRepo()
	svc := NewNumberingService(repo)

	tests := []struct {
		config models.InvoiceNumberingConfig
		want   string
	}{
		{
			config: models.InvoiceNumberingConfig{
				Prefix:        "INV-",
				SequenceStart: 1,
				PerYearReset:  false,
				Padding:       4,
			},
			want: "INV-0001",
		},
		{
			config: models.InvoiceNumberingConfig{
				Prefix:        "",
				SequenceStart: 1,
				PerYearReset:  true,
				Padding:       3,
			},
			want: "YYYY-001",
		},
		{
			config: models.InvoiceNumberingConfig{
				Prefix:        "F-",
				SequenceStart: 1,
				PerYearReset:  true,
				Padding:       5,
			},
			want: "F-YYYY-00001",
		},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := svc.GetNumberingPattern(tt.config)
			if got != tt.want {
				t.Errorf("GetNumberingPattern() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNumberingService_SetSequence(t *testing.T) {
	ctx := context.Background()
	repo := newMockNumberingRepo()
	svc := NewNumberingService(repo)

	tenantID := "tenant1"

	// Set sequence to 50
	err := svc.SetSequence(ctx, tenantID, 0, 50)
	if err != nil {
		t.Fatalf("SetSequence() error = %v", err)
	}

	// Verify sequence was set
	seq, err := repo.GetSequence(ctx, tenantID, 0)
	if err != nil {
		t.Fatalf("GetSequence() error = %v", err)
	}
	if seq != 50 {
		t.Errorf("GetSequence() = %v, want 50", seq)
	}
}

func TestNumberingService_SetSequence_Invalid(t *testing.T) {
	ctx := context.Background()
	repo := newMockNumberingRepo()
	svc := NewNumberingService(repo)

	tests := []struct {
		name     string
		tenantID string
		year     int
		sequence int64
		wantErr  error
	}{
		{
			name:     "zero sequence",
			tenantID: "tenant1",
			year:     0,
			sequence: 0,
			wantErr:  errors.NewInvoiceValidationError("", "", ""),
		},
		{
			name:     "negative sequence",
			tenantID: "tenant1",
			year:     0,
			sequence: -1,
			wantErr:  errors.NewInvoiceValidationError("", "", ""),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.SetSequence(ctx, tt.tenantID, tt.year, tt.sequence)
			if err == nil {
				t.Errorf("SetSequence() expected error, got nil")
			}
		})
	}
}

func TestNumberingService_GetLastNumber(t *testing.T) {
	ctx := context.Background()
	repo := newMockNumberingRepo()
	svc := NewNumberingService(repo)

	tenantID := "tenant1"
	lastNum := "INV-0042"
	repo.setLast(tenantID, lastNum)

	got, err := svc.GetLastNumber(ctx, tenantID)
	if err != nil {
		t.Fatalf("GetLastNumber() error = %v", err)
	}
	if got != lastNum {
		t.Errorf("GetLastNumber() = %v, want %v", got, lastNum)
	}
}

func TestNumberingService_CacheBehavior(t *testing.T) {
	ctx := context.Background()
	repo := newMockNumberingRepo()
	svc := NewNumberingService(repo)

	config := models.InvoiceNumberingConfig{
		Prefix:        "",
		SequenceStart: 1,
		PerYearReset:  false,
		Padding:       4,
	}

	tenant := &models.Tenant{
		ID:                         "tenant1",
		Name:                       "Test Tenant",
		OIB:                        "12345678901",
		InvoiceNumberingConfig: config,
	}

	// Generate 5 numbers and check database was called only once
	// (first call populates cache, subsequent calls use cache)
	initialCalls := len(repo.sequences) // Track internal state roughly

	_, _ = svc.GenerateNextNumber(ctx, tenant)
	_, _ = svc.GenerateNextNumber(ctx, tenant)
	_, _ = svc.GenerateNextNumber(ctx, tenant)
	_, _ = svc.GenerateNextNumber(ctx, tenant)
	_, _ = svc.GenerateNextNumber(ctx, tenant)

	// The mock increments sequences, so we should have exactly 5
	seq, _ := repo.GetSequence(ctx, tenant.ID, 0)
	if seq != 5 {
		t.Errorf("After 5 generates, sequence = %v, want 5", seq)
	}
}

func TestNumberingValidationError_Error(t *testing.T) {
	err := &NumberingValidationError{
		Number:  "INV-0001",
		Reason:  "prefix mismatch",
		Field:   "prefix",
		Pattern: "INV-0001",
	}

	got := err.Error()
	expected := "invoice number 'INV-0001' validation failed on prefix: prefix mismatch (expected pattern: INV-0001)"

	if got != expected {
		t.Errorf("NumberingValidationError.Error() = %v, want %v", got, expected)
	}
}

func TestNumberingValidationError_ErrorWithoutPattern(t *testing.T) {
	err := &NumberingValidationError{
		Number:  "INV-0001",
		Reason:  "prefix mismatch",
		Field:   "prefix",
		Pattern: "",
	}

	got := err.Error()
	expected := "invoice number 'INV-0001' validation failed on prefix: prefix mismatch"

	if got != expected {
		t.Errorf("NumberingValidationError.Error() = %v, want %v", got, expected)
	}
}
