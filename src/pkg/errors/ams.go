package errors

import (
	"fmt"
)

// ErrAMSLookup represents an error during AMS lookup
type ErrAMSLookup struct {
	OIB     string
	Message string
}

func (e *ErrAMSLookup) Error() string {
	return fmt.Sprintf("AMS lookup failed for OIB '%s': %s", e.OIB, e.Message)
}

// NewAMSLookupError creates a new AMS lookup error
func NewAMSLookupError(oib, message string) *ErrAMSLookup {
	return &ErrAMSLookup{
		OIB:     oib,
		Message: message,
	}
}

// ErrAMSNotFound represents an error when a participant is not found in AMS
type ErrAMSNotFound struct {
	OIB string
}

func (e *ErrAMSNotFound) Error() string {
	return fmt.Sprintf("participant not found in AMS for OIB: %s", e.OIB)
}

// NewAMSNotFoundError creates a new AMS not found error
func NewAMSNotFoundError(oib string) *ErrAMSNotFound {
	return &ErrAMSNotFound{
		OIB: oib,
	}
}

// ErrAMSInvalidIdentifier represents an error for invalid participant identifiers
type ErrAMSInvalidIdentifier struct {
	Identifier string
	Reason     string
}

func (e *ErrAMSInvalidIdentifier) Error() string {
	return fmt.Sprintf("invalid participant identifier '%s': %s", e.Identifier, e.Reason)
}

// NewAMSInvalidIdentifierError creates a new invalid identifier error
func NewAMSInvalidIdentifierError(identifier, reason string) *ErrAMSInvalidIdentifier {
	return &ErrAMSInvalidIdentifier{
		Identifier: identifier,
		Reason:     reason,
	}
}

// ErrAMSDNSQuery represents an error during DNS query
type ErrAMSDNSQuery struct {
	QueryName string
	Message   string
}

func (e *ErrAMSDNSQuery) Error() string {
	return fmt.Sprintf("DNS query failed for '%s': %s", e.QueryName, e.Message)
}

// NewAMSDNSQueryError creates a new DNS query error
func NewAMSDNSQueryError(queryName, message string) *ErrAMSDNSQuery {
	return &ErrAMSDNSQuery{
		QueryName: queryName,
		Message:   message,
	}
}

// ErrAMSInvalidResponse represents an error when the AMS response is invalid
type ErrAMSInvalidResponse struct {
	Message string
}

func (e *ErrAMSInvalidResponse) Error() string {
	return fmt.Sprintf("invalid AMS response: %s", e.Message)
}

// NewAMSInvalidResponseError creates a new invalid response error
func NewAMSInvalidResponseError(message string) *ErrAMSInvalidResponse {
	return &ErrAMSInvalidResponse{
		Message: message,
	}
}
