// Package service provides the B2G (Business-to-Government) service layer
// for integrating with FINA's central platform for e-invoicing in public procurement.
package service

import (
	"context"
	"encoding/base64"
	"fmt"
	"time"

	"fisky/src/internal/config"
	b2gmodels "fisky/src/internal/models/b2g"
	"fisky/src/pkg/errors"
	b2gerrors "fisky/src/pkg/errors/b2g"
	"fisky/src/pkg/fina"
	"fisky/src/pkg/ubl"
)

// B2GService handles B2G (Business-to-Government) e-invoicing operations
// with FINA's central platform for public procurement (javna nabava).
type B2GService struct {
	client               *fina.Client
	config               *config.B2GConfig
	b2gRepo              B2GRepository
	registrationRepo     B2GRegistrationRepository
	auditService         AuditService
	artifactService      ArtifactService
}

// B2GRepository defines the persistence interface for B2G invoices
type B2GRepository interface {
	CreateInvoice(ctx context.Context, invoice *b2gmodels.B2GInvoice) error
	GetInvoiceByID(ctx context.Context, id string) (*b2gmodels.B2GInvoice, error)
	GetInvoiceBySupplierID(ctx context.Context, tenantID string, supplierInvoiceID string, invoiceYear int) (*b2gmodels.B2GInvoice, error)
	UpdateInvoice(ctx context.Context, invoice *b2gmodels.B2GInvoice) error
	UpdateInvoiceWithFinaID(ctx context.Context, id, finaInvoiceID string, invoiceTimestamp time.Time) error
	UpdateInvoiceStatus(ctx context.Context, id string, status *b2gmodels.B2GDocumentStatus, lastError string) error
}

// B2GRegistrationRepository defines the persistence interface for B2G registration
type B2GRegistrationRepository interface {
	GetRegistration(ctx context.Context, tenantID string) (*b2gmodels.B2GRegistration, error)
	CreateRegistration(ctx context.Context, registration *b2gmodels.B2GRegistration) error
	UpdateRegistration(ctx context.Context, registration *b2gmodels.B2GRegistration) error
	SetRegistered(ctx context.Context, tenantID, certificateSerial string) error
	UpdateTestConnection(ctx context.Context, tenantID string, timestamp time.Time) error
}

// AuditService defines the audit logging interface
type AuditService interface {
	LogAction(ctx context.Context, entry *AuditEntry) error
}

// ArtifactService defines the artifact storage interface
type ArtifactService interface {
	StoreArtifact(ctx context.Context, tenantID, invoiceID, artifactType string, content []byte) (string, error)
}

// AuditEntry represents an audit log entry
type AuditEntry struct {
	TenantID     string
	UserID       string
	Action       string
	ResourceType string
	ResourceID   string
	Details      map[string]interface{}
}

// NewB2GService creates a new B2G service
func NewB2GService(
	cfg *config.B2GConfig,
	b2gRepo B2GRepository,
	registrationRepo B2GRegistrationRepository,
	auditService AuditService,
	artifactService ArtifactService,
) (*B2GService, error) {
	client, err := fina.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create FINA client: %w", err)
	}

	return &B2GService{
		client:           client,
		config:           cfg,
		b2gRepo:          b2gRepo,
		registrationRepo: registrationRepo,
		auditService:     auditService,
		artifactService:  artifactService,
	}, nil
}

// SendInvoice sends a B2G invoice to FINA for a government buyer
func (s *B2GService) SendInvoice(ctx context.Context, tenantID, userID string, req *SendB2GInvoiceRequest) (*SendB2GInvoiceResult, error) {
	// Validate request
	if err := s.validateSendInvoiceRequest(ctx, tenantID, req); err != nil {
		return nil, err
	}

	// Check if tenant is registered for B2G
	registration, err := s.registrationRepo.GetRegistration(ctx, tenantID)
	if err != nil || !registration.IsRegistered {
		return nil, &b2gerrors.ErrB2GNotRegistered{TenantID: tenantID}
	}

	// Generate UBL XML if not provided
	ublXML := req.UBLXML
	if ublXML == nil && req.CanonicalInvoice != nil {
		generator := ubl.NewGenerator(ubl.NewProfile(ubl.ProfileCroatiaB2G))
		ublXML, err = generator.GenerateInvoice(req.CanonicalInvoice)
		if err != nil {
			return nil, fmt.Errorf("failed to generate UBL XML: %w", err)
		}
	}

	if ublXML == nil {
		return nil, &b2gerrors.ErrB2GInvalidMessage{Field: "UBLXML", Message: "UBL XML or canonical invoice is required"}
	}

	// Encode UBL XML to Base64
	envelope := fina.Base64Encode(string(ublXML))

	// Store the UBL XML as an artifact
	artifactID, err := s.artifactService.StoreArtifact(ctx, tenantID, req.SupplierInvoiceID, "b2g_ubl_outbound", ublXML)
	if err != nil {
		// Log error but don't fail - this is for archiving
		_ = err
	}

	// Create B2G invoice record
	now := time.Now()
	b2gInvoice := &b2gmodels.B2GInvoice{
		TenantID:          tenantID,
		InvoiceID:         req.InvoiceID,
		SupplierInvoiceID: req.SupplierInvoiceID,
		SupplierID:        registration.SupplierID,
		AdditionalSupplierID: registration.AdditionalID,
		BuyerID:           req.BuyerID,
		AdditionalBuyerID: req.AdditionalBuyerID,
		MessageID:         generateMessageID(),
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := s.b2gRepo.CreateInvoice(ctx, b2gInvoice); err != nil {
		return nil, fmt.Errorf("failed to create B2G invoice record: %w", err)
	}

	// Build FINA request
	finaReq := &b2gmodels.B2GSendInvoiceRequest{
		MessageID:             b2gInvoice.MessageID,
		SupplierInvoiceID:     req.SupplierInvoiceID,
		BuyerID:               req.BuyerID,
		AdditionalBuyerID:     req.AdditionalBuyerID,
		XMLStandard:           "UBL",
		SpecificationIdentifier: s.config.SpecificationIdentifier(),
		InvoiceEnvelope:       envelope,
	}

	// Send to FINA
	finaResp, err := s.client.SendInvoice(ctx, finaReq)
	if err != nil {
		// Update invoice with error
		_ = s.b2gRepo.UpdateInvoiceStatus(ctx, b2gInvoice.ID, nil, err.Error())

		// Log audit event
		_ = s.auditService.LogAction(ctx, &AuditEntry{
			TenantID:     tenantID,
			UserID:       userID,
			Action:       "b2g_invoice_send_failed",
			ResourceType: "b2g_invoice",
			ResourceID:   b2gInvoice.ID,
			Details: map[string]interface{}{
				"supplier_invoice_id": req.SupplierInvoiceID,
				"buyer_id":            req.BuyerID,
				"error":               err.Error(),
				"artifact_id":         artifactID,
			},
		})

		return nil, err
	}

	// Update invoice with FINA response
	if finaResp.CorrectInvoice != nil {
		ts := finaResp.CorrectInvoice.InvoiceTimestamp
		if err := s.b2gRepo.UpdateInvoiceWithFinaID(ctx, b2gInvoice.ID, finaResp.CorrectInvoice.InvoiceID, ts); err != nil {
			// Log error but continue
			_ = err
		}
	} else if finaResp.IncorrectInvoice != nil {
		if err := s.b2gRepo.UpdateInvoiceStatus(ctx, b2gInvoice.ID, nil, finaResp.IncorrectInvoice.ErrorMessage); err != nil {
			// Log error but continue
			_ = err
		}
	}

	// Log audit event
	_ = s.auditService.LogAction(ctx, &AuditEntry{
		TenantID:     tenantID,
		UserID:       userID,
		Action:       "b2g_invoice_sent",
		ResourceType: "b2g_invoice",
		ResourceID:   b2gInvoice.ID,
		Details: map[string]interface{}{
			"supplier_invoice_id": req.SupplierInvoiceID,
			"buyer_id":            req.BuyerID,
			"fina_message_id":     finaResp.MessageAckID,
			"ack_status":          string(finaResp.AckStatus),
			"artifact_id":         artifactID,
		},
	})

	return &SendB2GInvoiceResult{
		B2GInvoiceID:       b2gInvoice.ID,
		MessageID:          finaResp.MessageAckID,
		AckStatus:          string(finaResp.AckStatus),
		AckStatusCode:      int(finaResp.AckStatusCode),
		AckStatusText:      finaResp.AckStatusText,
		FinaInvoiceID:      getFinaInvoiceID(finaResp),
		InvoiceTimestamp:   getInvoiceTimestamp(finaResp),
		Errors:             getErrors(finaResp),
	}, nil
}

// GetInvoiceStatus retrieves the current status of a B2G invoice from FINA
func (s *B2GService) GetInvoiceStatus(ctx context.Context, tenantID, supplierInvoiceID string, invoiceYear int) (*B2GInvoiceStatus, error) {
	// Get the local invoice record first
	b2gInvoice, err := s.b2gRepo.GetInvoiceBySupplierID(ctx, tenantID, supplierInvoiceID, invoiceYear)
	if err != nil {
		return nil, fmt.Errorf("B2G invoice not found: %w", err)
	}

	// Query FINA for the current status
	var currencyCode *string
	if b2gInvoice.DocumentStatus != nil && b2gInvoice.DocumentStatus.DocumentCurrency != "" {
		currencyCode = &b2gInvoice.DocumentStatus.DocumentCurrency
	}

	finaResp, err := s.client.GetInvoiceStatus(ctx, supplierInvoiceID, invoiceYear, currencyCode)
	if err != nil {
		return nil, fmt.Errorf("failed to get status from FINA: %w", err)
	}

	// Update local record with latest status
	if err := s.b2gRepo.UpdateInvoiceStatus(ctx, b2gInvoice.ID, finaResp.DocumentStatus, ""); err != nil {
		// Log error but continue
		_ = err
	}

	return &B2GInvoiceStatus{
		B2GInvoiceID:      b2gInvoice.ID,
		SupplierInvoiceID: supplierInvoiceID,
		FinaInvoiceID:     finaResp.InvoiceID,
		StatusCode:        finaResp.DocumentStatus.StatusCode,
		StatusText:        finaResp.DocumentStatus.StatusText,
		StatusTimestamp:   finaResp.DocumentStatus.StatusTimestamp,
		Note:              finaResp.DocumentStatus.Note,
		PartialAmount:     finaResp.DocumentStatus.PartialAmount,
		DocumentCurrency:  finaResp.DocumentStatus.DocumentCurrency,
	}, nil
}

// CheckConnection performs an echo test to verify connectivity with FINA
func (s *B2GService) CheckConnection(ctx context.Context, tenantID string) error {
	echoText := fmt.Sprintf("Ping from tenant %s at %s", tenantID, time.Now().Format(time.RFC3339))

	resp, err := s.client.Echo(ctx, echoText)
	if err != nil {
		return fmt.Errorf("B2G connection test failed: %w", err)
	}

	if resp.AckStatus != b2gmodels.B2GAckStatusAccepted {
		return &b2gerrors.ErrB2GConnectionFailed{
			Reason: fmt.Sprintf("echo rejected: [%d] %s", resp.AckStatusCode, resp.AckStatusText),
		}
	}

	// Update last successful test connection timestamp
	now := time.Now()
	if err := s.registrationRepo.UpdateTestConnection(ctx, tenantID, now); err != nil {
		// Log error but don't fail
		_ = err
	}

	return nil
}

// RegisterTenant registers a tenant for B2G invoicing
func (s *B2GService) RegisterTenant(ctx context.Context, tenantID, userID, supplierID, additionalID, certificateSerial string) error {
	// Validate OIB format
	if err := validateSupplierID(supplierID); err != nil {
		return err
	}

	// Check if registration already exists
	existing, err := s.registrationRepo.GetRegistration(ctx, tenantID)
	if err == nil && existing != nil {
		// Update existing registration
		existing.SupplierID = supplierID
		existing.AdditionalID = additionalID
		existing.CertificateSerial = certificateSerial
		existing.IsRegistered = true
		now := time.Now()
		existing.RegistrationDate = &now
		existing.UpdatedAt = now

		if err := s.registrationRepo.UpdateRegistration(ctx, existing); err != nil {
			return fmt.Errorf("failed to update B2G registration: %w", err)
		}
	} else {
		// Create new registration
		now := time.Now()
		registration := &b2gmodels.B2GRegistration{
			TenantID:          tenantID,
			SupplierID:        supplierID,
			AdditionalID:      additionalID,
			IsRegistered:      true,
			CertificateSerial: certificateSerial,
			RegistrationDate:  &now,
			CreatedAt:         now,
			UpdatedAt:         now,
		}

		if err := s.registrationRepo.CreateRegistration(ctx, registration); err != nil {
			return fmt.Errorf("failed to create B2G registration: %w", err)
		}
	}

	// Log audit event
	_ = s.auditService.LogAction(ctx, &AuditEntry{
		TenantID:     tenantID,
		UserID:       userID,
		Action:       "b2g_registration_created",
		ResourceType: "b2g_registration",
		Details: map[string]interface{}{
			"supplier_id":        supplierID,
			"additional_id":      additionalID,
			"certificate_serial": certificateSerial,
		},
	})

	return nil
}

// IsRegistered checks if a tenant is registered for B2G invoicing
func (s *B2GService) IsRegistered(ctx context.Context, tenantID string) (bool, error) {
	registration, err := s.registrationRepo.GetRegistration(ctx, tenantID)
	if err != nil {
		return false, nil // Not registered
	}
	return registration.IsRegistered, nil
}

// GetRegistration retrieves the B2G registration for a tenant
func (s *B2GService) GetRegistration(ctx context.Context, tenantID string) (*b2gmodels.B2GRegistration, error) {
	return s.registrationRepo.GetRegistration(ctx, tenantID)
}

// validateSendInvoiceRequest validates the send invoice request
func (s *B2GService) validateSendInvoiceRequest(ctx context.Context, tenantID string, req *SendB2GInvoiceRequest) error {
	if req == nil {
		return &b2gerrors.ErrB2GInvalidMessage{Message: "request is nil"}
	}
	if req.SupplierInvoiceID == "" {
		return &b2gerrors.ErrB2GInvalidMessage{Field: "SupplierInvoiceID"}
	}
	if req.BuyerID == "" {
		return &b2gerrors.ErrB2GInvalidMessage{Field: "BuyerID"}
	}
	return nil
}

// validateSupplierID validates the supplier ID format (9934:OIB)
func validateSupplierID(supplierID string) error {
	if supplierID == "" {
		return &b2gerrors.ErrB2GInvalidSupplierID{SupplierID: supplierID, Reason: "supplier ID is empty"}
	}
	// Additional validation can be added here
	return nil
}

// generateMessageID generates a unique message ID
func generateMessageID() string {
	return fmt.Sprintf("B2G-%d", time.Now().UnixNano())
}

// getFinaInvoiceID extracts the FINA invoice ID from the response
func getFinaInvoiceID(resp *b2gmodels.B2GSendInvoiceResponse) string {
	if resp.CorrectInvoice != nil {
		return resp.CorrectInvoice.InvoiceID
	}
	return ""
}

// getInvoiceTimestamp extracts the invoice timestamp from the response
func getInvoiceTimestamp(resp *b2gmodels.B2GSendInvoiceResponse) *time.Time {
	if resp.CorrectInvoice != nil {
		ts := resp.CorrectInvoice.InvoiceTimestamp
		return &ts
	}
	return nil
}

// getErrors extracts error messages from the response
func getErrors(resp *b2gmodels.B2GSendInvoiceResponse) []string {
	if resp.IncorrectInvoice != nil {
		return []string{resp.IncorrectInvoice.ErrorMessage}
	}
	return nil
}

// SendB2GInvoiceRequest represents a request to send a B2G invoice
type SendB2GInvoiceRequest struct {
	// InvoiceID is the internal canonical invoice ID
	InvoiceID string

	// SupplierInvoiceID is the invoice number in the sender's system
	SupplierInvoiceID string

	// BuyerID is the government buyer's OIB in format 9934:OIB
	BuyerID string

	// AdditionalBuyerID is an additional identifier (GLN, JUS, ...)
	AdditionalBuyerID string

	// UBLXML is the pre-generated UBL invoice XML
	UBLXML []byte

	// CanonicalInvoice is the invoice model to generate UBL from
	CanonicalInvoice interface{}
}

// SendB2GInvoiceResult represents the result of sending a B2G invoice
type SendB2GInvoiceResult struct {
	// B2GInvoiceID is the internal B2G invoice ID
	B2GInvoiceID string

	// MessageID is the FINA message acknowledgment ID
	MessageID string

	// AckStatus is the acknowledgment status
	AckStatus string

	// AckStatusCode is the numeric acknowledgment status code
	AckStatusCode int

	// AckStatusText is the acknowledgment status description
	AckStatusText string

	// FinaInvoiceID is the invoice ID assigned by FINA
	FinaInvoiceID string

	// InvoiceTimestamp is when FINA received the invoice
	InvoiceTimestamp *time.Time

	// Errors contains any error messages from FINA
	Errors []string
}

// B2GInvoiceStatus represents the status of a B2G invoice
type B2GInvoiceStatus struct {
	// B2GInvoiceID is the internal B2G invoice ID
	B2GInvoiceID string

	// SupplierInvoiceID is the invoice number in the sender's system
	SupplierInvoiceID string

	// FinaInvoiceID is the invoice ID in FINA's system
	FinaInvoiceID string

	// StatusCode is the document status code
	StatusCode string

	// StatusText is the document status description
	StatusText string

	// StatusTimestamp is when the status was last updated
	StatusTimestamp time.Time

	// Note contains additional status information (e.g., rejection reason)
	Note string

	// PartialAmount is the amount of a partially paid invoice
	PartialAmount float64

	// DocumentCurrency is the currency of the partial amount
	DocumentCurrency string
}
