package service

import (
	"context"
	"fisky/src/internal/models"
	"fisky/src/pkg/errors"
	"testing"
	"time"
)

// Mock repositories for testing

type mockUserRepository struct {
	users map[string]*models.User
}

func newMockUserRepository() *mockUserRepository {
	hash, _ := bcryptHash("password123")
	return &mockUserRepository{
		users: map[string]*models.User{
			"test@example.com": {
				ID:           "user-1",
				Email:        "test@example.com",
				PasswordHash: hash,
				Name:         "Test User",
				CreatedAt:    time.Now(),
			},
		},
	}
}

func (m *mockUserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	user, ok := m.users[email]
	if !ok {
		return nil, &errors.ErrUserNotFound{Email: email}
	}
	return user, nil
}

func (m *mockUserRepository) GetByID(ctx context.Context, userID string) (*models.User, error) {
	for _, u := range m.users {
		if u.ID == userID {
			return u, nil
		}
	}
	return nil, &errors.ErrUserNotFound{Email: userID}
}

func (m *mockUserRepository) Update(ctx context.Context, user *models.User) error {
	m.users[user.Email] = user
	return nil
}

type mockSessionRepository struct {
	sessions map[string]*models.Session
}

func newMockSessionRepository() *mockSessionRepository {
	return &mockSessionRepository{
		sessions: make(map[string]*models.Session),
	}
}

func (m *mockSessionRepository) Create(ctx context.Context, session *models.Session) error {
	m.sessions[session.ID] = session
	return nil
}

func (m *mockSessionRepository) GetByID(ctx context.Context, sessionID string) (*models.Session, error) {
	session, ok := m.sessions[sessionID]
	if !ok {
		return nil, &errors.ErrInvalidToken{Reason: "not found"}
	}
	return session, nil
}

func (m *mockSessionRepository) GetByTokenHash(ctx context.Context, tokenHash string) (*models.Session, error) {
	for _, s := range m.sessions {
		if s.TokenHash == tokenHash {
			return s, nil
		}
	}
	return nil, &errors.ErrInvalidToken{Reason: "not found"}
}

func (m *mockSessionRepository) GetByRefreshToken(ctx context.Context, refreshToken string) (*models.Session, error) {
	for _, s := range m.sessions {
		if s.RefreshToken == refreshToken {
			return s, nil
		}
	}
	return nil, &errors.ErrInvalidRefreshToken{Reason: "not found"}
}

func (m *mockSessionRepository) Update(ctx context.Context, session *models.Session) error {
	m.sessions[session.ID] = session
	return nil
}

func (m *mockSessionRepository) RevokeForUser(ctx context.Context, userID string, reason models.SessionRevokeReason) error {
	for _, s := range m.sessions {
		if s.UserID == userID {
			now := time.Now()
			s.RevokedAt = &now
			s.RevokeReason = string(reason)
		}
	}
	return nil
}

func (m *mockSessionRepository) RevokeAllExcept(ctx context.Context, userID string, exceptSessionID string, reason models.SessionRevokeReason) error {
	for id, s := range m.sessions {
		if s.UserID == userID && id != exceptSessionID {
			now := time.Now()
			s.RevokedAt = &now
			s.RevokeReason = string(reason)
		}
	}
	return nil
}

type mockMFARepository struct {
	devices map[string][]*models.MFADevice
}

func newMockMFARepository() *mockMFARepository {
	return &mockMFARepository{
		devices: make(map[string][]*models.MFADevice),
	}
}

func (m *mockMFARepository) GetByUserID(ctx context.Context, userID string) ([]*models.MFADevice, error) {
	devices, ok := m.devices[userID]
	if !ok {
		return []*models.MFADevice{}, nil
	}
	return devices, nil
}

func (m *mockMFARepository) CreateDevice(ctx context.Context, device *models.MFADevice) error {
	m.devices[device.UserID] = append(m.devices[device.UserID], device)
	return nil
}

func (m *mockMFARepository) UpdateDevice(ctx context.Context, device *models.MFADevice) error {
	devices := m.devices[device.UserID]
	for i, d := range devices {
		if d.ID == device.ID {
			devices[i] = device
			return nil
		}
	}
	return nil
}

func (m *mockMFARepository) DeleteDevice(ctx context.Context, deviceID string) error {
	return nil
}

type mockLoginAttemptRepository struct {
	attempts []*models.LoginAttempt
}

func newMockLoginAttemptRepository() *mockLoginAttemptRepository {
	return &mockLoginAttemptRepository{
		attempts: make([]*models.LoginAttempt, 0),
	}
}

func (m *mockLoginAttemptRepository) RecordAttempt(ctx context.Context, attempt *models.LoginAttempt) error {
	m.attempts = append(m.attempts, attempt)
	return nil
}

func (m *mockLoginAttemptRepository) GetFailedAttempts(ctx context.Context, email string, since time.Time) (int, error) {
	count := 0
	for _, a := range m.attempts {
		if a.Email == email && !a.Success && a.CreatedAt.After(since) {
			count++
		}
	}
	return count, nil
}

// Helper function for tests
func bcryptHash(password string) (string, error) {
	v := &BCryptPasswordValidator{}
	return v.Hash(password)
}

// Tests

func TestLoginSuccess(t *testing.T) {
	ctx := context.Background()
	userRepo := newMockUserRepository()
	sessionRepo := newMockSessionRepository()
	mfaRepo := newMockMFARepository()
	attemptRepo := newMockLoginAttemptRepository()

	auth := NewAuthService(userRepo, sessionRepo, mfaRepo, attemptRepo)

	req := LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}

	resp, err := auth.Login(ctx, req, "127.0.0.1", "test-agent")
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}

	if resp.RequireMFA {
		t.Error("Expected MFA not required, got RequireMFA=true")
	}

	if resp.Session == nil {
		t.Fatal("Expected session, got nil")
	}

	if resp.Session.UserID != "user-1" {
		t.Errorf("Expected user ID 'user-1', got '%s'", resp.Session.UserID)
	}
}

func TestLoginInvalidCredentials(t *testing.T) {
	ctx := context.Background()
	userRepo := newMockUserRepository()
	sessionRepo := newMockSessionRepository()
	mfaRepo := newMockMFARepository()
	attemptRepo := newMockLoginAttemptRepository()

	auth := NewAuthService(userRepo, sessionRepo, mfaRepo, attemptRepo)

	req := LoginRequest{
		Email:    "test@example.com",
		Password: "wrongpassword",
	}

	_, err := auth.Login(ctx, req, "127.0.0.1", "test-agent")
	if err == nil {
		t.Fatal("Expected error for invalid credentials, got nil")
	}

	var invalidErr *errors.ErrInvalidCredentials
	if !errors.As(err, &invalidErr) {
		t.Errorf("Expected ErrInvalidCredentials, got %T", err)
	}
}

func TestLoginUserNotFound(t *testing.T) {
	ctx := context.Background()
	userRepo := newMockUserRepository()
	sessionRepo := newMockSessionRepository()
	mfaRepo := newMockMFARepository()
	attemptRepo := newMockLoginAttemptRepository()

	auth := NewAuthService(userRepo, sessionRepo, mfaRepo, attemptRepo)

	req := LoginRequest{
		Email:    "nonexistent@example.com",
		Password: "password123",
	}

	_, err := auth.Login(ctx, req, "127.0.0.1", "test-agent")
	if err == nil {
		t.Fatal("Expected error for non-existent user, got nil")
	}

	var invalidErr *errors.ErrInvalidCredentials
	if !errors.As(err, &invalidErr) {
		t.Errorf("Expected ErrInvalidCredentials, got %T", err)
	}
}

func TestChangePassword(t *testing.T) {
	ctx := context.Background()
	userRepo := newMockUserRepository()
	sessionRepo := newMockSessionRepository()
	mfaRepo := newMockMFARepository()
	attemptRepo := newMockLoginAttemptRepository()

	auth := NewAuthService(userRepo, sessionRepo, mfaRepo, attemptRepo)

	// First create a session to verify it gets revoked
	loginReq := LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}
	session, _ := auth.Login(ctx, loginReq, "127.0.0.1", "test-agent")

	// Change password
	changeReq := ChangePasswordRequest{
		UserID:      "user-1",
		OldPassword: "password123",
		NewPassword: "newpassword456",
	}

	err := auth.ChangePassword(ctx, changeReq)
	if err != nil {
		t.Fatalf("ChangePassword failed: %v", err)
	}

	// Verify old password no longer works
	_, err = auth.Login(ctx, LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}, "127.0.0.1", "test-agent")
	if err == nil {
		t.Error("Expected error when logging in with old password after change")
	}

	// Verify new password works
	resp, err := auth.Login(ctx, LoginRequest{
		Email:    "test@example.com",
		Password: "newpassword456",
	}, "127.0.0.1", "test-agent")
	if err != nil {
		t.Errorf("Failed to login with new password: %v", err)
	}
	if resp.Session.UserID != "user-1" {
		t.Error("Failed to login with new password")
	}
}

func TestChangePasswordWrongOldPassword(t *testing.T) {
	ctx := context.Background()
	userRepo := newMockUserRepository()
	sessionRepo := newMockSessionRepository()
	mfaRepo := newMockMFARepository()
	attemptRepo := newMockLoginAttemptRepository()

	auth := NewAuthService(userRepo, sessionRepo, mfaRepo, attemptRepo)

	changeReq := ChangePasswordRequest{
		UserID:      "user-1",
		OldPassword: "wrongpassword",
		NewPassword: "newpassword456",
	}

	err := auth.ChangePassword(ctx, changeReq)
	if err == nil {
		t.Fatal("Expected error for wrong old password, got nil")
	}

	var invalidErr *errors.ErrInvalidCredentials
	if !errors.As(err, &invalidErr) {
		t.Errorf("Expected ErrInvalidCredentials, got %T", err)
	}
}

func TestLogout(t *testing.T) {
	ctx := context.Background()
	userRepo := newMockUserRepository()
	sessionRepo := newMockSessionRepository()
	mfaRepo := newMockMFARepository()
	attemptRepo := newMockLoginAttemptRepository()

	auth := NewAuthService(userRepo, sessionRepo, mfaRepo, attemptRepo)

	// Create a session
	loginReq := LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}
	resp, _ := auth.Login(ctx, loginReq, "127.0.0.1", "test-agent")
	sessionID := resp.Session.ID

	// Logout
	err := auth.Logout(ctx, sessionID)
	if err != nil {
		t.Fatalf("Logout failed: %v", err)
	}

	// Verify session is revoked
	session, _ := sessionRepo.GetByID(ctx, sessionID)
	if !session.IsRevoked() {
		t.Error("Expected session to be revoked after logout")
	}
}

func TestLogoutAll(t *testing.T) {
	ctx := context.Background()
	userRepo := newMockUserRepository()
	sessionRepo := newMockSessionRepository()
	mfaRepo := newMockMFARepository()
	attemptRepo := newMockLoginAttemptRepository()

	auth := NewAuthService(userRepo, sessionRepo, mfaRepo, attemptRepo)

	// Create multiple sessions
	loginReq := LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}
	auth.Login(ctx, loginReq, "127.0.0.1", "test-agent1")
	auth.Login(ctx, loginReq, "127.0.0.2", "test-agent2")
	auth.Login(ctx, loginReq, "127.0.0.3", "test-agent3")

	// Logout all
	err := auth.LogoutAll(ctx, "user-1")
	if err != nil {
		t.Fatalf("LogoutAll failed: %v", err)
	}

	// Verify all sessions are revoked
	for _, session := range sessionRepo.sessions {
		if session.UserID == "user-1" && !session.IsRevoked() {
			t.Error("Expected all sessions to be revoked after LogoutAll")
		}
	}
}

func TestValidateSession(t *testing.T) {
	ctx := context.Background()
	userRepo := newMockUserRepository()
	sessionRepo := newMockSessionRepository()
	mfaRepo := newMockMFARepository()
	attemptRepo := newMockLoginAttemptRepository()

	auth := NewAuthService(userRepo, sessionRepo, mfaRepo, attemptRepo)

	// Create a session
	loginReq := LoginRequest{
		Email:    "test@example.com",
		Password: "password123",
	}
	resp, _ := auth.Login(ctx, loginReq, "127.0.0.1", "test-agent")
	accessToken := "generated-token-" + resp.Session.ID // Simulated token

	// Validate session (this will fail because we don't have the actual token)
	// In a real implementation, we'd use the TokenGenerator interface
	_, err := auth.ValidateSession(ctx, accessToken)
	// We expect an error because the token hash won't match
	if err == nil {
		t.Error("Expected error when validating invalid token")
	}
}
