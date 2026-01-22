package repo

import (
	"context"
	stderrors "errors"
	"fisky/src/internal/models"
	apperrors "fisky/src/pkg/errors"
)

// UserRepository defines the interface for user data access
type UserRepository interface {
	// Create creates a new user
	Create(ctx context.Context, user *models.User) error

	// GetByID retrieves a user by ID
	GetByID(ctx context.Context, userID string) (*models.User, error)

	// GetByEmail retrieves a user by email
	GetByEmail(ctx context.Context, email string) (*models.User, error)

	// Update updates a user
	Update(ctx context.Context, user *models.User) error

	// Delete soft-deletes a user
	Delete(ctx context.Context, userID string) error

	// UpdateLastLogin updates the last login timestamp
	UpdateLastLogin(ctx context.Context, userID string) error
}

// TenantUserRepository defines the interface for tenant-user membership (many-to-many)
type TenantUserRepository interface {
	// AddMember adds a user to a tenant with a specific role
	AddMember(ctx context.Context, membership *models.TenantUser) error

	// GetMembership retrieves a user's membership in a tenant
	GetMembership(ctx context.Context, tenantID, userID string) (*models.TenantUser, error)

	// ListMembers lists all members of a tenant
	ListMembers(ctx context.Context, tenantID string) ([]*models.TenantUser, error)

	// ListTenantsForUser lists all tenants a user has access to
	ListTenantsForUser(ctx context.Context, userID string) ([]*models.TenantUser, error)

	// UpdateMembership updates a user's role or status in a tenant
	UpdateMembership(ctx context.Context, membership *models.TenantUser) error

	// RemoveMember removes a user from a tenant
	RemoveMember(ctx context.Context, tenantID, userID string) error

	// AcceptInvitation accepts a pending tenant invitation
	AcceptInvitation(ctx context.Context, tenantID, userID string) error

	// RevokeAccess revokes a user's access to a tenant
	RevokeAccess(ctx context.Context, tenantID, userID string) error
}

type userRepository struct {
	// Database connection placeholder
}

// NewUserRepository creates a new user repository
func NewUserRepository() UserRepository {
	return &userRepository{}
}

func (r *userRepository) Create(ctx context.Context, user *models.User) error {
	// Check if email already exists
	_, err := r.GetByEmail(ctx, user.Email)
	if err == nil {
		return apperrors.ErrUserExists
	}
	if !stderrors.Is(err, &apperrors.ErrUserNotFound{}) {
		return err
	}

	// INSERT INTO users (id, email, password_hash, name, ...) VALUES (?, ?, ?, ...)
	return nil
}

func (r *userRepository) GetByID(ctx context.Context, userID string) (*models.User, error) {
	if userID == "" {
		return nil, &apperrors.ErrUserNotFound{Email: userID}
	}
	// SELECT * FROM users WHERE id = ? AND deleted_at IS NULL
	return nil, &apperrors.ErrUserNotFound{Email: userID}
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	if email == "" {
		return nil, &apperrors.ErrUserNotFound{Email: email}
	}
	// SELECT * FROM users WHERE email = ? AND deleted_at IS NULL
	return nil, &apperrors.ErrUserNotFound{Email: email}
}

func (r *userRepository) Update(ctx context.Context, user *models.User) error {
	_, err := r.GetByID(ctx, user.ID)
	if err != nil {
		return err
	}
	// UPDATE users SET email = ?, name = ?, ... WHERE id = ?
	return nil
}

func (r *userRepository) Delete(ctx context.Context, userID string) error {
	_, err := r.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	// UPDATE users SET deleted_at = NOW() WHERE id = ?
	return nil
}

func (r *userRepository) UpdateLastLogin(ctx context.Context, userID string) error {
	_, err := r.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	// UPDATE users SET last_login_at = NOW() WHERE id = ?
	return nil
}

type tenantUserRepository struct {
	// Database connection placeholder
}

// NewTenantUserRepository creates a new tenant-user repository
func NewTenantUserRepository() TenantUserRepository {
	return &tenantUserRepository{}
}

func (r *tenantUserRepository) AddMember(ctx context.Context, membership *models.TenantUser) error {
	// Check if already a member
	_, err := r.GetMembership(ctx, membership.TenantID, membership.UserID)
	if err == nil {
		return apperrors.ErrAlreadyMember
	}
	if !stderrors.Is(err, apperrors.ErrNotMemberOfTenant) {
		return err
	}

	// INSERT INTO tenant_users (id, tenant_id, user_id, role, ...) VALUES (?, ?, ?, ...)
	return nil
}

func (r *tenantUserRepository) GetMembership(ctx context.Context, tenantID, userID string) (*models.TenantUser, error) {
	// SELECT * FROM tenant_users WHERE tenant_id = ? AND user_id = ? AND deleted_at IS NULL
	return nil, apperrors.ErrNotMemberOfTenant
}

func (r *tenantUserRepository) ListMembers(ctx context.Context, tenantID string) ([]*models.TenantUser, error) {
	// SELECT * FROM tenant_users WHERE tenant_id = ? AND deleted_at IS NULL ORDER BY created_at
	return []*models.TenantUser{}, nil
}

func (r *tenantUserRepository) ListTenantsForUser(ctx context.Context, userID string) ([]*models.TenantUser, error) {
	// SELECT * FROM tenant_users WHERE user_id = ? AND deleted_at IS NULL ORDER BY created_at
	return []*models.TenantUser{}, nil
}

func (r *tenantUserRepository) UpdateMembership(ctx context.Context, membership *models.TenantUser) error {
	_, err := r.GetMembership(ctx, membership.TenantID, membership.UserID)
	if err != nil {
		return err
	}
	// UPDATE tenant_users SET role = ?, status = ?, ... WHERE tenant_id = ? AND user_id = ?
	return nil
}

func (r *tenantUserRepository) RemoveMember(ctx context.Context, tenantID, userID string) error {
	membership, err := r.GetMembership(ctx, tenantID, userID)
	if err != nil {
		return err
	}

	// Prevent removing the last owner
	if membership.Role == models.RoleOwner {
		// Check if there are other owners
		members, err := r.ListMembers(ctx, tenantID)
		if err != nil {
			return err
		}

		ownerCount := 0
		for _, m := range members {
			if m.Role == models.RoleOwner && m.UserID != userID {
				ownerCount++
			}
		}

		if ownerCount == 0 {
			return apperrors.ErrLastOwnerCannotLeave
		}
	}

	// UPDATE tenant_users SET deleted_at = NOW() WHERE tenant_id = ? AND user_id = ?
	return nil
}

func (r *tenantUserRepository) AcceptInvitation(ctx context.Context, tenantID, userID string) error {
	membership, err := r.GetMembership(ctx, tenantID, userID)
	if err != nil {
		return err
	}

	if membership.Status != models.TenantUserStatusPending {
		return stderrors.New("invitation is not in pending state")
	}

	membership.Status = models.TenantUserStatusActive
	now := membership.CreatedAt // Use proper time in real implementation
	membership.AcceptedAt = &now

	return r.UpdateMembership(ctx, membership)
}

func (r *tenantUserRepository) RevokeAccess(ctx context.Context, tenantID, userID string) error {
	membership, err := r.GetMembership(ctx, tenantID, userID)
	if err != nil {
		return err
	}

	membership.Status = models.TenantUserStatusRevoked
	return r.UpdateMembership(ctx, membership)
}
