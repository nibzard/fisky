package errors

import "fmt"

// ExportError represents an error in export operations.
type ExportError struct {
	TenantID  string
	Operation string
	Err       error
}

// NewExportError creates a new ExportError.
func NewExportError(tenantID, operation string, err error) *ExportError {
	return &ExportError{
		TenantID:  tenantID,
		Operation: operation,
		Err:       err,
	}
}

func (e *ExportError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("export error (tenant=%s, op=%s): %s", e.TenantID, e.Operation, e.Err.Error())
	}
	return fmt.Sprintf("export error (tenant=%s, op=%s)", e.TenantID, e.Operation)
}

func (e *ExportError) Unwrap() error {
	return e.Err
}

// Predefined export errors
var (
	ErrExportNotFound      = fmt.Errorf("export not found")
	ErrExportExpired       = fmt.Errorf("export has expired")
	ErrExportAlreadyExists = fmt.Errorf("export already exists")
	ErrExportInProgress    = fmt.Errorf("export already in progress")
	ErrExportFailed        = fmt.Errorf("export generation failed")
	ErrInvalidPeriod       = fmt.Errorf("invalid period format")
	ErrInvalidDateRange    = fmt.Errorf("invalid date range")
	ErrNoDataInPeriod      = fmt.Errorf("no data found for the specified period")
)

// NewExportNotFoundError creates an error for export not found.
func NewExportNotFoundError(exportID string) error {
	return &ExportError{
		Operation: "retrieve",
		Err:       fmt.Errorf("%w: %s", ErrExportNotFound, exportID),
	}
}

// NewExportExpiredError creates an error for expired export.
func NewExportExpiredError(exportID string) error {
	return &ExportError{
		Operation: "retrieve",
		Err:       fmt.Errorf("%w: %s", ErrExportExpired, exportID),
	}
}
