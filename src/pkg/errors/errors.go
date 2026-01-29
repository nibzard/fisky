package errors

import (
	"errors"
	"fmt"
	"sync"
)

// Base errors for common error types
var (
	// ErrInvalidInput indicates invalid input was provided
	ErrInvalidInput = errors.New("invalid input")
	// ErrNotFound indicates a resource was not found
	ErrNotFound = errors.New("resource not found")
)

// ErrorCode represents a category of error
type ErrorCode string

const (
	// ErrorCodeNotFound indicates a resource was not found
	ErrorCodeNotFound ErrorCode = "NOT_FOUND"
	// ErrorCodeInvalid indicates invalid input or validation failure
	ErrorCodeInvalid ErrorCode = "INVALID"
	// ErrorCodeConflict indicates a conflict with existing state
	ErrorCodeConflict ErrorCode = "CONFLICT"
	// ErrorCodeForbidden indicates access is forbidden
	ErrorCodeForbidden ErrorCode = "FORBIDDEN"
	// ErrorCodeUnauthorized indicates authentication is required or failed
	ErrorCodeUnauthorized ErrorCode = "UNAUTHORIZED"
	// ErrorCodeInternal indicates an internal server error
	ErrorCodeInternal ErrorCode = "INTERNAL"
	// ErrorCodeAlreadyExists indicates a resource already exists
	ErrorCodeAlreadyExists ErrorCode = "ALREADY_EXISTS"
	// ErrorCodeFailed indicates an operation failed
	ErrorCodeFailed ErrorCode = "FAILED"
	// ErrorCodeRequired indicates a required value is missing
	ErrorCodeRequired ErrorCode = "REQUIRED"
	// ErrorCodeTimeout indicates a timeout occurred
	ErrorCodeTimeout ErrorCode = "TIMEOUT"
	// ErrorCodeRateLimited indicates rate limit was exceeded
	ErrorCodeRateLimited ErrorCode = "RATE_LIMITED"
)

// Error is the core error type that provides structured error information
type Error struct {
	Code    ErrorCode
	Message string
	Details map[string]interface{}
	cause   error
}

// Error returns the error message
func (e *Error) Error() string {
	if e.Message == "" {
		return string(e.Code)
	}
	return e.Message
}

// Unwrap returns the underlying cause
func (e *Error) Unwrap() error {
	return e.cause
}

// With returns a new error with additional details
func (e *Error) With(key string, value interface{}) *Error {
	if e.Details == nil {
		e.Details = make(map[string]interface{})
	}
	e.Details[key] = value
	return e
}

// WithCause returns a new error with an underlying cause
func (e *Error) WithCause(cause error) *Error {
	newErr := &Error{
		Code:    e.Code,
		Message: e.Message,
		Details: e.Details,
		cause:   cause,
	}
	return newErr
}

// New creates a new Error with the given code, message, and details
func New(code ErrorCode, message, details string) *Error {
	e := &Error{
		Code:    code,
		Message: message,
	}
	if details != "" {
		e.Details = map[string]interface{}{"details": details}
	}
	return e
}

// errorRegistry maintains a mapping between Error instances and their base errors for Is/As checks
var (
	errorRegistry     = make(map[error]error)
	errorRegistryLock sync.RWMutex
)

// registerError associates an error with its base for Is/As compatibility
func registerError(err, base error) {
	errorRegistryLock.Lock()
	defer errorRegistryLock.Unlock()
	errorRegistry[err] = base
}

// getBaseError returns the base error for a given error
func getBaseError(err error) (error, bool) {
	errorRegistryLock.RLock()
	defer errorRegistryLock.RUnlock()
	base, ok := errorRegistry[err]
	return base, ok
}

// Is checks if err is equivalent to target using the error registry
func Is(err, target error) bool {
	if err == nil || target == nil {
		return err == target
	}
	if base, ok := getBaseError(err); ok {
		return base == target
	}
	return false
}

// BusinessError wraps an error with a business error code and message
type BusinessError struct {
	Code    string
	Message string
	cause   error
}

// Error returns the error message
func (e *BusinessError) Error() string {
	return e.Message
}

// Unwrap returns the underlying cause
func (e *BusinessError) Unwrap() error {
	return e.cause
}

// NewBusinessError creates a new business error with the given code and message
func NewBusinessError(code, message string) *BusinessError {
	return &BusinessError{
		Code:    code,
		Message: message,
	}
}

// Newf creates a new formatted error with the given code and format string
func Newf(code ErrorCode, format string, args ...interface{}) *Error {
	return &Error{
		Code:    code,
		Message: fmt.Sprintf(format, args...),
	}
}

// Wrap wraps an existing error with additional context
func Wrap(err error, code ErrorCode, message string) *Error {
	if err == nil {
		return nil
	}
	return &Error{
		Code:    code,
		Message: message,
		cause:   err,
	}
}

// Wrapf wraps an existing error with a formatted message
func Wrapf(err error, code ErrorCode, format string, args ...interface{}) *Error {
	if err == nil {
		return nil
	}
	return &Error{
		Code:    code,
		Message: fmt.Sprintf(format, args...),
		cause:   err,
	}
}

// GetCode extracts the ErrorCode from an error if it's an *Error
func GetCode(err error) ErrorCode {
	if err == nil {
		return ""
	}
	if e, ok := err.(*Error); ok {
		return e.Code
	}
	return ErrorCodeInternal
}

// GetDetails extracts the Details map from an error if it's an *Error
func GetDetails(err error) map[string]interface{} {
	if err == nil {
		return nil
	}
	if e, ok := err.(*Error); ok {
		return e.Details
	}
	return nil
}
