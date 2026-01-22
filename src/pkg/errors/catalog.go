package errors

import (
	"errors"
	"fmt"
)

var (
	// Catalog/Product errors
	ErrProductNotFound      = errors.New("product not found")
	ErrProductInactive      = errors.New("product is inactive")
	ErrProductDeleted       = errors.New("product is deleted")
	ErrProductExists        = errors.New("product with this code already exists")
	ErrInvalidProductID     = errors.New("invalid product ID")
	ErrInvalidKPDCode       = errors.New("KPD code must be 6 digits")
	ErrInvalidVATRate       = errors.New("VAT rate must be between 0 and 100")
	ErrProductNameRequired  = errors.New("product name is required")
	ErrProductKPDRequired   = errors.New("KPD code is required for catalog items")
	ErrInvalidProductType   = errors.New("invalid product type")
	ErrInvalidCurrency      = errors.New("invalid currency code")
)

// ProductError wraps an error with product context
type ProductError struct {
	Err       error
	ProductID string
	TenantID  string
	Context   string
}

func (e *ProductError) Error() string {
	if e.TenantID != "" {
		return fmt.Sprintf("tenant %s product %s: %s: %v", e.TenantID, e.ProductID, e.Context, e.Err)
	}
	return fmt.Sprintf("product %s: %s: %v", e.ProductID, e.Context, e.Err)
}

func (e *ProductError) Unwrap() error {
	return e.Err
}

// NewProductError creates a new product-scoped error
func NewProductError(tenantID, productID, context string, err error) *ProductError {
	return &ProductError{
		TenantID:  tenantID,
		ProductID: productID,
		Context:   context,
		Err:       err,
	}
}

// IsProductError checks if an error is a ProductError
func IsProductError(err error) bool {
	_, ok := err.(*ProductError)
	return ok
}
