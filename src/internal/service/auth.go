package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"fmt"
	"fisky/src/internal/models"
	apperrors "fisky/src/pkg/errors"
	"time"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

const (
	// Default session expiry durations
	AccessTokenDuration  = 15 * time.Minute  // Short-lived access tokens
	RefreshTokenDuration = 30 * 24 * time.Hour // 30 days for refresh tokens
	MaxRefreshDuration   = 90 * 24 * time.Hour // Max total session lifetime

	// Password requirements
	MinPasswordLength = 12
	MaxPasswordLength = 128

	// Rate limiting
	MaxLoginAttempts = 5
	LoginAttemptWindow = 15 * time.Minute
	LockoutDuration = 30 * time.Minute

	// MFA
	TOTPCodeLength = 6
	SMSCodeLength = 6
	SMSCodeExpiry = 5 * time.Minute
)

// AuthService handles authentication and session management
type AuthService struct {
	userRepo    UserRepository
	sessionRepo SessionRepository
	mfaRepo     MFARepository
	attemptRepo LoginAttemptRepository
	passwordValidator PasswordValidator
	tokenGenerator TokenGenerator
}

// UserRepository defines user data access for auth operations
type UserRepository interface {
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	GetByID(ctx context.Context, userID string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
}

// SessionRepository defines session data access
type SessionRepository interface {
	Create(ctx context.Context, session *models.Session) error
	GetByID(ctx context.Context, sessionID string) (*models.Session, error)
	GetByTokenHash(ctx context.Context, tokenHash string) (*models.Session, error)
	GetByRefreshToken(ctx context.Context, refreshToken string) (*models.Session, error)
	Update(ctx context.Context, session *models.Session) error
	RevokeForUser(ctx context.Context, userID string, reason models.SessionRevokeReason) error
	RevokeAllExcept(ctx context.Context, userID string, exceptSessionID string, reason models.SessionRevokeReason) error
}

// MFARepository defines MFA device data access
type MFARepository interface {
	GetByUserID(ctx context.Context, userID string) ([]*models.MFADevice, error)
	CreateDevice(ctx context.Context, device *models.MFADevice) error
	UpdateDevice(ctx context.Context, device *models.MFADevice) error
	DeleteDevice(ctx context.Context, deviceID string) error
}

// LoginAttemptRepository defines login attempt tracking
type LoginAttemptRepository interface {
	RecordAttempt(ctx context.Context, attempt *models.LoginAttempt) error
	GetFailedAttempts(ctx context.Context, email string, since time.Time) (int, error)
}

// PasswordValidator validates password strength
type PasswordValidator interface {
	Validate(password string) error
	Hash(password string) (string, error)
	Verify(hash, password string) bool
}

// TokenGenerator generates secure tokens
type TokenGenerator interface {
	GenerateAccessToken() (string, error)
	GenerateRefreshToken() (string, error)
	GenerateMFACode() (string, error)
}

// NewAuthService creates a new auth service
func NewAuthService(
	userRepo UserRepository,
	sessionRepo SessionRepository,
	mfaRepo MFARepository,
	attemptRepo LoginAttemptRepository,
) *AuthService {
	return &AuthService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		mfaRepo:     mfaRepo,
		attemptRepo: attemptRepo,
		passwordValidator: &BCryptPasswordValidator{},
		tokenGenerator: &SecureTokenGenerator{},
	}
}

// LoginRequest contains login credentials
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	DeviceID string `json:"device_id,omitempty"` // For mobile devices
}

// LoginResponse contains the result of a login attempt
type LoginResponse struct {
	RequireMFA    bool          `json:"require_mfa"`
	MFAMethod     models.MFAMethod `json:"mfa_method,omitempty"`
	Session       *models.Session `json:"session,omitempty"`
}

// Login authenticates a user with email and password
func (s *AuthService) Login(ctx context.Context, req LoginRequest, ipAddress, userAgent string) (*LoginResponse, error) {
	// Validate input
	if req.Email == "" || req.Password == "" {
		s.recordAttempt(ctx, req.Email, ipAddress, userAgent, false, "missing_credentials")
		return nil, &apperrors.ErrInvalidCredentials{}
	}

	// Check rate limiting
	attempts, err := s.attemptRepo.GetFailedAttempts(ctx, req.Email, time.Now().Add(-LoginAttemptWindow))
	if err == nil && attempts >= MaxLoginAttempts {
		s.recordAttempt(ctx, req.Email, ipAddress, userAgent, false, "rate_limited")
		return nil, &apperrors.ErrTooManyLoginAttempts{RetryAfter: int(LockoutDuration.Seconds())}
	}

	// Get user
	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		s.recordAttempt(ctx, req.Email, ipAddress, userAgent, false, "user_not_found")
		return nil, &apperrors.ErrInvalidCredentials{}
	}

	// Check if user is deleted
	if user.DeletedAt != nil {
		s.recordAttempt(ctx, req.Email, ipAddress, userAgent, false, "user_deleted")
		return nil, &apperrors.ErrInvalidCredentials{}
	}

	// Verify password
	if !s.passwordValidator.Verify(user.PasswordHash, req.Password) {
		s.recordAttempt(ctx, req.Email, ipAddress, userAgent, false, "invalid_password")
		return nil, &apperrors.ErrInvalidCredentials{}
	}

	// Check for MFA devices
	mfaDevices, err := s.mfaRepo.GetByUserID(ctx, user.ID)
	if err == nil && len(mfaDevices) > 0 {
		// Find primary MFA device
		var primaryDevice *models.MFADevice
		for _, d := range mfaDevices {
			if d.IsPrimary {
				primaryDevice = d
				break
			}
		}
		if primaryDevice == nil && len(mfaDevices) > 0 {
			primaryDevice = mfaDevices[0]
		}

		// Create a pending session that will be completed after MFA verification
		pendingSession := &models.Session{
			ID:            generateID(),
			UserID:        user.ID,
			TokenHash:     "", // Will be set after MFA
			DeviceID:      req.DeviceID,
			DeviceType:    detectDeviceType(userAgent),
			IPAddress:     ipAddress,
			UserAgent:     userAgent,
			MFAVerified:   false,
			IssuedAt:      time.Now(),
			ExpiresAt:     time.Now().Add(SMSCodeExpiry), // Short expiry for pending MFA
			RefreshExpiresAt: time.Now().Add(SMSCodeExpiry),
			LastActivityAt: time.Now(),
		}
		if err := s.sessionRepo.Create(ctx, pendingSession); err != nil {
			return nil, err
		}

		return &LoginResponse{
			RequireMFA: true,
			MFAMethod:  primaryDevice.Method,
			Session:    pendingSession,
		}, nil
	}

	// No MFA required - create session
	session, err := s.createSession(ctx, user.ID, req.DeviceID, ipAddress, userAgent, true)
	if err != nil {
		s.recordAttempt(ctx, req.Email, ipAddress, userAgent, false, "session_creation_failed")
		return nil, err
	}

	// Update last login
	now := time.Now()
	user.LastLoginAt = &now
	_ = s.userRepo.Update(ctx, user)

	// Record successful attempt
	s.recordAttempt(ctx, req.Email, ipAddress, userAgent, true, "success")

	return &LoginResponse{
		RequireMFA: false,
		Session:    session,
	}, nil
}

// VerifyMFARequest contains MFA verification data
type VerifyMFARequest struct {
	SessionID string `json:"session_id"`
	Code      string `json:"code"`
}

// VerifyMFA completes login with MFA code
func (s *AuthService) VerifyMFA(ctx context.Context, req VerifyMFARequest) (*models.Session, error) {
	// Get the pending session
	session, err := s.sessionRepo.GetByID(ctx, req.SessionID)
	if err != nil {
		return nil, &apperrors.ErrInvalidToken{Reason: "session not found"}
	}

	// Check if session already verified
	if session.MFAVerified {
		return nil, &apperrors.ErrInvalidToken{Reason: "session already verified"}
	}

	// Get user's MFA devices
	mfaDevices, err := s.mfaRepo.GetByUserID(ctx, session.UserID)
	if err != nil || len(mfaDevices) == 0 {
		return nil, &apperrors.ErrMFANotVerified{Method: "none"}
	}

	// Verify code against registered devices
	var verifiedDevice *models.MFADevice
	for _, device := range mfaDevices {
		if s.verifyMFACode(device, req.Code) {
			verifiedDevice = device
			break
		}
	}

	if verifiedDevice == nil {
		return nil, &apperrors.ErrInvalidMFACode{AttemptsRemaining: 3}
	}

	// Update session with proper tokens
	accessToken, err := s.tokenGenerator.GenerateAccessToken()
	if err != nil {
		return nil, err
	}
	refreshToken, err := s.tokenGenerator.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	session.TokenHash = hashToken(accessToken)
	session.RefreshToken = refreshToken // Should be encrypted in production
	session.MFAVerified = true
	session.ExpiresAt = time.Now().Add(AccessTokenDuration)
	session.RefreshExpiresAt = time.Now().Add(RefreshTokenDuration)
	session.LastActivityAt = time.Now()

	if err := s.sessionRepo.Update(ctx, session); err != nil {
		return nil, err
	}

	// Update device last used
	now := time.Now()
	verifiedDevice.LastUsedAt = &now
	_ = s.mfaRepo.UpdateDevice(ctx, verifiedDevice)

	// Return session with actual token
	session.TokenHash = "" // Don't expose hash
	return session, nil
}

// RefreshTokenRequest contains refresh token data
type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// RefreshToken exchanges a refresh token for a new access token
func (s *AuthService) RefreshToken(ctx context.Context, req RefreshTokenRequest) (*models.Session, error) {
	// Get session by refresh token
	session, err := s.sessionRepo.GetByRefreshToken(ctx, req.RefreshToken)
	if err != nil {
		return nil, &apperrors.ErrInvalidRefreshToken{Reason: "not found"}
	}

	// Check if session is revoked
	if session.IsRevoked() {
		return nil, &apperrors.ErrTokenRevoked{}
	}

	// Check if refresh token is expired
	if session.IsRefreshExpired() {
		return nil, &apperrors.ErrInvalidRefreshToken{Reason: "expired"}
	}

	// Check if session itself is expired
	if session.IsExpired() {
		return nil, &apperrors.ErrInvalidRefreshToken{Reason: "session expired"}
	}

	// Generate new access token
	accessToken, err := s.tokenGenerator.GenerateAccessToken()
	if err != nil {
		return nil, err
	}

	// Update session
	session.TokenHash = hashToken(accessToken)
	session.LastActivityAt = time.Now()

	// Extend expiry if within max duration
	if time.Since(session.IssuedAt) < MaxRefreshDuration-AccessTokenDuration {
		session.ExpiresAt = time.Now().Add(AccessTokenDuration)
	}

	if err := s.sessionRepo.Update(ctx, session); err != nil {
		return nil, err
	}

	session.TokenHash = "" // Don't expose hash
	return session, nil
}

// Logout invalidates a session
func (s *AuthService) Logout(ctx context.Context, sessionID string) error {
	session, err := s.sessionRepo.GetByID(ctx, sessionID)
	if err != nil {
		return err
	}

	now := time.Now()
	session.RevokedAt = &now
	session.RevokeReason = string(models.SessionRevokeReasonUserLogout)

	return s.sessionRepo.Update(ctx, session)
}

// LogoutAll invalidates all sessions for a user
func (s *AuthService) LogoutAll(ctx context.Context, userID string) error {
	return s.sessionRepo.RevokeForUser(ctx, userID, models.SessionRevokeReasonUserLogout)
}

// ChangePasswordRequest contains password change data
type ChangePasswordRequest struct {
	UserID      string `json:"user_id"`
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

// ChangePassword changes a user's password and revokes all other sessions
func (s *AuthService) ChangePassword(ctx context.Context, req ChangePasswordRequest) error {
	// Get user
	user, err := s.userRepo.GetByID(ctx, req.UserID)
	if err != nil {
		return err
	}

	// Verify old password
	if !s.passwordValidator.Verify(user.PasswordHash, req.OldPassword) {
		return &apperrors.ErrInvalidCredentials{}
	}

	// Validate new password
	if err := s.passwordValidator.Validate(req.NewPassword); err != nil {
		return err
	}

	// Hash new password
	hash, err := s.passwordValidator.Hash(req.NewPassword)
	if err != nil {
		return err
	}

	user.PasswordHash = hash
	if err := s.userRepo.Update(ctx, user); err != nil {
		return err
	}

	// Revoke all existing sessions for security
	return s.sessionRepo.RevokeForUser(ctx, req.UserID, models.SessionRevokeReasonPasswordChanged)
}

// RevokeUserAccess revokes all sessions for a user (admin action)
func (s *AuthService) RevokeUserAccess(ctx context.Context, userID string) error {
	return s.sessionRepo.RevokeForUser(ctx, userID, models.SessionRevokeReasonAdminRevoked)
}

// ValidateSession validates an access token and returns the session
func (s *AuthService) ValidateSession(ctx context.Context, accessToken string) (*models.Session, error) {
	tokenHash := hashToken(accessToken)
	session, err := s.sessionRepo.GetByTokenHash(ctx, tokenHash)
	if err != nil {
		return nil, &apperrors.ErrInvalidToken{}
	}

	if !session.IsValid() {
		return nil, &apperrors.ErrInvalidToken{Reason: "session expired or revoked"}
	}

	// Update last activity
	session.LastActivityAt = time.Now()
	_ = s.sessionRepo.Update(ctx, session)

	return session, nil
}

// Helper methods

func (s *AuthService) createSession(ctx context.Context, userID, deviceID, ipAddress, userAgent string, mfaVerified bool) (*models.Session, error) {
	accessToken, err := s.tokenGenerator.GenerateAccessToken()
	if err != nil {
		return nil, err
	}
	refreshToken, err := s.tokenGenerator.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	session := &models.Session{
		ID:                generateID(),
		UserID:            userID,
		TokenHash:         hashToken(accessToken),
		RefreshToken:      refreshToken, // Should be encrypted in production
		DeviceID:          deviceID,
		DeviceType:        detectDeviceType(userAgent),
		IPAddress:         ipAddress,
		UserAgent:         userAgent,
		MFAVerified:       mfaVerified,
		IssuedAt:          now,
		ExpiresAt:         now.Add(AccessTokenDuration),
		RefreshExpiresAt:  now.Add(RefreshTokenDuration),
		LastActivityAt:    now,
	}

	if err := s.sessionRepo.Create(ctx, session); err != nil {
		return nil, err
	}

	session.TokenHash = "" // Don't expose hash in response
	return session, nil
}

func (s *AuthService) recordAttempt(ctx context.Context, email, ipAddress, userAgent string, success bool, reason string) {
	attempt := &models.LoginAttempt{
		ID:        generateID(),
		Email:     email,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		Success:   success,
		Reason:    reason,
		CreatedAt: time.Now(),
	}
	_ = s.attemptRepo.RecordAttempt(ctx, attempt)
}

func (s *AuthService) verifyMFACode(device *models.MFADevice, code string) bool {
	// In production, this would verify against TOTP library or SMS codes
	// For now, return false - implementation will be added when MFA is fully integrated
	return false
}

func detectDeviceType(userAgent string) string {
	// Simple user agent detection
	ua := userAgent
	if len(ua) > 100 {
		ua = ua[:100]
	}

	// Check for mobile
	if contains(ua, "Mobile") || contains(ua, "Android") || contains(ua, "iPhone") {
		if contains(ua, "iPhone") || contains(ua, "iPad") || contains(ua, "Mac OS") {
			return "ios"
		}
		if contains(ua, "Android") {
			return "android"
		}
		return "mobile"
	}

	return "web"
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr || containsMiddle(s, substr)))
}

func containsMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return base64.StdEncoding.EncodeToString(h[:])
}

func generateID() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		// Fallback to timestamp-based ID
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return base32.StdEncoding.EncodeToString(b)[:26]
}

// BCryptPasswordValidator implements password validation with bcrypt
type BCryptPasswordValidator struct{}

func (v *BCryptPasswordValidator) Validate(password string) error {
	if len(password) < MinPasswordLength {
		return &apperrors.ErrWeakPassword{Reason: fmt.Sprintf("must be at least %d characters", MinPasswordLength)}
	}
	if len(password) > MaxPasswordLength {
		return &apperrors.ErrWeakPassword{Reason: fmt.Sprintf("must be at most %d characters", MaxPasswordLength)}
	}

	// Validate password complexity
	var (
		hasUpper   bool
		hasLower   bool
		hasDigit   bool
		hasSpecial bool
	)

	for _, ch := range password {
		switch {
		case unicode.IsUpper(ch):
			hasUpper = true
		case unicode.IsLower(ch):
			hasLower = true
		case unicode.IsDigit(ch):
			hasDigit = true
		case unicode.IsPunct(ch) || unicode.IsSymbol(ch):
			hasSpecial = true
		}
	}

	if !hasUpper {
		return &apperrors.ErrWeakPassword{Reason: "must contain at least one uppercase letter"}
	}
	if !hasLower {
		return &apperrors.ErrWeakPassword{Reason: "must contain at least one lowercase letter"}
	}
	if !hasDigit {
		return &apperrors.ErrWeakPassword{Reason: "must contain at least one digit"}
	}
	if !hasSpecial {
		return &apperrors.ErrWeakPassword{Reason: "must contain at least one special character"}
	}

	return nil
}

func (v *BCryptPasswordValidator) Hash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func (v *BCryptPasswordValidator) Verify(hash, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// SecureTokenGenerator implements secure token generation
type SecureTokenGenerator struct{}

func (g *SecureTokenGenerator) GenerateAccessToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

func (g *SecureTokenGenerator) GenerateRefreshToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

func (g *SecureTokenGenerator) GenerateMFACode() (string, error) {
	// Generate 6-digit numeric code
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	code := uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
	return fmt.Sprintf("%06d", code%1000000), nil
}
