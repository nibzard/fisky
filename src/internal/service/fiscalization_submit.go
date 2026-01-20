package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"fisky/src/internal/models"
	apperrors "fisky/src/pkg/errors"
)

// FiscalizationClient defines the client interface for submitting fiscalization requests.
type FiscalizationClient interface {
	SubmitIssuer(ctx context.Context, req *models.FiscalizationRequest) (*models.FiscalizationResponse, error)
}

// SubmitIssuerFiscalization submits issuer-side fiscalization and persists the response.
func (s *FiscalizationService) SubmitIssuerFiscalization(
	ctx context.Context,
	invoice *models.Invoice,
	operatorOIB string,
	environment string,
	actorID string,
) (*models.FiscalizationResponse, error) {
	if invoice == nil {
		return nil, fmt.Errorf("invoice is required")
	}
	if s.client == nil {
		return nil, fmt.Errorf("fiscalization client not configured")
	}
	if s.invoiceRepo == nil {
		return nil, fmt.Errorf("invoice repository not configured")
	}
	if s.fiscalizationRepo == nil {
		return nil, fmt.Errorf("fiscalization repository not configured")
	}

	request, err := s.BuildIssuerFiscalizationRequest(ctx, invoice, operatorOIB, environment)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	issuer, isNew, err := s.prepareIssuerRecord(ctx, invoice, request, now)
	if err != nil {
		return nil, err
	}

	if err := invoice.TransitionFiscalizationIssuer(models.FiscalizationStatusSubmitted); err != nil {
		return nil, err
	}
	invoice.UpdatedAt = now

	if err := s.invoiceRepo.Update(ctx, invoice); err != nil {
		return nil, fmt.Errorf("failed to save invoice: %w", err)
	}

	if err := s.saveIssuerRecord(ctx, issuer, isNew); err != nil {
		return nil, err
	}

	response, err := s.client.SubmitIssuer(ctx, request)
	if err != nil {
		s.handleIssuerSubmissionError(ctx, invoice, issuer, request, err, actorID)
		return nil, err
	}

	if err := s.ValidateFiscalizationResponse(response, request.RequestID); err != nil {
		s.handleIssuerSubmissionError(ctx, invoice, issuer, request, err, actorID)
		return nil, err
	}

	issuer.Response = response
	issuer.UpdatedAt = time.Now()
	issuer.LastError = ""
	issuer.PermanentFailure = false

	if response.IsAccepted {
		if err := invoice.TransitionFiscalizationIssuer(models.FiscalizationStatusAccepted); err != nil {
			return nil, err
		}
		issuer.Status = models.FiscalizationStatusAccepted
	} else {
		if err := invoice.TransitionFiscalizationIssuer(models.FiscalizationStatusRejected); err != nil {
			return nil, err
		}
		issuer.Status = models.FiscalizationStatusRejected
		issuer.LastError = response.RejectReason
	}

	invoice.UpdatedAt = time.Now()
	if err := s.invoiceRepo.Update(ctx, invoice); err != nil {
		return nil, fmt.Errorf("failed to save invoice: %w", err)
	}
	if err := s.fiscalizationRepo.UpdateIssuer(ctx, issuer); err != nil {
		return nil, err
	}

	s.logFiscalizationSubmitted(ctx, invoice, request, response, actorID, true, "")
	if response.IsAccepted {
		s.logFiscalizationAccepted(ctx, invoice, response, actorID)
		return response, nil
	}
	s.logFiscalizationRejected(ctx, invoice, response, actorID)

	return response, &apperrors.ErrFiscalizationRejected{
		RequestID:     response.RequestID,
		InvoiceNumber: invoice.InvoiceNumber,
		RejectReason:  response.RejectReason,
		JIR:           response.JIR,
	}
}

func (s *FiscalizationService) prepareIssuerRecord(
	ctx context.Context,
	invoice *models.Invoice,
	request *models.FiscalizationRequest,
	now time.Time,
) (*models.IssuerFiscalization, bool, error) {
	var issuer *models.IssuerFiscalization
	isNew := false

	if invoice.IssuerFiscalizationID != "" {
		var err error
		issuer, err = s.fiscalizationRepo.GetIssuerByID(ctx, invoice.TenantID, invoice.IssuerFiscalizationID)
		if err != nil {
			return nil, false, err
		}
	} else {
		issuer = &models.IssuerFiscalization{
			ID:            generateFiscalizationID(),
			TenantID:      invoice.TenantID,
			InvoiceID:     invoice.ID,
			InvoiceNumber: invoice.InvoiceNumber,
			CreatedAt:     now,
		}
		invoice.IssuerFiscalizationID = issuer.ID
		isNew = true
	}

	issuer.RequestID = request.RequestID
	issuer.Status = models.FiscalizationStatusSubmitted
	issuer.LastAttemptAt = &now
	issuer.AttemptCount++
	issuer.LastError = ""
	issuer.PermanentFailure = false
	issuer.Response = nil
	issuer.UpdatedAt = now

	return issuer, isNew, nil
}

func (s *FiscalizationService) saveIssuerRecord(ctx context.Context, issuer *models.IssuerFiscalization, isNew bool) error {
	if isNew {
		return s.fiscalizationRepo.CreateIssuer(ctx, issuer)
	}
	return s.fiscalizationRepo.UpdateIssuer(ctx, issuer)
}

func (s *FiscalizationService) handleIssuerSubmissionError(
	ctx context.Context,
	invoice *models.Invoice,
	issuer *models.IssuerFiscalization,
	request *models.FiscalizationRequest,
	submitErr error,
	actorID string,
) {
	now := time.Now()
	issuer.LastError = submitErr.Error()
	issuer.UpdatedAt = now
	invoice.UpdatedAt = now

	retryable := isRetryableFiscalizationError(submitErr)
	if retryable {
		issuer.Status = models.FiscalizationStatusRetrying
		_ = invoice.TransitionFiscalizationIssuer(models.FiscalizationStatusRetrying)
	} else {
		issuer.Status = models.FiscalizationStatusRejected
		issuer.PermanentFailure = true
		_ = invoice.TransitionFiscalizationIssuer(models.FiscalizationStatusRejected)
	}

	_ = s.invoiceRepo.Update(ctx, invoice)
	_ = s.fiscalizationRepo.UpdateIssuer(ctx, issuer)

	s.logFiscalizationSubmitted(ctx, invoice, request, nil, actorID, false, submitErr.Error())
}

func isRetryableFiscalizationError(err error) bool {
	var reqFailed *apperrors.ErrFiscalizationRequestFailed
	if errors.As(err, &reqFailed) {
		return reqFailed.IsTransient
	}

	var timeoutErr *apperrors.ErrFiscalizationTimeout
	return errors.As(err, &timeoutErr)
}

func (s *FiscalizationService) logFiscalizationSubmitted(
	ctx context.Context,
	invoice *models.Invoice,
	request *models.FiscalizationRequest,
	response *models.FiscalizationResponse,
	actorID string,
	success bool,
	errorMsg string,
) {
	if s.auditLogger == nil {
		return
	}

	details := map[string]interface{}{
		"invoice_number": invoice.InvoiceNumber,
		"request_id":     request.RequestID,
		"environment":    request.Environment,
		"certificate_id": request.CertificateID,
	}
	if response != nil {
		details["response_id"] = response.ResponseID
		details["fiscalization_id"] = response.FiscalizationID
	}

	entry := &models.AuditLog{
		ActorID:    actorID,
		TenantID:   invoice.TenantID,
		Action:     models.AuditActionFiscalizationSubmitted,
		TargetType: "invoice",
		TargetID:   invoice.ID,
		Success:    success,
		Details:    details,
		Error:      errorMsg,
	}

	_ = s.auditLogger.Log(ctx, entry)
}

func (s *FiscalizationService) logFiscalizationAccepted(
	ctx context.Context,
	invoice *models.Invoice,
	response *models.FiscalizationResponse,
	actorID string,
) {
	if s.auditLogger == nil {
		return
	}

	details := map[string]interface{}{
		"request_id":       response.RequestID,
		"response_id":      response.ResponseID,
		"fiscalization_id": response.FiscalizationID,
		"jir":              response.JIR,
	}

	_ = s.auditLogger.Log(ctx, &models.AuditLog{
		ActorID:    actorID,
		TenantID:   invoice.TenantID,
		Action:     models.AuditActionFiscalizationAccepted,
		TargetType: "invoice",
		TargetID:   invoice.ID,
		Success:    true,
		Details:    details,
	})
}

func (s *FiscalizationService) logFiscalizationRejected(
	ctx context.Context,
	invoice *models.Invoice,
	response *models.FiscalizationResponse,
	actorID string,
) {
	if s.auditLogger == nil {
		return
	}

	details := map[string]interface{}{
		"request_id":       response.RequestID,
		"response_id":      response.ResponseID,
		"fiscalization_id": response.FiscalizationID,
		"jir":              response.JIR,
		"reject_reason":    response.RejectReason,
	}

	_ = s.auditLogger.Log(ctx, &models.AuditLog{
		ActorID:    actorID,
		TenantID:   invoice.TenantID,
		Action:     models.AuditActionFiscalizationRejected,
		TargetType: "invoice",
		TargetID:   invoice.ID,
		Success:    true,
		Details:    details,
	})
}

func generateFiscalizationID() string {
	return fmt.Sprintf("fisc_%d", time.Now().UnixNano())
}
