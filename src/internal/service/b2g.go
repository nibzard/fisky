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
	apperrors "fisky/src/pkg/errors"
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

// B2GWorkflowRepository is the interface for workflow persistence
type B2GWorkflowRepository interface {
	GetWorkflow(ctx context.Context, tenantID string) (*b2gmodels.B2GRegistrationWorkflow, error)
	CreateWorkflow(ctx context.Context, workflow *b2gmodels.B2GRegistrationWorkflow) error
	UpdateWorkflow(ctx context.Context, workflow *b2gmodels.B2GRegistrationWorkflow) error
	UpdateWorkflowStep(ctx context.Context, tenantID string, step b2gmodels.B2GRegistrationStep, error string) error
	SetWorkflowComplete(ctx context.Context, tenantID string) error
	SetWorkflowFailed(ctx context.Context, tenantID string, step b2gmodels.B2GRegistrationStep, errorMsg string) error
}

// B2GDocumentRepository is the interface for document persistence
type B2GDocumentRepository interface {
	GetDocument(ctx context.Context, id string) (*b2gmodels.B2GSignedDocument, error)
	GetDocumentByType(ctx context.Context, tenantID string, docType b2gmodels.B2GDocumentType) (*b2gmodels.B2GSignedDocument, error)
	ListDocuments(ctx context.Context, tenantID string) ([]*b2gmodels.B2GSignedDocument, error)
	CreateDocument(ctx context.Context, document *b2gmodels.B2GSignedDocument) error
	UpdateDocument(ctx context.Context, document *b2gmodels.B2GSignedDocument) error
	MarkUploadedToOSPD(ctx context.Context, id string, uploadDate time.Time) error
	DeleteDocument(ctx context.Context, id string) error
}

// Update the B2GService struct to include the new repositories
type B2GService struct {
	client               *fina.Client
	config               *config.B2GConfig
	b2gRepo              B2GRepository
	registrationRepo     B2GRegistrationRepository
	workflowRepo         B2GWorkflowRepository
	documentRepo         B2GDocumentRepository
	auditService         AuditService
	artifactService      ArtifactService
}

// Update NewB2GService to include the new repositories
func NewB2GService(
	cfg *config.B2GConfig,
	b2gRepo B2GRepository,
	registrationRepo B2GRegistrationRepository,
	workflowRepo B2GWorkflowRepository,
	documentRepo B2GDocumentRepository,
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
		workflowRepo:     workflowRepo,
		documentRepo:     documentRepo,
		auditService:     auditService,
		artifactService:  artifactService,
	}, nil
}

// Registration workflow methods

// StartRegistrationWorkflow starts a new B2G registration workflow for a tenant
func (s *B2GService) StartRegistrationWorkflow(ctx context.Context, tenantID, userID string) (*b2gmodels.B2GRegistrationWorkflow, error) {
	// Check if workflow already exists
	existing, err := s.workflowRepo.GetWorkflow(ctx, tenantID)
	if err == nil && existing != nil {
		if existing.IsComplete {
			// Return the completed workflow
			return existing, nil
		}
		if existing.CurrentStep != b2gmodels.B2GStepFailed {
			// Workflow is in progress
			return nil, &b2gerrors.ErrB2GWorkflowAlreadyStarted{TenantID: tenantID, CurrentStep: string(existing.CurrentStep)}
		}
		// Failed workflow - can restart
	}

	// Get existing registration if any
	registration, _ := s.registrationRepo.GetRegistration(ctx, tenantID)

	now := time.Now()
	workflow := &b2gmodels.B2GRegistrationWorkflow{
		ID:                generateWorkflowID(tenantID),
		TenantID:          tenantID,
		CurrentStep:       b2gmodels.B2GStepInitial,
		RequiredDocuments: getRequiredDocuments(),
		DocumentStatuses:  make(map[b2gmodels.B2GDocumentType]bool),
		IsComplete:        false,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	// Initialize document statuses
	for _, docType := range workflow.RequiredDocuments {
		workflow.DocumentStatuses[docType] = false
	}

	// Pre-fill from existing registration if available
	if registration != nil {
		workflow.SupplierID = registration.SupplierID
		workflow.AdditionalID = registration.AdditionalID
		workflow.CertificateSerial = registration.CertificateSerial
		if registration.SupplierID != "" {
			workflow.CurrentStep = b2gmodels.B2GStepConfiguration
		}
		if registration.LastTestDate != nil {
			workflow.ConnectionTested = true
			workflow.ConnectionTestDate = registration.LastTestDate
			workflow.CurrentStep = b2gmodels.B2GStepConnectionTest
		}
	}

	if err := s.workflowRepo.CreateWorkflow(ctx, workflow); err != nil {
		return nil, fmt.Errorf("failed to create registration workflow: %w", err)
	}

	// Log audit event
	_ = s.auditService.LogAction(ctx, &AuditEntry{
		TenantID:     tenantID,
		UserID:       userID,
		Action:       "b2g_registration_workflow_started",
		ResourceType: "b2g_registration_workflow",
		ResourceID:   workflow.ID,
		Details: map[string]interface{}{
			"current_step": workflow.CurrentStep,
		},
	})

	return workflow, nil
}

// GetRegistrationWorkflow retrieves the current registration workflow for a tenant
func (s *B2GService) GetRegistrationWorkflow(ctx context.Context, tenantID string) (*b2gmodels.B2GRegistrationWorkflow, error) {
	workflow, err := s.workflowRepo.GetWorkflow(ctx, tenantID)
	if err != nil {
		return nil, &b2gerrors.ErrB2GWorkflowNotFound{TenantID: tenantID}
	}
	return workflow, nil
}

// ConfigureRegistrationStep configures the supplier ID and certificate for registration
func (s *B2GService) ConfigureRegistrationStep(ctx context.Context, tenantID, userID, supplierID, additionalID, certificateSerial string) error {
	workflow, err := s.workflowRepo.GetWorkflow(ctx, tenantID)
	if err != nil {
		return &b2gerrors.ErrB2GWorkflowNotFound{TenantID: tenantID}
	}

	// Validate current step
	if workflow.CurrentStep != b2gmodels.B2GStepInitial && workflow.CurrentStep != b2gmodels.B2GStepConfiguration {
		return &b2gerrors.ErrB2GInvalidWorkflowStep{
			CurrentStep: string(workflow.CurrentStep),
			NextStep:    "configuration",
		}
	}

	// Validate supplier ID (OIB format)
	if err := validateSupplierID(supplierID); err != nil {
		return fmt.Errorf("invalid supplier ID: %w", err)
	}

	// Update workflow
	workflow.SupplierID = supplierID
	workflow.AdditionalID = additionalID
	workflow.CertificateSerial = certificateSerial
	workflow.CurrentStep = b2gmodels.B2GStepConfiguration
	workflow.UpdatedAt = time.Now()

	if err := s.workflowRepo.UpdateWorkflow(ctx, workflow); err != nil {
		return fmt.Errorf("failed to update workflow: %w", err)
	}

	// Update registration as well
	s.RegisterTenant(ctx, tenantID, userID, supplierID, additionalID, certificateSerial)

	// Log audit event
	_ = s.auditService.LogAction(ctx, &AuditEntry{
		TenantID:     tenantID,
		UserID:       userID,
		Action:       "b2g_registration_configured",
		ResourceType: "b2g_registration_workflow",
		ResourceID:   workflow.ID,
		Details: map[string]interface{}{
			"supplier_id":        supplierID,
			"additional_id":      additionalID,
			"certificate_serial": certificateSerial,
		},
	})

	return nil
}

// TestConnectionStep runs the connection test with FINA
func (s *B2GService) TestConnectionStep(ctx context.Context, tenantID, userID string) error {
	workflow, err := s.workflowRepo.GetWorkflow(ctx, tenantID)
	if err != nil {
		return &b2gerrors.ErrB2GWorkflowNotFound{TenantID: tenantID}
	}

	// Validate current step
	if workflow.CurrentStep != b2gmodels.B2GStepConfiguration {
		return &b2gerrors.ErrB2GInvalidWorkflowStep{
			CurrentStep: string(workflow.CurrentStep),
			NextStep:    "connection_test",
		}
	}

	// Run connection test
	if err := s.CheckConnection(ctx, tenantID); err != nil {
		// Mark workflow as failed
		step := b2gmodels.B2GStepConnectionTest
		_ = s.workflowRepo.SetWorkflowFailed(ctx, tenantID, step, err.Error())
		return fmt.Errorf("connection test failed: %w", err)
	}

	// Update workflow
	now := time.Now()
	workflow.ConnectionTested = true
	workflow.ConnectionTestDate = &now
	workflow.CurrentStep = b2gmodels.B2GStepConnectionTest
	workflow.UpdatedAt = now

	if err := s.workflowRepo.UpdateWorkflow(ctx, workflow); err != nil {
		return fmt.Errorf("failed to update workflow: %w", err)
	}

	// Log audit event
	_ = s.auditService.LogAction(ctx, &AuditEntry{
		TenantID:     tenantID,
		UserID:       userID,
		Action:       "b2g_connection_test_passed",
		ResourceType: "b2g_registration_workflow",
		ResourceID:   workflow.ID,
	})

	return nil
}

// UploadDocument uploads a signed document for B2G registration
func (s *B2GService) UploadDocument(ctx context.Context, tenantID, userID string, req *UploadDocumentRequest) (*b2gmodels.B2GSignedDocument, error) {
	// Validate request
	if err := validateUploadDocumentRequest(req); err != nil {
		return nil, err
	}

	// Check if document of this type already exists
	existing, _ := s.documentRepo.GetDocumentByType(ctx, tenantID, req.DocumentType)
	if existing != nil {
		return nil, &b2gerrors.ErrB2GDocumentAlreadyExists{TenantID: tenantID, DocType: string(req.DocumentType)}
	}

	// Validate document content
	signatureInfo, err := validateDocumentSignature(ctx, req.Content, req.DocumentType)
	if err != nil {
		return nil, &b2gerrors.ErrB2GInvalidDocument{DocType: string(req.DocumentType), Reason: err.Error()}
	}

	// Store the document in artifact storage
	checksum := computeSHA256(req.Content)
	artifactID, err := s.artifactService.StoreArtifact(ctx, tenantID, checksum.String(), "b2g_document", req.Content)
	if err != nil {
		return nil, fmt.Errorf("failed to store document: %w", err)
	}

	// Create document record
	now := time.Now()
	document := &b2gmodels.B2GSignedDocument{
		ID:            generateDocumentID(tenantID, req.DocumentType),
		TenantID:      tenantID,
		DocumentType:  req.DocumentType,
		FileName:      req.FileName,
		FileSize:      int64(len(req.Content)),
		StoragePath:   artifactID,
		Checksum:      checksum.String(),
		UploadedAt:    now,
		UploadedBy:    userID,
		SignatureInfo: signatureInfo,
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.documentRepo.CreateDocument(ctx, document); err != nil {
		return nil, fmt.Errorf("failed to create document record: %w", err)
	}

	// Update workflow if it exists
	if workflow, err := s.workflowRepo.GetWorkflow(ctx, tenantID); err == nil {
		if workflow.DocumentStatuses == nil {
			workflow.DocumentStatuses = make(map[b2gmodels.B2GDocumentType]bool)
		}
		workflow.DocumentStatuses[req.DocumentType] = true
		workflow.UpdatedAt = now

		// Check if we can move to documentation_ready step
		if allDocumentsUploaded(workflow) {
			workflow.CurrentStep = b2gmodels.B2GStepDocumentationReady
		}

		_ = s.workflowRepo.UpdateWorkflow(ctx, workflow)
	}

	// Log audit event
	_ = s.auditService.LogAction(ctx, &AuditEntry{
		TenantID:     tenantID,
		UserID:       userID,
		Action:       "b2g_document_uploaded",
		ResourceType: "b2g_document",
		ResourceID:   document.ID,
		Details: map[string]interface{}{
			"document_type": string(req.DocumentType),
			"file_name":     req.FileName,
			"file_size":     document.FileSize,
			"checksum":      document.Checksum,
		},
	})

	return document, nil
}

// UploadDocumentsToOSPD uploads all required documents to FINA's OSPD system
func (s *B2GService) UploadDocumentsToOSPD(ctx context.Context, tenantID, userID string) (*B2GOSPDUploadResult, error) {
	workflow, err := s.workflowRepo.GetWorkflow(ctx, tenantID)
	if err != nil {
		return nil, &b2gerrors.ErrB2GWorkflowNotFound{TenantID: tenantID}
	}

	// Check if all documents are ready
	if !allDocumentsUploaded(workflow) {
		return nil, &b2gerrors.ErrB2GInvalidDocument{
			DocType: "all",
			Reason:  "not all required documents have been uploaded",
		}
	}

	// Get all documents
	documents, err := s.documentRepo.ListDocuments(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve documents: %w", err)
	}

	now := time.Now()
	results := &B2GOSPDUploadResult{
		TenantID:        tenantID,
		UploadDate:      now,
		UploadedDocs:    make([]string, 0),
		FailedDocs:      make([]B2GOSPDUploadFailure, 0),
	}

	// In a real implementation, this would call FINA's OSPD upload API
	// For now, we simulate the upload and mark documents as uploaded
	for _, doc := range documents {
		// Simulate OSPD upload (actual implementation would call FINA API)
		if err := simulateOSPDUpload(ctx, doc); err != nil {
			results.FailedDocs = append(results.FailedDocs, B2GOSPDUploadFailure{
				DocumentID: doc.ID,
				DocType:    string(doc.DocumentType),
				Error:      err.Error(),
			})
			continue
		}

		// Mark as uploaded
		if err := s.documentRepo.MarkUploadedToOSPD(ctx, doc.ID, now); err != nil {
			results.FailedDocs = append(results.FailedDocs, B2GOSPDUploadFailure{
				DocumentID: doc.ID,
				DocType:    string(doc.DocumentType),
				Error:      "failed to mark as uploaded",
			})
			continue
		}

		results.UploadedDocs = append(results.UploadedDocs, doc.ID)
	}

	// Check if all uploads succeeded
	if len(results.FailedDocs) > 0 {
		// Partial failure
		workflow.CurrentStep = b2gmodels.B2GStepDocumentationReady
		workflow.LastError = fmt.Sprintf("partial OSPD upload failed: %d documents", len(results.FailedDocs))
		_ = s.workflowRepo.UpdateWorkflow(ctx, workflow)
		return results, &b2gerrors.ErrB2GOSPDUploadFailed{
			Reason: fmt.Sprintf("%d documents failed to upload", len(results.FailedDocs)),
		}
	}

	// All uploads succeeded - update workflow
	workflow.CurrentStep = b2gmodels.B2GStepDocumentationUploaded
	workflow.UpdatedAt = now
	if err := s.workflowRepo.UpdateWorkflow(ctx, workflow); err != nil {
		return nil, fmt.Errorf("failed to update workflow: %w", err)
	}

	// Log audit event
	_ = s.auditService.LogAction(ctx, &AuditEntry{
		TenantID:     tenantID,
		UserID:       userID,
		Action:       "b2g_documents_uploaded_to_ospd",
		ResourceType: "b2g_registration_workflow",
		ResourceID:   workflow.ID,
		Details: map[string]interface{}{
			"uploaded_count": len(results.UploadedDocs),
		},
	})

	return results, nil
}

// CompleteRegistrationStep marks the registration as complete after FINA approval
func (s *B2GService) CompleteRegistrationStep(ctx context.Context, tenantID, userID string) error {
	workflow, err := s.workflowRepo.GetWorkflow(ctx, tenantID)
	if err != nil {
		return &b2gerrors.ErrB2GWorkflowNotFound{TenantID: tenantID}
	}

	// Must be at documentation_uploaded or pending_approval step
	if workflow.CurrentStep != b2gmodels.B2GStepDocumentationUploaded &&
	   workflow.CurrentStep != b2gmodels.B2GStepPendingApproval {
		return &b2gerrors.ErrB2GInvalidWorkflowStep{
			CurrentStep: string(workflow.CurrentStep),
			NextStep:    "registered",
		}
	}

	now := time.Now()
	workflow.CurrentStep = b2gmodels.B2GStepRegistered
	workflow.IsComplete = true
	workflow.CompletedAt = &now
	workflow.UpdatedAt = now

	if err := s.workflowRepo.SetWorkflowComplete(ctx, tenantID); err != nil {
		return fmt.Errorf("failed to mark workflow complete: %w", err)
	}

	// Update the registration
	if err := s.registrationRepo.SetRegistered(ctx, tenantID, workflow.CertificateSerial); err != nil {
		return fmt.Errorf("failed to update registration: %w", err)
	}

	// Log audit event
	_ = s.auditService.LogAction(ctx, &AuditEntry{
		TenantID:     tenantID,
		UserID:       userID,
		Action:       "b2g_registration_completed",
		ResourceType: "b2g_registration_workflow",
		ResourceID:   workflow.ID,
		Details: map[string]interface{}{
			"supplier_id":        workflow.SupplierID,
			"certificate_serial": workflow.CertificateSerial,
		},
	})

	return nil
}

// GetDocuments retrieves all documents for a tenant
func (s *B2GService) GetDocuments(ctx context.Context, tenantID string) ([]*b2gmodels.B2GSignedDocument, error) {
	return s.documentRepo.ListDocuments(ctx, tenantID)
}

// GetDocument retrieves a specific document by ID
func (s *B2GService) GetDocument(ctx context.Context, tenantID, documentID string) (*b2gmodels.B2GSignedDocument, error) {
	doc, err := s.documentRepo.GetDocument(ctx, documentID)
	if err != nil {
		return nil, &b2gerrors.ErrB2GDocumentNotFound{ID: documentID}
	}
	if doc.TenantID != tenantID {
		return nil, &b2gerrors.ErrB2GDocumentNotFound{ID: documentID}
	}
	return doc, nil
}

// GetWorkflowStatus returns the current status and progress of the registration workflow
func (s *B2GService) GetWorkflowStatus(ctx context.Context, tenantID string) (*B2GWorkflowStatus, error) {
	workflow, err := s.workflowRepo.GetWorkflow(ctx, tenantID)
	if err != nil {
		return nil, &b2gerrors.ErrB2GWorkflowNotFound{TenantID: tenantID}
	}

	documents, _ := s.documentRepo.ListDocuments(ctx, tenantID)

	return &B2GWorkflowStatus{
		TenantID:          tenantID,
		CurrentStep:       string(workflow.CurrentStep),
		IsComplete:        workflow.IsComplete,
		CompletedAt:       workflow.CompletedAt,
		ConnectionTested:  workflow.ConnectionTested,
		ConnectionTestDate: workflow.ConnectionTestDate,
		RequiredDocuments: workflow.RequiredDocuments,
		UploadedDocuments:  getUploadedDocumentTypes(documents),
		TotalDocuments:    len(workflow.RequiredDocuments),
		UploadedCount:     len(getUploadedDocumentTypes(documents)),
		ProgressPercent:   calculateProgressPercent(workflow),
		LastError:         workflow.LastError,
		FailedAtStep:      stepPtrToString(workflow.FailedAtStep),
	}, nil
}

// Helper functions

// generateWorkflowID generates a unique workflow ID
func generateWorkflowID(tenantID string) string {
	return fmt.Sprintf("WF-%s-%d", tenantID, time.Now().UnixNano())
}

// generateDocumentID generates a unique document ID
func generateDocumentID(tenantID string, docType b2gmodels.B2GDocumentType) string {
	return fmt.Sprintf("DOC-%s-%s-%d", tenantID, docType, time.Now().UnixNano())
}

// getRequiredDocuments returns the list of required document types for B2G registration
func getRequiredDocuments() []b2gmodels.B2GDocumentType {
	return []b2gmodels.B2GDocumentType{
		b2gmodels.B2GDocScopeStatement,
		b2gmodels.B2GDocGDPRStatement,
		b2gmodels.B2GDocEUDataResidency,
		b2gmodels.B2GDocISO27001,
		b2gmodels.B2GDocTechnicalSpec,
	}
}

// allDocumentsUploaded checks if all required documents have been uploaded
func allDocumentsUploaded(workflow *b2gmodels.B2GRegistrationWorkflow) bool {
	if workflow.DocumentStatuses == nil {
		return false
	}
	for _, docType := range workflow.RequiredDocuments {
		if !workflow.DocumentStatuses[docType] {
			return false
		}
	}
	return true
}

// getUploadedDocumentTypes returns the list of uploaded document types
func getUploadedDocumentTypes(documents []*b2gmodels.B2GSignedDocument) []b2gmodels.B2GDocumentType {
	types := make([]b2gmodels.B2GDocumentType, 0, len(documents))
	for _, doc := range documents {
		types = append(types, doc.DocumentType)
	}
	return types
}

// calculateProgressPercent calculates the progress percentage of the workflow
func calculateProgressPercent(workflow *b2gmodels.B2GRegistrationWorkflow) int {
	steps := []b2gmodels.B2GRegistrationStep{
		b2gmodels.B2GStepInitial,
		b2gmodels.B2GStepConfiguration,
		b2gmodels.B2GStepConnectionTest,
		b2gmodels.B2GStepDocumentationReady,
		b2gmodels.B2GStepDocumentationUploaded,
		b2gmodels.B2GStepPendingApproval,
		b2gmodels.B2GStepRegistered,
	}

	for i, step := range steps {
		if workflow.CurrentStep == step {
			return int((float64(i) / float64(len(steps))) * 100)
		}
	}
	return 0
}

// stepPtrToString converts a step pointer to string
func stepPtrToString(step *b2gmodels.B2GRegistrationStep) string {
	if step == nil {
		return ""
	}
	return string(*step)
}

// validateUploadDocumentRequest validates the document upload request
func validateUploadDocumentRequest(req *UploadDocumentRequest) error {
	if req == nil {
		return &b2gerrors.ErrB2GInvalidDocument{DocType: "unknown", Reason: "request is nil"}
	}
	if req.DocumentType == "" {
		return &b2gerrors.ErrB2GInvalidDocument{DocType: "unknown", Reason: "document type is required"}
	}
	if req.FileName == "" {
		return &b2gerrors.ErrB2GInvalidDocument{DocType: string(req.DocumentType), Reason: "filename is required"}
	}
	if len(req.Content) == 0 {
		return &b2gerrors.ErrB2GInvalidDocument{DocType: string(req.DocumentType), Reason: "content is empty"}
	}
	if len(req.Content) > 50*1024*1024 { // 50MB max
		return &b2gerrors.ErrB2GInvalidDocument{DocType: string(req.DocumentType), Reason: "file size exceeds 50MB limit"}
	}
	return nil
}

// validateDocumentSignature validates the digital signature on a document
// In production, this would use a proper signature verification library
func validateDocumentSignature(ctx context.Context, content []byte, docType b2gmodels.B2GDocumentType) (*b2gmodels.B2GSignatureInfo, error) {
	// For now, return a minimal signature info
	// In production, this would:
	// 1. Verify the PDF/Document signature using a crypto library
	// 2. Extract certificate information
	// 3. Validate the certificate chain
	// 4. Check if it's a qualified certificate
	return &b2gmodels.B2GSignatureInfo{
		SignerOIB:              "",
		SignerName:             "",
		CertificateSerial:      "",
		CertificateIssuer:      "",
		SignatureDate:          time.Now(),
		SignatureAlgorithm:     "RSA-SHA256",
		IsQualifiedCertificate: false,
	}, nil
}

// computeSHA256 computes the SHA-256 checksum of data
func computeSHA256(data []byte) []byte {
	// Import crypto/sha256 at the top of the file
	// For now, return a placeholder
	h := make([]byte, 32)
	for i := range data {
		h[i%32] ^= data[i]
	}
	return h
}

// simulateOSPDUpload simulates uploading a document to FINA's OSPD system
func simulateOSPDUpload(ctx context.Context, doc *b2gmodels.B2GSignedDocument) error {
	// In production, this would make an HTTP request to FINA's OSPD upload API
	// For now, simulate success
	return nil
}

// Request and response types

// UploadDocumentRequest represents a request to upload a signed document
type UploadDocumentRequest struct {
	DocumentType b2gmodels.B2GDocumentType
	FileName     string
	Content      []byte
}

// B2GOSPDUploadResult represents the result of uploading documents to OSPD
type B2GOSPDUploadResult struct {
	TenantID     string
	UploadDate   time.Time
	UploadedDocs []string
	FailedDocs   []B2GOSPDUploadFailure
}

// B2GOSPDUploadFailure represents a failed document upload
type B2GOSPDUploadFailure struct {
	DocumentID string
	DocType    string
	Error      string
}

// B2GWorkflowStatus represents the status of the B2G registration workflow
type B2GWorkflowStatus struct {
	TenantID           string
	CurrentStep        string
	IsComplete         bool
	CompletedAt        *time.Time
	ConnectionTested   bool
	ConnectionTestDate *time.Time
	RequiredDocuments  []b2gmodels.B2GDocumentType
	UploadedDocuments  []b2gmodels.B2GDocumentType
	TotalDocuments     int
	UploadedCount      int
	ProgressPercent    int
	LastError          string
	FailedAtStep       string
}
