package service

import (
	"context"
	stderrors "errors"
	"fmt"
	"fisky/src/internal/models"
	apperrors "fisky/src/pkg/errors"
	"strings"
)

// CustomerRepository interface (defined here to avoid circular dependency)
type CustomerRepository interface {
	Create(ctx context.Context, customer *models.Customer) error
	GetByID(ctx context.Context, tenantID, customerID string) (*models.Customer, error)
	GetByOIB(ctx context.Context, tenantID, oib string) (*models.Customer, error)
	Update(ctx context.Context, customer *models.Customer) error
	Delete(ctx context.Context, tenantID, customerID string) error
	List(ctx context.Context, tenantID string, filter CustomerFilter) ([]*models.Customer, error)
	CheckActive(ctx context.Context, tenantID, customerID string) error
}

// CustomerFilter is shared with repo package
type CustomerFilter interface{}

// CustomerService handles customer directory business logic with OIB validation
type CustomerService struct {
	customerRepo CustomerRepository
	isolation    *IsolationService
	auditLogger  AuditLogger
}

// NewCustomerService creates a new customer service
func NewCustomerService(
	customerRepo CustomerRepository,
	isolation *IsolationService,
	auditLogger AuditLogger,
) *CustomerService {
	return &CustomerService{
		customerRepo: customerRepo,
		isolation:    isolation,
		auditLogger:  auditLogger,
	}
}

// Create creates a new customer
func (s *CustomerService) Create(ctx context.Context, customer *models.Customer, creatorID string) error {
	// Validate tenant access
	if err := s.isolation.ValidateTenantAccess(ctx, customer.TenantID); err != nil {
		return err
	}

	// Require write access
	if err := s.isolation.RequireWriteAccess(ctx); err != nil {
		return err
	}

	// Validate required fields
	if err := s.validateCustomer(customer); err != nil {
		return err
	}

	// Validate OIB for domestic customers
	if customer.RequiresOIB() && customer.OIB == "" {
		return stderrors.New("OIB is required for domestic customers")
	}

	// Validate OIB if provided
	if customer.OIB != "" {
		if err := s.validateOIB(customer.OIB); err != nil {
			return fmt.Errorf("invalid OIB: %w", err)
		}
	}

	// Set default values
	if customer.CustomerType == "" {
		customer.CustomerType = models.CustomerTypeBusiness
	}
	if customer.Status == "" {
		customer.Status = models.CustomerStatusActive
	}
	if customer.DefaultCurrency == "" {
		customer.DefaultCurrency = "EUR"
	}

	// Create customer
	if err := s.customerRepo.Create(ctx, customer); err != nil {
		return err
	}

	// Log audit event
	_ = s.auditLogger.Log(ctx, &models.AuditLog{
		ActorID:    creatorID,
		TenantID:   customer.TenantID,
		Action:     models.AuditActionCustomerCreated,
		TargetType: "customer",
		TargetID:   customer.ID,
		Success:    true,
		Details: map[string]interface{}{
			"name":    customer.Name,
			"oib":     customer.OIB,
			"type":    customer.CustomerType,
			"status":  customer.Status,
			"domestic": customer.IsDomestic(),
		},
	})

	return nil
}

// GetByID retrieves a customer by ID
func (s *CustomerService) GetByID(ctx context.Context, tenantID, customerID string) (*models.Customer, error) {
	// Validate tenant access
	if err := s.isolation.ValidateTenantAccess(ctx, tenantID); err != nil {
		return nil, err
	}

	return s.customerRepo.GetByID(ctx, tenantID, customerID)
}

// GetByOIB retrieves a customer by OIB within a tenant
func (s *CustomerService) GetByOIB(ctx context.Context, tenantID, oib string) (*models.Customer, error) {
	// Validate tenant access
	if err := s.isolation.ValidateTenantAccess(ctx, tenantID); err != nil {
		return nil, err
	}

	if oib == "" {
		return nil, stderrors.New("OIB is required for lookup")
	}

	return s.customerRepo.GetByOIB(ctx, tenantID, oib)
}

// Update updates a customer
func (s *CustomerService) Update(
	ctx context.Context,
	customer *models.Customer,
	actorID string,
) error {
	// Validate tenant access
	if err := s.isolation.ValidateTenantAccess(ctx, customer.TenantID); err != nil {
		return err
	}

	// Require write access
	if err := s.isolation.RequireWriteAccess(ctx); err != nil {
		return err
	}

	// Validate customer data
	if err := s.validateCustomer(customer); err != nil {
		return err
	}

	// Validate OIB if provided and changed
	if customer.OIB != "" {
		if err := s.validateOIB(customer.OIB); err != nil {
			return fmt.Errorf("invalid OIB: %w", err)
		}
	}

	// Get existing state for audit
	existing, err := s.customerRepo.GetByID(ctx, customer.TenantID, customer.ID)
	if err != nil {
		return err
	}

	// Update customer
	if err := s.customerRepo.Update(ctx, customer); err != nil {
		return err
	}

	// Log audit event with changes
	changes := s.detectCustomerChanges(existing, customer)
	_ = s.auditLogger.Log(ctx, &models.AuditLog{
		ActorID:     actorID,
		TenantID:    customer.TenantID,
		Action:      models.AuditActionCustomerUpdated,
		TargetType:  "customer",
		TargetID:    customer.ID,
		BeforeState: map[string]interface{}{"name": existing.Name, "oib": existing.OIB},
		AfterState:  map[string]interface{}{"name": customer.Name, "oib": customer.OIB},
		Success:     true,
		Details:     changes,
	})

	return nil
}

// Delete soft-deletes a customer
func (s *CustomerService) Delete(ctx context.Context, tenantID, customerID, actorID string) error {
	// Validate tenant access
	if err := s.isolation.ValidateTenantAccess(ctx, tenantID); err != nil {
		return err
	}

	// Require write access
	if err := s.isolation.RequireWriteAccess(ctx); err != nil {
		return err
	}

	// Get customer for audit
	customer, err := s.customerRepo.GetByID(ctx, tenantID, customerID)
	if err != nil {
		return err
	}

	// Delete customer
	if err := s.customerRepo.Delete(ctx, tenantID, customerID); err != nil {
		return err
	}

	// Log audit event
	_ = s.auditLogger.Log(ctx, &models.AuditLog{
		ActorID:    actorID,
		TenantID:   tenantID,
		Action:     models.AuditActionCustomerDeleted,
		TargetType: "customer",
		TargetID:   customerID,
		Success:    true,
		Details: map[string]interface{}{
			"name": customer.Name,
			"oib":  customer.OIB,
		},
	})

	return nil
}

// List lists all customers for a tenant with optional filtering
func (s *CustomerService) List(ctx context.Context, tenantID string, filter CustomerFilter) ([]*models.Customer, error) {
	// Validate tenant access
	if err := s.isolation.ValidateTenantAccess(ctx, tenantID); err != nil {
		return nil, err
	}

	return s.customerRepo.List(ctx, tenantID, filter)
}

// SearchCustomers searches for customers by name, OIB, or email
// This is used for autocomplete when creating invoices
func (s *CustomerService) SearchCustomers(ctx context.Context, tenantID, query string, limit int) ([]*models.Customer, error) {
	// Validate tenant access
	if err := s.isolation.ValidateTenantAccess(ctx, tenantID); err != nil {
		return nil, err
	}

	if limit <= 0 {
		limit = 20 // Default limit
	}

	// Build filter for search
	filter := struct{ Search string; Limit int; Status *models.CustomerStatus }{
		Search: query,
		Limit:  limit,
	}
	activeStatus := models.CustomerStatusActive
	filter.Status = &activeStatus

	return s.customerRepo.List(ctx, tenantID, filter)
}

// ToParty converts a customer to a Party for use in invoices
func (s *CustomerService) ToParty(ctx context.Context, tenantID, customerID string) (*models.Party, error) {
	// Validate tenant access
	if err := s.isolation.ValidateTenantAccess(ctx, tenantID); err != nil {
		return nil, err
	}

	// Get customer
	customer, err := s.customerRepo.GetByID(ctx, tenantID, customerID)
	if err != nil {
		return nil, err
	}

	// Check if customer is active
	if !customer.IsActive() {
		if customer.Status == models.CustomerStatusBlocked {
			return nil, apperrors.ErrCustomerBlocked
		}
		return nil, apperrors.ErrCustomerInactive
	}

	// Convert to party
	party := customer.ToParty()
	return &party, nil
}

// CanSendAsERacun checks if an invoice can be sent as eRačun to this customer
// Returns deliverable=true/false, reason codes, and next steps
func (s *CustomerService) CanSendAsERacun(ctx context.Context, tenantID, customerID string) (CanSendResult, error) {
	// Validate tenant access
	if err := s.isolation.ValidateTenantAccess(ctx, tenantID); err != nil {
		return CanSendResult{}, err
	}

	// Get customer
	customer, err := s.customerRepo.GetByID(ctx, tenantID, customerID)
	if err != nil {
		return CanSendResult{}, err
	}

	result := CanSendResult{
		CustomerID: customerID,
		CustomerName: customer.Name,
	}

	// Check if customer is active
	if !customer.IsActive() {
		if customer.Status == models.CustomerStatusBlocked {
			result.Deliverable = false
			result.Reason = "customer_blocked"
			result.Message = "Customer is blocked and cannot receive invoices"
			return result, nil
		}
		result.Deliverable = false
		result.Reason = "customer_inactive"
		result.Message = "Customer is inactive"
		return result, nil
	}

	// Check if customer is domestic
	if !customer.IsDomestic() {
		result.Deliverable = false
		result.Reason = "foreign_customer"
		result.Message = "Customer is outside Croatia - eRačun not required"
		result.NextSteps = []string{
			"Send invoice via email/post",
			"Ensure customer receives proper documentation",
		}
		return result, nil
	}

	// Check if OIB is present for domestic customers
	if customer.OIB == "" {
		result.Deliverable = false
		result.Reason = "missing_oib"
		result.Message = "Customer OIB is required for eRačun"
		result.NextSteps = []string{
			"Update customer with valid OIB",
			"Or use fallback PDF invoice",
		}
		return result, nil
	}

	// Validate OIB
	if !customer.HasValidOIB() {
		result.Deliverable = false
		result.Reason = "invalid_oib"
		result.Message = "Customer OIB is invalid"
		result.NextSteps = []string{
			"Correct OIB in customer record",
			"Or use fallback PDF invoice",
		}
		return result, nil
	}

	// All checks passed - customer can receive eRačun
	// Note: AMS discovery would happen during actual send
	result.Deliverable = true
	result.Reason = "ready"
	result.Message = "Customer can receive eRačun"
	return result, nil
}

// CanSendResult represents the result of checking if an invoice can be sent as eRačun
type CanSendResult struct {
	Deliverable  bool     `json:"deliverable"`
	Reason       string   `json:"reason"`
	Message      string   `json:"message"`
	CustomerID   string   `json:"customer_id"`
	CustomerName string   `json:"customer_name"`
	NextSteps    []string `json:"next_steps,omitempty"`
}

// validateCustomer validates customer data
func (s *CustomerService) validateCustomer(customer *models.Customer) error {
	if customer.Name == "" {
		return stderrors.New("customer name is required")
	}

	// Validate customer type
	if customer.CustomerType != "" &&
		customer.CustomerType != models.CustomerTypeBusiness &&
		customer.CustomerType != models.CustomerTypeIndividual {
		return stderrors.New("customer type must be 'business' or 'individual'")
	}

	// Validate customer status
	if customer.Status != "" &&
		customer.Status != models.CustomerStatusActive &&
		customer.Status != models.CustomerStatusInactive &&
		customer.Status != models.CustomerStatusBlocked {
		return stderrors.New("invalid customer status")
	}

	// Validate address for domestic customers
	if customer.RequiresOIB() {
		if customer.Address.City == "" {
			return stderrors.New("city is required for domestic customers")
		}
		// Country should default to HR for domestic if not set
		if customer.Address.Country == "" && customer.Address.CountryCode == "" {
			customer.Address.Country = "HR"
		}
	}

	// Validate contact email if provided
	if customer.Contact.Email != "" {
		if !strings.Contains(customer.Contact.Email, "@") {
			return stderrors.New("invalid email format")
		}
	}

	return nil
}

// validateOIB validates Croatian OIB format and checksum
func (s *CustomerService) validateOIB(oib string) error {
	if !models.IsOIBFormatValid(oib) {
		return apperrors.ErrOIBFormat
	}
	if !models.ValidateOIB(oib) {
		return apperrors.ErrOIBChecksum
	}
	return nil
}

// detectCustomerChanges detects changes between old and new customer
func (s *CustomerService) detectCustomerChanges(old, new *models.Customer) map[string]interface{} {
	changes := make(map[string]interface{})

	if old.Name != new.Name {
		changes["old_name"] = old.Name
		changes["new_name"] = new.Name
	}

	if old.OIB != new.OIB {
		changes["old_oib"] = old.OIB
		changes["new_oib"] = new.OIB
	}

	if old.Status != new.Status {
		changes["old_status"] = old.Status
		changes["new_status"] = new.Status
	}

	if old.CustomerType != new.CustomerType {
		changes["old_type"] = old.CustomerType
		changes["new_type"] = new.CustomerType
	}

	if old.Address.City != new.Address.City || old.Address.Country != new.Address.Country {
		changes["old_address"] = fmt.Sprintf("%s, %s", old.Address.City, old.Address.Country)
		changes["new_address"] = fmt.Sprintf("%s, %s", new.Address.City, new.Address.Country)
	}

	if old.Contact.Email != new.Contact.Email {
		changes["old_email"] = old.Contact.Email
		changes["new_email"] = new.Contact.Email
	}

	return changes
}
