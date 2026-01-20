package ubl

import (
	"encoding/xml"
	"fmt"
	"time"

	"fisky/src/internal/models"
)

// UBLApplicationResponse represents a UBL 2.1 ApplicationResponse document.
// This is sent back to the invoice sender to communicate acceptance or rejection.
type UBLApplicationResponse struct {
	XMLName           xml.Name `xml:"ApplicationResponse"`
	XMLNS             string   `xml:"xmlns,attr"`
	CustomizationID   string   `xml:"CustomizationID"`
	ProfileID         string   `xml:"ProfileID"`
	ID                string   `xml:"ID"`
	IssueDate         string   `xml:"IssueDate"`
	IssueTime         string   `xml:"IssueTime,omitempty"`
	Note              []string `xml:"Note,omitempty"`
	DocumentResponse  DocumentResponse `xml:"DocumentResponse"`
}

// DocumentResponse contains the response to a specific document
type DocumentResponse struct {
	Response                []Response `xml:"Response"`
	DocumentReference       DocumentReference `xml:"DocumentReference"`
	RecipientParty          Party `xml:"RecipientParty"`
	SupplierParty           Party `xml:"SupplierParty,omitempty"`
}

// Response contains the response details
type Response struct {
	Reference               string `xml:"ResponseCode"`
	Reason                  []ResponseReason `xml:"ResponseReason,omitempty"`
	DocumentReference       DocumentReference `xml:"DocumentReference"`
}

// ResponseReason provides details about the response
type ResponseReason struct {
	Code        string `xml:"ResponseReasonCode,omitempty"`
	Description string `xml:"Description,omitempty"`
}

// DocumentReference identifies the document being responded to
type DocumentReference struct {
	ID              string `xml:"ID"`
	DocumentType    string `xml:"DocumentType,omitempty"`
	DocumentTypeCode string `xml:"DocumentTypeCode,omitempty"`
	UUID            string `xml:"UUID,omitempty"`
	IssueDate       string `xml:"IssueDate,omitempty"`
}

// ResponseGenerator generates UBL ApplicationResponse documents
type ResponseGenerator struct {
	customizationID string
	profileID       string
}

// NewResponseGenerator creates a new ApplicationResponse generator
func NewResponseGenerator() *ResponseGenerator {
	return &ResponseGenerator{
		customizationID: "urn:cen.eu:en16931:2017",
		profileID:       "urn:fdc:peppol.eu:2017:poacc:billing:01:1.0",
	}
}

// ResponseParams contains the parameters for generating an ApplicationResponse
type ResponseParams struct {
	// Response ID (unique identifier)
	ResponseID string

	// Original invoice details
	InvoiceID       string
	InvoiceIssueDate string

	// Recipient (us) and Supplier (sender) details
	RecipientParty Party
	SupplierParty  Party

	// Rejection information
	RejectionReason models.RejectionReason
	RejectionNotes  string

	// Original AS4 message tracking
	TrackingIdentifier string
	OriginalMessageID  string

	// Response timestamp
	Timestamp time.Time
}

// GenerateApplicationResponse generates a UBL ApplicationResponse for invoice rejection
func (g *ResponseGenerator) GenerateApplicationResponse(params *ResponseParams) ([]byte, error) {
	if params == nil {
		return nil, fmt.Errorf("response params are required")
	}

	now := params.Timestamp
	if now.IsZero() {
		now = time.Now()
	}

	// Build response code based on rejection reason
	responseCode := params.RejectionReason.ResponseCode()

	// Build response reason
	reasons := []ResponseReason{
		{
			Code:        string(params.RejectionReason),
			Description: params.RejectionReason.Description(),
		},
	}

	// Add custom notes if provided
	if params.RejectionNotes != "" {
		reasons = append(reasons, ResponseReason{
			Description: params.RejectionNotes,
		})
	}

	// Build ApplicationResponse
	appResponse := UBLApplicationResponse{
		XMLNS:           "urn:oasis:names:specification:ubl:schema:xsd:ApplicationResponse-2",
		CustomizationID: g.customizationID,
		ProfileID:       g.profileID,
		ID:              params.ResponseID,
		IssueDate:       now.Format("2006-01-02"),
		IssueTime:       now.Format("15:04:05"),
		DocumentResponse: DocumentResponse{
			Response: []Response{
				{
					Reference: responseCode,
					Reason:    reasons,
					DocumentReference: DocumentReference{
						ID:              params.InvoiceID,
						DocumentType:    "Invoice",
						DocumentTypeCode: "380",
						IssueDate:       params.InvoiceIssueDate,
					},
				},
			},
			DocumentReference: DocumentReference{
				ID:              params.InvoiceID,
				DocumentType:    "Invoice",
				DocumentTypeCode: "380",
				IssueDate:       params.InvoiceIssueDate,
			},
			RecipientParty: params.RecipientParty,
			SupplierParty:  params.supplierParty,
		},
	}

	// Add tracking identifier as a note if provided
	if params.TrackingIdentifier != "" {
		appResponse.Note = append(appResponse.Note,
			fmt.Sprintf("TrackingIdentifier: %s", params.TrackingIdentifier))
	}

	return xml.MarshalIndent(appResponse, "", "  ")
}

// GenerateAcceptanceResponse generates a UBL ApplicationResponse for invoice acceptance
func (g *ResponseGenerator) GenerateAcceptanceResponse(params *ResponseParams) ([]byte, error) {
	if params == nil {
		return nil, fmt.Errorf("response params are required")
	}

	now := params.Timestamp
	if now.IsZero() {
		now = time.Now()
	}

	// Build ApplicationResponse for acceptance
	appResponse := UBLApplicationResponse{
		XMLNS:           "urn:oasis:names:specification:ubl:schema:xsd:ApplicationResponse-2",
		CustomizationID: g.customizationID,
		ProfileID:       g.profileID,
		ID:              params.ResponseID,
		IssueDate:       now.Format("2006-01-02"),
		IssueTime:       now.Format("15:04:05"),
		DocumentResponse: DocumentResponse{
			Response: []Response{
				{
					Reference: "AP", // Accepted - see UNCL 4343
					DocumentReference: DocumentReference{
						ID:              params.InvoiceID,
						DocumentType:    "Invoice",
						DocumentTypeCode: "380",
						IssueDate:       params.InvoiceIssueDate,
					},
				},
			},
			DocumentReference: DocumentReference{
				ID:              params.InvoiceID,
				DocumentType:    "Invoice",
				DocumentTypeCode: "380",
				IssueDate:       params.InvoiceIssueDate,
			},
			RecipientParty: params.RecipientParty,
			SupplierParty:  params.supplierParty,
		},
	}

	// Add tracking identifier as a note if provided
	if params.TrackingIdentifier != "" {
		appResponse.Note = append(appResponse.Note,
			fmt.Sprintf("TrackingIdentifier: %s", params.TrackingIdentifier))
	}

	return xml.MarshalIndent(appResponse, "", "  ")
}

// SetCustomizationID sets a different CustomizationID for the response
func (g *ResponseGenerator) SetCustomizationID(id string) {
	g.customizationID = id
}

// SetProfileID sets a different ProfileID for the response
func (g *ResponseGenerator) SetProfileID(id string) {
	g.profileID = id
}
