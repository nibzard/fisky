package errors

import "fmt"

// Auth-related errors

// ErrInvalidCredentials is returned when credentials are incorrect
type ErrInvalidCredentials struct{}

func (e *ErrInvalidCredentials) Error() string {
	return "invalid email or password"
}

func (e *ErrInvalidCredentials) Is(target error) bool {
	_, ok := target.(*ErrInvalidCredentials)
	return ok
}

// ErrUserNotFound is returned when a user doesn't exist
type ErrUserNotFound struct {
	Email string
}

func (e *ErrUserNotFound) Error() string {
	return fmt.Sprintf("user not found: %s", e.Email)
}

func (e *ErrUserNotFound) Is(target error) bool {
	_, ok := target.(*ErrUserNotFound)
	return ok
}

// ErrUserDisabled is returned when a user account is disabled
type ErrUserDisabled struct {
	UserID string
}

func (e *ErrUserDisabled) Error() string {
	return fmt.Sprintf("user account is disabled: %s", e.UserID)
}

func (e *ErrUserDisabled) Is(target error) bool {
	_, ok := target.(*ErrUserDisabled)
	return ok
}

// ErrInvalidToken is returned when a token is invalid or expired
type ErrInvalidToken struct {
	Reason string
}

func (e *ErrInvalidToken) Error() string {
	if e.Reason == "" {
		return "invalid or expired token"
	}
	return fmt.Sprintf("invalid token: %s", e.Reason)
}

func (e *ErrInvalidToken) Is(target error) bool {
	_, ok := target.(*ErrInvalidToken)
	return ok
}

// ErrTokenRevoked is returned when a token has been revoked
type ErrTokenRevoked struct{}

func (e *ErrTokenRevoked) Error() string {
	return "token has been revoked"
}

func (e *ErrTokenRevoked) Is(target error) bool {
	_, ok := target.(*ErrTokenRevoked)
	return ok
}

// ErrMFANotVerified is returned when MFA is required but not verified
type ErrMFANotVerified struct {
	Method string // "totp" or "sms"
}

func (e *ErrMFANotVerified) Error() string {
	return fmt.Sprintf("MFA verification required for method: %s", e.Method)
}

func (e *ErrMFANotVerified) Is(target error) bool {
	_, ok := target.(*ErrMFANotVerified)
	return ok
}

// ErrInvalidMFACode is returned when MFA code is incorrect
type ErrInvalidMFACode struct {
	AttemptsRemaining int
}

func (e *ErrInvalidMFACode) Error() string {
	return fmt.Sprintf("invalid MFA code, %d attempts remaining", e.AttemptsRemaining)
}

func (e *ErrInvalidMFACode) Is(target error) bool {
	_, ok := target.(*ErrInvalidMFACode)
	return ok
}

// ErrTooManyLoginAttempts is returned when rate limit is exceeded
type ErrTooManyLoginAttempts struct {
	RetryAfter int // seconds
}

func (e *ErrTooManyLoginAttempts) Error() string {
	return fmt.Sprintf("too many login attempts, try again in %d seconds", e.RetryAfter)
}

func (e *ErrTooManyLoginAttempts) Is(target error) bool {
	_, ok := target.(*ErrTooManyLoginAttempts)
	return ok
}

// ErrAccountLocked is returned when an account is temporarily locked
type ErrAccountLocked struct {
	LockedUntil string // timestamp
	Reason      string
}

func (e *ErrAccountLocked) Error() string {
	return fmt.Sprintf("account locked until %s: %s", e.LockedUntil, e.Reason)
}

func (e *ErrAccountLocked) Is(target error) bool {
	_, ok := target.(*ErrAccountLocked)
	return ok
}

// ErrPasswordReuse is returned when reusing an old password
type ErrPasswordReuse struct{}

func (e *ErrPasswordReuse) Error() string {
	return "cannot reuse previous password"
}

func (e *ErrPasswordReuse) Is(target error) bool {
	_, ok := target.(*ErrPasswordReuse)
	return ok
}

// ErrWeakPassword is returned when password doesn't meet strength requirements
type ErrWeakPassword struct {
	Reason string
}

func (e *ErrWeakPassword) Error() string {
	return fmt.Sprintf("password does not meet requirements: %s", e.Reason)
}

func (e *ErrWeakPassword) Is(target error) bool {
	_, ok := target.(*ErrWeakPassword)
	return ok
}

// ErrInvalidRefreshToken is returned when refresh token is invalid
type ErrInvalidRefreshToken struct {
	Reason string
}

func (e *ErrInvalidRefreshToken) Error() string {
	if e.Reason == "" {
		return "invalid refresh token"
	}
	return fmt.Sprintf("invalid refresh token: %s", e.Reason)
}

func (e *ErrInvalidRefreshToken) Is(target error) bool {
	_, ok := target.(*ErrInvalidRefreshToken)
	return ok
}
