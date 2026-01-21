package errors

import "fmt"

var (
	// Bank account errors
	ErrBankAccountNotFound = New(ErrorCodeNotFound, "bank account not found", "")
	ErrBankAccountAlreadyLinked = New(ErrorCodeConflict, "bank account already linked", "")
	ErrBankAccountAccessDenied = New(ErrorCodeForbidden, "access denied to bank account", "")
	ErrBankAccountInactive = New(ErrorCodeConflict, "bank account is inactive", "")

	// Bank statement errors
	ErrStatementNotFound      = New(ErrorCodeNotFound, "bank statement not found", "")
	ErrStatementInvalidFormat = New(ErrorCodeInvalid, "invalid statement format", "")
	ErrStatementParseFailed   = New(ErrorCodeInvalid, "failed to parse statement", "")
	ErrStatementEmpty         = New(ErrorCodeInvalid, "statement contains no transactions", "")
	ErrStatementDuplicate     = New(ErrorCodeConflict, "duplicate statement", "")

	// Bank transaction errors
	ErrTransactionNotFound = New(ErrorCodeNotFound, "bank transaction not found", "")
	ErrTransactionAlreadyMatched = New(ErrorCodeConflict, "transaction already matched", "")
)

// NewBankAccountNotFoundError creates an error for a missing bank account
func NewBankAccountNotFoundError(id string) *Error {
	return &Error{
		Code:    ErrorCodeNotFound,
		Message: "bank account not found",
		Details: map[string]interface{}{"bank_account_id": id},
	}
}

// NewStatementValidationError creates an error for statement validation failures
func NewStatementValidationError(field, reason string) *Error {
	return &Error{
		Code:    ErrorCodeInvalid,
		Message: fmt.Sprintf("statement validation failed: %s", reason),
		Details: map[string]interface{}{"field": field},
	}
}

// NewStatementParseError creates an error for statement parsing failures
func NewStatementParseError(format string, err error) *Error {
	return &Error{
		Code:    ErrorCodeInvalid,
		Message: fmt.Sprintf("failed to parse %s statement", format),
		Details: map[string]interface{}{"format": format, "error": err.Error()},
	}
}

// NewTransactionValidationError creates an error for transaction validation failures
func NewTransactionValidationError(field, reason string) *Error {
	return &Error{
		Code:    ErrorCodeInvalid,
		Message: fmt.Sprintf("transaction validation failed: %s", reason),
		Details: map[string]interface{}{"field": field},
	}
}

// NewStatementDuplicateError creates an error when a duplicate statement is detected
func NewStatementDuplicateError(statementID string) *Error {
	return &Error{
		Code:    ErrorCodeConflict,
		Message: "statement has already been ingested",
		Details: map[string]interface{}{"statement_id": statementID},
	}
}
