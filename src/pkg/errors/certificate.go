package errors

import (
	"fmt"
	"time"
)

// Certificate-related errors

// ErrCertificateNotFound is returned when a certificate doesn't exist
type ErrCertificateNotFound struct {
	ID string
}

func (e *ErrCertificateNotFound) Error() string {
	return fmt.Sprintf("certificate not found: %s", e.ID)
}

func (e *ErrCertificateNotFound) Is(target error) bool {
	_, ok := target.(*ErrCertificateNotFound)
	return ok
}

// ErrCertificateExpired is returned when attempting to use an expired certificate
type ErrCertificateExpired struct {
	ID        string
	NotAfter  time.Time
	TimeUntil time.Duration
}

func (e *ErrCertificateExpired) Error() string {
	return fmt.Sprintf("certificate expired: %s (expired on %s)", e.ID, e.NotAfter.Format(time.RFC3339))
}

func (e *ErrCertificateExpired) Is(target error) bool {
	_, ok := target.(*ErrCertificateExpired)
	return ok
}

// ErrCertificateNotYetValid is returned when attempting to use a certificate before its valid date
type ErrCertificateNotYetValid struct {
	ID        string
	NotBefore time.Time
	ValidFrom time.Duration
}

func (e *ErrCertificateNotYetValid) Error() string {
	return fmt.Sprintf("certificate not yet valid: %s (valid from %s)", e.ID, e.NotBefore.Format(time.RFC3339))
}

func (e *ErrCertificateNotYetValid) Is(target error) bool {
	_, ok := target.(*ErrCertificateNotYetValid)
	return ok
}

// ErrCertificateRevoked is returned when attempting to use a revoked certificate
type ErrCertificateRevoked struct {
	ID          string
	RevokedAt   time.Time
	RevokeReason *string
}

func (e *ErrCertificateRevoked) Error() string {
	if e.RevokeReason != nil {
		return fmt.Sprintf("certificate revoked: %s (reason: %s)", e.ID, *e.RevokeReason)
	}
	return fmt.Sprintf("certificate revoked: %s", e.ID)
}

func (e *ErrCertificateRevoked) Is(target error) bool {
	_, ok := target.(*ErrCertificateRevoked)
	return ok
}

// ErrCertificateInactive is returned when attempting to use a certificate that is not active
type ErrCertificateInactive struct {
	ID     string
	Status string
}

func (e *ErrCertificateInactive) Error() string {
	return fmt.Sprintf("certificate is not active: %s (status: %s)", e.ID, e.Status)
}

func (e *ErrCertificateInactive) Is(target error) bool {
	_, ok := target.(*ErrCertificateInactive)
	return ok
}

// ErrInvalidCertificateType is returned when the certificate type is incorrect for the operation
type ErrInvalidCertificateType struct {
	ID           string
	ExpectedType string
	ActualType   string
}

func (e *ErrInvalidCertificateType) Error() string {
	return fmt.Sprintf("invalid certificate type for %s: expected %s, got %s", e.ID, e.ExpectedType, e.ActualType)
}

func (e *ErrInvalidCertificateType) Is(target error) bool {
	_, ok := target.(*ErrInvalidCertificateType)
	return ok
}

// ErrCertificateMissingOIB is returned when a fiscalization certificate doesn't have OIB in DN
type ErrCertificateMissingOIB struct {
	ID string
}

func (e *ErrCertificateMissingOIB) Error() string {
	return fmt.Sprintf("fiscalization certificate missing OIB in subject DN: %s", e.ID)
}

func (e *ErrCertificateMissingOIB) Is(target error) bool {
	_, ok := target.(*ErrCertificateMissingOIB)
	return ok
}

// ErrCertificateKeyMismatch is returned when the key doesn't match the certificate
type ErrCertificateKeyMismatch struct {
	CertificateID string
	KeyID         string
}

func (e *ErrCertificateKeyMismatch) Error() string {
	return fmt.Sprintf("key does not match certificate: cert %s, key %s", e.CertificateID, e.KeyID)
}

func (e *ErrCertificateKeyMismatch) Is(target error) bool {
	_, ok := target.(*ErrCertificateKeyMismatch)
	return ok
}

// ErrCertificateStorageFailed is returned when certificate storage operation fails
type ErrCertificateStorageFailed struct {
	Operation string
	StorageType string
	Reason     string
}

func (e *ErrCertificateStorageFailed) Error() string {
	return fmt.Sprintf("certificate storage failed for %s on %s: %s", e.Operation, e.StorageType, e.Reason)
}

func (e *ErrCertificateStorageFailed) Is(target error) bool {
	_, ok := target.(*ErrCertificateStorageFailed)
	return ok
}

// ErrCertificateRotationInProgress is returned when rotation is already in progress
type ErrCertificateRotationInProgress struct {
	ID string
}

func (e *ErrCertificateRotationInProgress) Error() string {
	return fmt.Sprintf("certificate rotation already in progress: %s", e.ID)
}

func (e *ErrCertificateRotationInProgress) Is(target error) bool {
	_, ok := target.(*ErrCertificateRotationInProgress)
	return ok
}

// ErrCertificateUntrustedIssuer is returned when certificate is issued by untrusted CA
type ErrCertificateUntrustedIssuer struct {
	ID          string
	Issuer      string
	TrustedList []string
}

func (e *ErrCertificateUntrustedIssuer) Error() string {
	return fmt.Sprintf("certificate issued by untrusted CA: %s issued by %s", e.ID, e.Issuer)
}

func (e *ErrCertificateUntrustedIssuer) Is(target error) bool {
	_, ok := target.(*ErrCertificateUntrustedIssuer)
	return ok
}

// ErrCertificateNearExpiry is returned when certificate is nearing expiry (warning, not error)
type ErrCertificateNearExpiry struct {
	ID              string
	NotAfter        time.Time
	TimeUntilExpiry time.Duration
}

func (e *ErrCertificateNearExpiry) Error() string {
	days := int(e.TimeUntilExpiry.Hours() / 24)
	return fmt.Sprintf("certificate near expiry: %s expires in %d days (%s)", e.ID, days, e.NotAfter.Format(time.RFC3339))
}

func (e *ErrCertificateNearExpiry) Is(target error) bool {
	_, ok := target.(*ErrCertificateNearExpiry)
	return ok
}

// ErrInsufficientKeyBits is returned when key size is below minimum requirement
type ErrInsufficientKeyBits struct {
	KeyBits    int
	MinKeyBits int
	KeyType    string
}

func (e *ErrInsufficientKeyBits) Error() string {
	return fmt.Sprintf("insufficient key bits for %s: %d (minimum: %d)", e.KeyType, e.KeyBits, e.MinKeyBits)
}

func (e *ErrInsufficientKeyBits) Is(target error) bool {
	_, ok := target.(*ErrInsufficientKeyBits)
	return ok
}

// ErrInvalidKeyType is returned when key type is not allowed
type ErrInvalidKeyType struct {
	KeyType       string
	AllowedTypes  []string
}

func (e *ErrInvalidKeyType) Error() string {
	return fmt.Sprintf("invalid key type: %s (allowed: %v)", e.KeyType, e.AllowedTypes)
}

func (e *ErrInvalidKeyType) Is(target error) bool {
	_, ok := target.(*ErrInvalidKeyType)
	return ok
}

// ErrCertificateUsageNotPermitted is returned when attempting to use cert for disallowed purpose
type ErrCertificateUsageNotPermitted struct {
	ID        string
	Purpose   string
	KeyUsage  []string
}

func (e *ErrCertificateUsageNotPermitted) Error() string {
	return fmt.Sprintf("certificate usage not permitted: %s cannot be used for %s", e.ID, e.Purpose)
}

func (e *ErrCertificateUsageNotPermitted) Is(target error) bool {
	_, ok := target.(*ErrCertificateUsageNotPermitted)
	return ok
}

// ErrCertificateStorageNotSupported is returned when attempting to use an unsupported certificate storage backend
type ErrCertificateStorageNotSupported struct {
	StorageType string
	Supported   []string
}

func (e *ErrCertificateStorageNotSupported) Error() string {
	return fmt.Sprintf("certificate storage type '%s' is not supported (supported: %v)", e.StorageType, e.Supported)
}

func (e *ErrCertificateStorageNotSupported) Is(target error) bool {
	_, ok := target.(*ErrCertificateStorageNotSupported)
	return ok
}
