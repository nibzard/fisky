package service

import (
	"context"
	stderrors "errors"
	"testing"
	"time"

	"fisky/src/internal/models"
	apperrors "fisky/src/pkg/errors"
)

// mockCustomerRepository is a mock implementation of CustomerRepository for testing
type mockCustomerRepository struct {
	customers map[string]map[string]*models.Customer // tenantID -> customerID -> customer
}

func newMockCustomerRepository() *mockCustomerRepository {
	return &mockCustomerRepository{
		customers: make(map[string]map[string]*models.Customer),
	}
}

func (m *mockCustomerRepository) Create(ctx context.Context, customer *models.Customer) error {
	if customer.TenantID == "" {
		return apperrors.ErrInvalidTenantID
	}
	if customer.Name == "" {
		return apperrors.ErrCustomerNameRequired
	}

	// Validate OIB for domestic customers
	if customer.RequiresOIB() && customer.OIB == "" {
		return apperrors.ErrOIBRequired
	}

	// Validate OIB format if provided
	if customer.OIB != "" && !models.IsOIBFormatValid(customer.OIB) {
		return apperrors.ErrOIBFormat
	}

	// Validate OIB checksum if provided
	if customer.OIB != "" && !models.ValidateOIB(customer.OIB) {
		return apperrors.ErrOIBChecksum
	}

	// Validate customer type
	if customer.CustomerType != models.CustomerTypeBusiness && customer.CustomerType != models.CustomerTypeIndividual {
		return apperrors.ErrInvalidCustomerType
	}

	if _, ok := m.customers[customer.TenantID]; !ok {
		m.customers[customer.TenantID] = make(map[string]*models.Customer)
	}

	// Check OIB uniqueness within tenant
	if customer.OIB != "" {
		for _, c := range m.customers[customer.TenantID] {
			if c.OIB == customer.OIB {
				return apperrors.ErrCustomerExists
			}
		}
	}

	customer.ID = "cust_" + time.Now().Format("20060102150405")
	customer.CreatedAt = time.Now()
	customer.UpdatedAt = time.Now()

	m.customers[customer.TenantID][customer.ID] = customer
	return nil
}

func (m *mockCustomerRepository) GetByID(ctx context.Context, tenantID, customerID string) (*models.Customer, error) {
	if tenantID == "" {
		return nil, apperrors.ErrInvalidTenantID
	}
	if customerID == "" {
		return nil, apperrors.ErrInvalidCustomerID
	}

	if tenantCustomers, ok := m.customers[tenantID]; ok {
		if customer, ok := tenantCustomers[customerID]; ok && customer.DeletedAt == nil {
			return customer, nil
		}
	}
	return nil, apperrors.ErrCustomerNotFound
}

func (m *mockCustomerRepository) GetByOIB(ctx context.Context, tenantID, oib string) (*models.Customer, error) {
	if tenantID == "" {
		return nil, apperrors.ErrInvalidTenantID
	}
	if oib == "" {
		return nil, stderrors.New("OIB is required for lookup")
	}

	if tenantCustomers, ok := m.customers[tenantID]; ok {
		for _, c := range tenantCustomers {
			if c.OIB == oib && c.DeletedAt == nil {
				return c, nil
			}
		}
	}
	return nil, apperrors.ErrCustomerNotFound
}

func (m *mockCustomerRepository) Update(ctx context.Context, customer *models.Customer) error {
	existing, err := m.GetByID(customer.TenantID, customer.ID)
	if err != nil {
		return err
	}
	if existing.DeletedAt != nil {
		return apperrors.ErrCustomerDeleted
	}

	if customer.Name == "" {
		return apperrors.ErrCustomerNameRequired
	}

	// Validate OIB if changed
	if customer.OIB != "" && customer.OIB != existing.OIB {
		if !models.IsOIBFormatValid(customer.OIB) {
			return apperrors.ErrOIBFormat
		}
		if !models.ValidateOIB(customer.OIB) {
			return apperrors.ErrOIBChecksum
		}
	}

	// Check OIB uniqueness if changed
	if customer.OIB != "" && customer.OIB != existing.OIB {
		for _, c := range m.customers[customer.TenantID] {
			if c.OIB == customer.OIB && c.ID != customer.ID {
				return apperrors.ErrCustomerExists
			}
		}
	}

	customer.UpdatedAt = time.Now()
	m.customers[customer.TenantID][customer.ID] = customer
	return nil
}

func (m *mockCustomerRepository) Delete(ctx context.Context, tenantID, customerID string) error {
	customer, err := m.GetByID(ctx, tenantID, customerID)
	if err != nil {
		return err
	}

	now := time.Now()
	customer.DeletedAt = &now
	customer.UpdatedAt = now
	customer.Status = models.CustomerStatusInactive
	return nil
}

func (m *mockCustomerRepository) List(ctx context.Context, tenantID string, filter interface{}) ([]*models.Customer, error) {
	var result []*models.Customer
	if tenantCustomers, ok := m.customers[tenantID]; ok {
		for _, c := range tenantCustomers {
			if c.DeletedAt == nil {
				result = append(result, c)
			}
		}
	}
	return result, nil
}

func (m *mockCustomerRepository) CheckActive(ctx context.Context, tenantID, customerID string) error {
	customer, err := m.GetByID(ctx, tenantID, customerID)
	if err != nil {
		return err
	}

	if !customer.IsActive() {
		if customer.Status == models.CustomerStatusBlocked {
			return apperrors.ErrCustomerBlocked
		}
		return apperrors.ErrCustomerInactive
	}

	return nil
}

func TestCustomerService_Create(t *testing.T) {
	ctx := context.Background()
	customerRepo := newMockCustomerRepository()
	isolation := &mockIsolationService{}
	auditLogger := &mockAuditLogger{}

	service := NewCustomerService(customerRepo, isolation, auditLogger)

	tests := []struct {
		name        string
		customer    *models.Customer
		creatorID   string
		wantErr     error
		checkAudit  bool
	}{
		{
			name: "valid domestic customer with OIB",
			customer: &models.Customer{
				TenantID:     "tenant1",
				OIB:          "33392005961", // Valid Croatian OIB
				Name:         "ACME d.o.o.",
				CustomerType: models.CustomerTypeBusiness,
				Address: models.Address{
					Street:     "Ilica 1",
					City:       "Zagreb",
					PostalCode: "10000",
					Country:    "HR",
				},
				Contact: models.Contact{
					Email: "info@acme.hr",
				},
			},
			creatorID:  "user1",
			wantErr:    nil,
			checkAudit: true,
		},
		{
			name: "valid foreign customer without OIB",
			customer: &models.Customer{
				TenantID:     "tenant1",
				Name:         "Global Corp GmbH",
				CustomerType: models.CustomerTypeBusiness,
				Address: models.Address{
					Street:     "Hauptstrasse 1",
					City:       "Berlin",
					PostalCode: "10115",
					Country:    "DE",
				},
				Contact: models.Contact{
					Email: "info@globalcorp.de",
				},
			},
			creatorID:  "user1",
			wantErr:    nil,
			checkAudit: true,
		},
		{
			name: "domestic customer without OIB - should fail",
			customer: &models.Customer{
				TenantID:     "tenant1",
				Name:         "Local Company d.o.o.",
				CustomerType: models.CustomerTypeBusiness,
				Address: models.Address{
					Street:     "Vukovarska 1",
					City:       "Zagreb",
					PostalCode: "10000",
					Country:    "HR",
				},
			},
			creatorID: "user1",
			wantErr:   stderrors.New("OIB is required for domestic customers"),
		},
		{
			name: "missing name",
			customer: &models.Customer{
				TenantID:     "tenant1",
				OIB:          "33392005961",
				CustomerType: models.CustomerTypeBusiness,
				Address: models.Address{
					City:    "Zagreb",
					Country: "HR",
				},
			},
			creatorID: "user1",
			wantErr:   stderrors.New("customer name is required"),
		},
		{
			name: "invalid OIB format - too short",
			customer: &models.Customer{
				TenantID:     "tenant1",
				OIB:          "123456789",
				Name:         "Test d.o.o.",
				CustomerType: models.CustomerTypeBusiness,
				Address: models.Address{
					City:    "Zagreb",
					Country: "HR",
				},
			},
			creatorID: "user1",
			wantErr:   apperrors.ErrOIBFormat,
		},
		{
			name: "invalid OIB checksum",
			customer: &models.Customer{
				TenantID:     "tenant1",
				OIB:          "11111111111", // 11 digits but invalid checksum
				Name:         "Test d.o.o.",
				CustomerType: models.CustomerTypeBusiness,
				Address: models.Address{
					City:    "Zagreb",
					Country: "HR",
				},
			},
			creatorID: "user1",
			wantErr:   apperrors.ErrOIBChecksum,
		},
		{
			name: "invalid customer type",
			customer: &models.Customer{
				TenantID:     "tenant1",
				Name:         "Test",
				CustomerType: "invalid",
			},
			creatorID: "user1",
			wantErr:   stderrors.New("customer type must be 'business' or 'individual'"),
		},
		{
			name: "domestic customer missing city",
			customer: &models.Customer{
				TenantID:     "tenant1",
				OIB:          "33392005961",
				Name:         "Test d.o.o.",
				CustomerType: models.CustomerTypeBusiness,
				Address: models.Address{
					Country: "HR",
				},
			},
			creatorID: "user1",
			wantErr:   stderrors.New("city is required for domestic customers"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auditLogger.entries = nil // Clear audit log
			err := service.Create(ctx, tt.customer, tt.creatorID)

			if tt.wantErr != nil {
				if err == nil || err.Error() != tt.wantErr.Error() {
					t.Errorf("Create() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Errorf("Create() unexpected error = %v", err)
				return
			}

			if tt.customer.ID == "" {
				t.Error("Create() did not set customer ID")
			}

			if tt.checkAudit && len(auditLogger.entries) != 1 {
				t.Errorf("Create() expected 1 audit entry, got %d", len(auditLogger.entries))
			}

			if tt.checkAudit && len(auditLogger.entries) > 0 {
				entry := auditLogger.entries[0]
				if entry.Action != models.AuditActionCustomerCreated {
					t.Errorf("Create() audit action = %v, want %v", entry.Action, models.AuditActionCustomerCreated)
				}
			}
		})
	}
}

func TestCustomerService_Update(t *testing.T) {
	ctx := context.Background()
	customerRepo := newMockCustomerRepository()
	isolation := &mockIsolationService{}
	auditLogger := &mockAuditLogger{}

	service := NewCustomerService(customerRepo, isolation, auditLogger)

	// Create a test customer first
	customer := &models.Customer{
		TenantID:     "tenant1",
		OIB:          "33392005961",
		Name:         "ACME d.o.o.",
		CustomerType: models.CustomerTypeBusiness,
		Address: models.Address{
			City:    "Zagreb",
			Country: "HR",
		},
	}
	_ = customerRepo.Create(ctx, customer)

	// Update the customer
	customer.Name = "ACME Plus d.o.o."
	err := service.Update(ctx, customer, "user1")
	if err != nil {
		t.Errorf("Update() unexpected error = %v", err)
	}

	// Check audit log
	if len(auditLogger.entries) != 1 {
		t.Errorf("Update() expected 1 audit entry, got %d", len(auditLogger.entries))
	}

	if len(auditLogger.entries) > 0 {
		entry := auditLogger.entries[0]
		if entry.Action != models.AuditActionCustomerUpdated {
			t.Errorf("Update() audit action = %v, want %v", entry.Action, models.AuditActionCustomerUpdated)
		}
	}
}

func TestCustomerService_Delete(t *testing.T) {
	ctx := context.Background()
	customerRepo := newMockCustomerRepository()
	isolation := &mockIsolationService{}
	auditLogger := &mockAuditLogger{}

	service := NewCustomerService(customerRepo, isolation, auditLogger)

	// Create a test customer first
	customer := &models.Customer{
		TenantID:     "tenant1",
		OIB:          "33392005961",
		Name:         "ACME d.o.o.",
		CustomerType: models.CustomerTypeBusiness,
		Address: models.Address{
			City:    "Zagreb",
			Country: "HR",
		},
	}
	_ = customerRepo.Create(ctx, customer)

	// Delete the customer
	err := service.Delete(ctx, "tenant1", customer.ID, "user1")
	if err != nil {
		t.Errorf("Delete() unexpected error = %v", err)
	}

	// Verify customer is soft-deleted
	found, _ := customerRepo.GetByID(ctx, "tenant1", customer.ID)
	if found.DeletedAt == nil {
		t.Error("Delete() did not soft-delete the customer")
	}

	// Check audit log
	if len(auditLogger.entries) != 1 {
		t.Errorf("Delete() expected 1 audit entry, got %d", len(auditLogger.entries))
	}

	if len(auditLogger.entries) > 0 {
		entry := auditLogger.entries[0]
		if entry.Action != models.AuditActionCustomerDeleted {
			t.Errorf("Delete() audit action = %v, want %v", entry.Action, models.AuditActionCustomerDeleted)
		}
	}
}

func TestCustomerService_CanSendAsERacun(t *testing.T) {
	ctx := context.Background()
	customerRepo := newMockCustomerRepository()
	isolation := &mockIsolationService{}
	auditLogger := &mockAuditLogger{}

	service := NewCustomerService(customerRepo, isolation, auditLogger)

	tests := []struct {
		name           string
		customer       *models.Customer
		wantDeliverable bool
		wantReason     string
	}{
		{
			name: "active domestic customer with valid OIB - can receive eRačun",
			customer: &models.Customer{
				TenantID:     "tenant1",
				OIB:          "33392005961",
				Name:         "ACME d.o.o.",
				Status:       models.CustomerStatusActive,
				CustomerType: models.CustomerTypeBusiness,
				Address: models.Address{
					City:    "Zagreb",
					Country: "HR",
				},
			},
			wantDeliverable: true,
			wantReason:      "ready",
		},
		{
			name: "foreign customer - cannot receive eRačun",
			customer: &models.Customer{
				TenantID:     "tenant1",
				Name:         "Global Corp GmbH",
				Status:       models.CustomerStatusActive,
				CustomerType: models.CustomerTypeBusiness,
				Address: models.Address{
					City:    "Berlin",
					Country: "DE",
				},
			},
			wantDeliverable: false,
			wantReason:      "foreign_customer",
		},
		{
			name: "blocked customer - cannot receive eRačun",
			customer: &models.Customer{
				TenantID:     "tenant1",
				OIB:          "33392005961",
				Name:         "Blocked d.o.o.",
				Status:       models.CustomerStatusBlocked,
				CustomerType: models.CustomerTypeBusiness,
				Address: models.Address{
					City:    "Zagreb",
					Country: "HR",
				},
			},
			wantDeliverable: false,
			wantReason:      "customer_blocked",
		},
		{
			name: "domestic customer without OIB - cannot receive eRačun",
			customer: &models.Customer{
				TenantID:     "tenant1",
				Name:         "No OIB d.o.o.",
				Status:       models.CustomerStatusActive,
				CustomerType: models.CustomerTypeBusiness,
				Address: models.Address{
					City:    "Zagreb",
					Country: "HR",
				},
			},
			wantDeliverable: false,
			wantReason:      "missing_oib",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_ = customerRepo.Create(ctx, tt.customer)

			result, err := service.CanSendAsERacun(ctx, "tenant1", tt.customer.ID)
			if err != nil {
				t.Errorf("CanSendAsERacun() unexpected error = %v", err)
			}

			if result.Deliverable != tt.wantDeliverable {
				t.Errorf("CanSendAsERacun() deliverable = %v, want %v", result.Deliverable, tt.wantDeliverable)
			}

			if result.Reason != tt.wantReason {
				t.Errorf("CanSendAsERacun() reason = %v, want %v", result.Reason, tt.wantReason)
			}
		})
	}
}

func TestCustomerService_ToParty(t *testing.T) {
	ctx := context.Background()
	customerRepo := newMockCustomerRepository()
	isolation := &mockIsolationService{}
	auditLogger := &mockAuditLogger{}

	service := NewCustomerService(customerRepo, isolation, auditLogger)

	// Create a test customer
	customer := &models.Customer{
		TenantID:     "tenant1",
		OIB:          "33392005961",
		Name:         "ACME d.o.o.",
		CustomerType: models.CustomerTypeBusiness,
		Address: models.Address{
			Street:     "Ilica 1",
			City:       "Zagreb",
			PostalCode: "10000",
			Country:    "HR",
		},
		Contact: models.Contact{
			Email: "info@acme.hr",
			Phone: "+385 1 234 5678",
		},
	}
	_ = customerRepo.Create(ctx, customer)

	// Test conversion to party
	party, err := service.ToParty(ctx, "tenant1", customer.ID)
	if err != nil {
		t.Errorf("ToParty() unexpected error = %v", err)
	}

	if party.Name != "ACME d.o.o." {
		t.Errorf("ToParty() name = %v, want %v", party.Name, "ACME d.o.o.")
	}

	if party.OIB != "33392005961" {
		t.Errorf("ToParty() OIB = %v, want %v", party.OIB, "33392005961")
	}

	if party.Address.City != "Zagreb" {
		t.Errorf("ToParty() city = %v, want %v", party.Address.City, "Zagreb")
	}

	if party.Contact.Email != "info@acme.hr" {
		t.Errorf("ToParty() email = %v, want %v", party.Contact.Email, "info@acme.hr")
	}

	// Test with inactive customer
	customer.Status = models.CustomerStatusInactive
	_ = customerRepo.Update(ctx, customer)

	_, err = service.ToParty(ctx, "tenant1", customer.ID)
	if err != apperrors.ErrCustomerInactive {
		t.Errorf("ToParty() expected ErrCustomerInactive, got %v", err)
	}
}

func TestValidateOIB(t *testing.T) {
	tests := []struct {
		name  string
		oib   string
		valid bool
	}{
		{"valid OIB - ACME d.o.o.", "33392005961", true},
		{"valid OIB - another", "94877464964", true},
		{"empty OIB - valid for foreign", "", true},
		{"invalid - too short", "123456789", false},
		{"invalid - too long", "123456789012", false},
		{"invalid - contains letters", "3339200596A", false},
		{"invalid - wrong checksum", "11111111111", false},
		{"invalid - all zeros", "00000000000", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := models.ValidateOIB(tt.oib)
			if result != tt.valid {
				t.Errorf("ValidateOIB(%s) = %v, want %v", tt.oib, result, tt.valid)
			}
		})
	}
}

func TestIsOIBFormatValid(t *testing.T) {
	tests := []struct {
		name  string
		oib   string
		valid bool
	}{
		{"valid format - 11 digits", "33392005961", true},
		{"empty - valid for foreign", "", true},
		{"invalid - too short", "123456789", false},
		{"invalid - too long", "123456789012", false},
		{"invalid - contains letters", "3339200596A", false},
		{"valid format - wrong checksum but format ok", "11111111111", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := models.IsOIBFormatValid(tt.oib)
			if result != tt.valid {
				t.Errorf("IsOIBFormatValid(%s) = %v, want %v", tt.oib, result, tt.valid)
			}
		})
	}
}
