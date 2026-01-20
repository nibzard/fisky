package errors

import "fmt"

// IsolationLevel represents the strictness of tenant isolation
type IsolationLevel int

const (
	// IsolationStrict enforces tenant separation at all layers
	// This is the default and recommended level for production
	IsolationStrict IsolationLevel = iota

	// IsolationRowLevel enforces isolation at database row level only
	// Useful for testing but not recommended for production
	IsolationRowLevel
)

// IsolationViolationError represents a security-critical isolation breach
type IsolationViolationError struct {
	AttemptedTenantID string
	ActualTenantID    string
	ResourceType      string
	ResourceID        string
	Context           string
}

func (e *IsolationViolationError) Error() string {
	return fmt.Sprintf(
		"isolation violation: attempted to access %s:%s belonging to tenant %s from tenant %s (context: %s)",
		e.ResourceType,
		e.ResourceID,
		e.ActualTenantID,
		e.AttemptedTenantID,
		e.Context,
	)
}

// NewIsolationViolation creates a new isolation violation error
func NewIsolationViolation(attemptedTenantID, actualTenantID, resourceType, resourceID, context string) *IsolationViolationError {
	return &IsolationViolationError{
		AttemptedTenantID: attemptedTenantID,
		ActualTenantID:    actualTenantID,
		ResourceType:      resourceType,
		ResourceID:        resourceID,
		Context:           context,
	}
}

// IsIsolationViolation checks if an error is an isolation violation
func IsIsolationViolation(err error) bool {
	_, ok := err.(*IsolationViolationError)
	return ok
}
