package errors

import "fmt"

// ErrDataResidencyViolation is returned when a data residency policy is violated.
type ErrDataResidencyViolation struct {
	Target string
	Reason string
}

func (e *ErrDataResidencyViolation) Error() string {
	return fmt.Sprintf("data residency violation for %s: %s", e.Target, e.Reason)
}

// NewDataResidencyViolation creates a data residency violation error.
func NewDataResidencyViolation(target, reason string) *ErrDataResidencyViolation {
	return &ErrDataResidencyViolation{
		Target: target,
		Reason: reason,
	}
}

// ErrAIResidencyViolation is returned when an AI residency policy is violated.
type ErrAIResidencyViolation struct {
	Provider string
	Reason   string
}

func (e *ErrAIResidencyViolation) Error() string {
	return fmt.Sprintf("AI residency violation for provider '%s': %s", e.Provider, e.Reason)
}

// NewAIResidencyViolation creates an AI residency violation error.
func NewAIResidencyViolation(provider, reason string) *ErrAIResidencyViolation {
	return &ErrAIResidencyViolation{
		Provider: provider,
		Reason:   reason,
	}
}
