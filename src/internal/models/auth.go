package models

import (
	"time"
)

// MFAMethod represents the type of multi-factor authentication
type MFAMethod string

const (
	MFAMethodNone  MFAMethod = "none"  // No MFA enabled
	MFAMethodTOTP  MFAMethod = "totp"  // Time-based OTP (Google Authenticator, etc.)
	MFAMethodSMS   MFAMethod = "sms"   // SMS-based OTP
)

// MFADevice represents a registered MFA device for a user
type MFADevice struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	Method    MFAMethod `json:"method" db:"method"`

	// For TOTP: stored secret (encrypted)
	// For SMS: phone number (hashed)
	Secret string `json:"-" db:"secret"` // Never expose in JSON

	// Backup codes for account recovery (hashed)
	BackupCodes []string `json:"-" db:"backup_codes"` // Never expose in JSON

	IsPrimary bool      `json:"is_primary" db:"is_primary"`
	VerifiedAt *time.Time `json:"verified_at,omitempty" db:"verified_at"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty" db:"last_used_at"`
}

// Session represents an active user session (for both web and mobile)
type Session struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	TenantID  *string   `json:"tenant_id,omitempty" db:"tenant_id"` // Optional: tenant-scoped session

	// Token metadata
	TokenHash     string    `json:"-" db:"token_hash"` // Hashed access token
	RefreshToken  string    `json:"-" db:"refresh_token"` // Encrypted refresh token
	DeviceID      string    `json:"device_id" db:"device_id"` // For mobile: device identifier
	DeviceType    string    `json:"device_type" db:"device_type"` // "web", "ios", "android"

	// Security
	IPAddress     string    `json:"ip_address,omitempty" db:"ip_address"`
	UserAgent     string    `json:"user_agent,omitempty" db:"user_agent"`
	MFAVerified   bool      `json:"mfa_verified" db:"mfa_verified"`

	// Timestamps
	IssuedAt      time.Time `json:"issued_at" db:"issued_at"`
	ExpiresAt     time.Time `json:"expires_at" db:"expires_at"`
	RefreshExpiresAt time.Time `json:"refresh_expires_at" db:"refresh_expires_at"`
	LastActivityAt time.Time `json:"last_activity_at" db:"last_activity_at"`
	RevokedAt     *time.Time `json:"revoked_at,omitempty" db:"revoked_at"`
	RevokeReason  string    `json:"revoke_reason,omitempty" db:"revoke_reason"`
}

// IsExpired returns true if the session is expired
func (s *Session) IsExpired() bool {
	return time.Now().After(s.ExpiresAt)
}

// IsRefreshExpired returns true if the refresh token is expired
func (s *Session) IsRefreshExpired() bool {
	return time.Now().After(s.RefreshExpiresAt)
}

// IsRevoked returns true if the session has been revoked
func (s *Session) IsRevoked() bool {
	return s.RevokedAt != nil
}

// IsValid returns true if the session is valid (not expired, not revoked)
func (s *Session) IsValid() bool {
	return !s.IsExpired() && !s.IsRevoked()
}

// LoginAttempt represents a failed login attempt for rate limiting
type LoginAttempt struct {
	ID        string    `json:"id" db:"id"`
	Email     string    `json:"email" db:"email"` // The email being used to login
	IPAddress string    `json:"ip_address" db:"ip_address"`
	UserAgent string    `json:"user_agent,omitempty" db:"user_agent"`
	Success   bool      `json:"success" db:"success"`
	Reason    string    `json:"reason,omitempty" db:"reason"` // "invalid_credentials", "mfa_failed", etc.
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// PasswordResetToken represents a password reset request
type PasswordResetToken struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	TokenHash string    `json:"-" db:"token_hash"` // Hashed token
	ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
	UsedAt    *time.Time `json:"used_at,omitempty" db:"used_at"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
}

// EmailVerificationToken represents an email verification request
type EmailVerificationToken struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	Email     string    `json:"email" db:"email"` // The email to verify
	TokenHash string    `json:"-" db:"token_hash"` // Hashed token
	ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
	VerifiedAt *time.Time `json:"verified_at,omitempty" db:"verified_at"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
}

// Device represents a registered device for push notifications
type Device struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"user_id" db:"user_id"`
	DeviceID  string    `json:"device_id" db:"device_id"` // Platform-specific device identifier
	Platform  string    `json:"platform" db:"platform"` // "ios", "android"
	PushToken string    `json:"-" db:"push_token"` // Encrypted push token
	Active    bool      `json:"active" db:"active"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	LastUsedAt time.Time `json:"last_used_at" db:"last_used_at"`
}

// SessionRevokeReason represents common reasons for session revocation
type SessionRevokeReason string

const (
	// SessionRevokeReasonPasswordChanged is used when user changes their password
	SessionRevokeReasonPasswordChanged SessionRevokeReason = "password_changed"
	// SessionRevokeReasonAdminRevoked is used when admin revokes user access
	SessionRevokeReasonAdminRevoked SessionRevokeReason = "admin_revoked"
	// SessionRevokeReasonSecurity is used when suspicious activity is detected
	SessionRevokeReasonSecurity SessionRevokeReason = "security"
	// SessionRevokeReasonUserLogout is used when user explicitly logs out
	SessionRevokeReasonUserLogout SessionRevokeReason = "user_logout"
	// SessionRevokeReasonMFARemoved is used when MFA is disabled (requires re-verification)
	SessionRevokeReasonMFARemoved SessionRevokeReason = "mfa_removed"
)
