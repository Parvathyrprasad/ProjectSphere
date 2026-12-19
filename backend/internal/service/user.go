package service

import (
	"context"
	"fmt"
	"net/mail"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/internal/repository"
)

// UserService handles user business logic.
type UserService struct {
	repository *repository.UserRepository
}

// UserListResult represents a paginated user response.
type UserListResult struct {
	Users    []*ent.User `json:"users"`
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

// UserCreateInput contains user creation details.
// Password is plain text only inside the service layer.
// The repository receives only the bcrypt hash.
type UserCreateInput struct {
	TenantID uuid.UUID
	ActorID  uuid.UUID
	FullName string
	Email    string
	Password string
	Role     string
}

// UserUpdateInput contains user update details.
// An empty password retains the existing password.
// A nil IsActive retains the existing active status.
type UserUpdateInput struct {
	TenantID uuid.UUID
	ActorID  uuid.UUID
	UserID   uuid.UUID
	FullName string
	Email    string
	Password string
	Role     string
	IsActive *bool
}

// NewUserService creates a new UserService.
func NewUserService(
	userRepository *repository.UserRepository,
) *UserService {
	return &UserService{
		repository: userRepository,
	}
}

// List retrieves users belonging to the specified tenant.
func (s *UserService) List(
	ctx context.Context,
	tenantID uuid.UUID,
	params repository.UserListParams,
) (*UserListResult, error) {

	if s.repository == nil {
		return nil, fmt.Errorf("user repository is not configured")
	}

	if tenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	if params.Page < 1 {
		params.Page = 1
	}

	if params.PageSize < 1 {
		params.PageSize = 10
	}

	if params.PageSize > 100 {
		params.PageSize = 100
	}

	users, total, err := s.repository.List(
		ctx,
		tenantID,
		params,
	)
	if err != nil {
		return nil, fmt.Errorf("listing users: %w", err)
	}

	return &UserListResult{
		Users:    users,
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
	}, nil
}

// Get retrieves one user belonging to the specified tenant.
func (s *UserService) Get(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
) (*ent.User, error) {

	if s.repository == nil {
		return nil, fmt.Errorf("user repository is not configured")
	}

	if tenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	if userID == uuid.Nil {
		return nil, fmt.Errorf("valid user ID is required")
	}

	result, err := s.repository.GetByID(
		ctx,
		tenantID,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("getting user: %w", err)
	}

	return result, nil
}

// Create creates a tenant user.
// The password is hashed with bcrypt before reaching the repository.
func (s *UserService) Create(
	ctx context.Context,
	input UserCreateInput,
) (*ent.User, error) {

	if s.repository == nil {
		return nil, fmt.Errorf("user repository is not configured")
	}

	if input.TenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	if input.ActorID == uuid.Nil {
		return nil, fmt.Errorf("valid authenticated actor ID is required")
	}

	input.FullName = strings.TrimSpace(input.FullName)
	input.Email = normalizeEmail(input.Email)
	input.Role = strings.ToUpper(strings.TrimSpace(input.Role))

	if err := validateUserInput(
		input.FullName,
		input.Email,
	); err != nil {
		return nil, err
	}

	if err := validatePassword(input.Password); err != nil {
		return nil, err
	}

	if err := validateTenantRole(input.Role); err != nil {
		return nil, err
	}

	// Hash the password before storing it.
	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(input.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, fmt.Errorf("hashing user password: %w", err)
	}

	createdUser, err := s.repository.Create(
		ctx,
		repository.UserCreateParams{
			TenantID:     input.TenantID,
			ActorID:      input.ActorID,
			FullName:     input.FullName,
			Email:        input.Email,
			PasswordHash: string(passwordHash),
			Role:         input.Role,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("creating user: %w", err)
	}

	return createdUser, nil
}

// Update updates a tenant user.
// Self-deactivation and self-role changes are rejected.
// If a new password is supplied, it is hashed before storage.
func (s *UserService) Update(
	ctx context.Context,
	input UserUpdateInput,
) (*ent.User, error) {

	if s.repository == nil {
		return nil, fmt.Errorf("user repository is not configured")
	}

	if input.TenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	if input.ActorID == uuid.Nil {
		return nil, fmt.Errorf("valid authenticated actor ID is required")
	}

	if input.UserID == uuid.Nil {
		return nil, fmt.Errorf("valid user ID is required")
	}

	input.FullName = strings.TrimSpace(input.FullName)
	input.Email = normalizeEmail(input.Email)
	input.Role = strings.ToUpper(strings.TrimSpace(input.Role))

	// Prevent an admin from deactivating their own account.
	if input.ActorID == input.UserID &&
		input.IsActive != nil &&
		!*input.IsActive {
		return nil, repository.ErrCannotDeactivateSelf
	}

	// Prevent an admin from changing their own role.
	if input.ActorID == input.UserID &&
		input.Role != "" &&
		input.Role != "ORG_ADMIN" {
		return nil, repository.ErrCannotChangeOwnRole
	}

	if err := validateUserInput(
		input.FullName,
		input.Email,
	); err != nil {
		return nil, err
	}

	var passwordHash string

	// An empty password means keep the existing password.
	if input.Password != "" {

		if err := validatePassword(input.Password); err != nil {
			return nil, err
		}

		hash, err := bcrypt.GenerateFromPassword(
			[]byte(input.Password),
			bcrypt.DefaultCost,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"hashing updated password: %w",
				err,
			)
		}

		passwordHash = string(hash)
	}

	if input.Role != "" {
		if err := validateTenantRole(input.Role); err != nil {
			return nil, err
		}
	}

	updatedUser, err := s.repository.Update(
		ctx,
		repository.UserUpdateParams{
			TenantID:     input.TenantID,
			ActorID:      input.ActorID,
			UserID:       input.UserID,
			FullName:     input.FullName,
			Email:        input.Email,
			PasswordHash: passwordHash,
			Role:         input.Role,
			IsActive:     input.IsActive,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("updating user: %w", err)
	}

	return updatedUser, nil
}

// Deactivate safely deactivates a tenant user.
// Historical relationships and audit records are preserved.
func (s *UserService) Deactivate(
	ctx context.Context,
	params repository.UserDeleteParams,
) error {

	if s.repository == nil {
		return fmt.Errorf("user repository is not configured")
	}

	if params.TenantID == uuid.Nil {
		return fmt.Errorf("valid tenant ID is required")
	}

	if params.ActorID == uuid.Nil {
		return fmt.Errorf("valid authenticated actor ID is required")
	}

	if params.UserID == uuid.Nil {
		return fmt.Errorf("valid user ID is required")
	}

	// Prevent self-deactivation at the service layer too.
	if params.ActorID == params.UserID {
		return repository.ErrCannotDeactivateSelf
	}

	if err := s.repository.Deactivate(ctx, params); err != nil {
		return fmt.Errorf("deactivating user: %w", err)
	}

	return nil
}

// normalizeEmail trims whitespace and converts email to lowercase.
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// validateUserInput validates common user fields.
func validateUserInput(
	fullName string,
	email string,
) error {

	if fullName == "" {
		return fmt.Errorf("full name is required")
	}

	if len(fullName) > 150 {
		return fmt.Errorf("full name cannot exceed 150 characters")
	}

	if email == "" || len(email) > 254 {
		return fmt.Errorf("valid email address is required")
	}

	parsedEmail, err := mail.ParseAddress(email)
	if err != nil || parsedEmail.Address != email {
		return fmt.Errorf("invalid email address")
	}

	return nil
}

// validatePassword validates passwords before bcrypt hashing.
// Bcrypt accepts passwords up to 72 bytes.
func validatePassword(password string) error {

	if len(password) < 8 {
		return fmt.Errorf("password must contain at least 8 characters")
	}

	if len([]byte(password)) > 72 {
		return fmt.Errorf("password cannot exceed 72 bytes")
	}

	return nil
}

// validateTenantRole prevents tenant admins from assigning Super Admin.
func validateTenantRole(role string) error {

	switch role {
	case "ORG_ADMIN", "PROJECT_MANAGER", "TEAM_MEMBER":
		return nil

	default:
		return repository.ErrInvalidUserRole
	}
}
