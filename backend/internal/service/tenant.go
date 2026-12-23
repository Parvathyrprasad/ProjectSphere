package service

import (
	"context"
	"fmt"
	"net/mail"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/internal/repository"
)

var tenantSlugPattern = regexp.MustCompile(
	`^[a-z0-9]+(?:-[a-z0-9]+)*$`,
)

// TenantService handles tenant business logic.
type TenantService struct {
	repository *repository.TenantRepository
}

// TenantListResult represents a paginated tenant response.
type TenantListResult struct {
	Tenants  []*ent.Tenant `json:"tenants"`
	Total    int           `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"page_size"`
}

// TenantCreateParams contains organization and first-admin details.
// The plaintext password is handled only by the service layer.
type TenantCreateParams struct {
	ActorID       uuid.UUID
	Name          string
	Slug          string
	ContactEmail  string
	AdminFullName string
	AdminEmail    string
	AdminPassword string
}

// NewTenantService creates a new TenantService.
func NewTenantService(
	tenantRepository *repository.TenantRepository,
) *TenantService {
	return &TenantService{
		repository: tenantRepository,
	}
}

// List retrieves tenants with validated filters and pagination.
func (s *TenantService) List(
	ctx context.Context,
	params repository.TenantListParams,
) (*TenantListResult, error) {

	if s.repository == nil {
		return nil, fmt.Errorf("tenant repository is not configured")
	}

	params.Search = strings.TrimSpace(params.Search)
	params.Status = strings.ToUpper(strings.TrimSpace(params.Status))

	if params.Status != "" &&
		params.Status != "ACTIVE" &&
		params.Status != "INACTIVE" {
		return nil, fmt.Errorf(
			"status must be ACTIVE or INACTIVE",
		)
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

	tenants, total, err := s.repository.List(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("listing tenants: %w", err)
	}

	return &TenantListResult{
		Tenants:  tenants,
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
	}, nil
}

// Create validates the organization and first-admin details,
// hashes the password, and creates both records through the repository.
func (s *TenantService) Create(
	ctx context.Context,
	params TenantCreateParams,
) (*ent.Tenant, error) {

	if s.repository == nil {
		return nil, fmt.Errorf("tenant repository is not configured")
	}

	if params.ActorID == uuid.Nil {
		return nil, fmt.Errorf("valid Super Admin ID is required")
	}

	// Normalize organization fields.
	params.Name = strings.TrimSpace(params.Name)
	params.Slug = strings.ToLower(
		strings.TrimSpace(params.Slug),
	)
	params.ContactEmail = strings.ToLower(
		strings.TrimSpace(params.ContactEmail),
	)

	// Normalize first-admin details.
	params.AdminFullName = strings.TrimSpace(
		params.AdminFullName,
	)
	params.AdminEmail = strings.ToLower(
		strings.TrimSpace(params.AdminEmail),
	)

	// Validate organization name.
	if params.Name == "" {
		return nil, fmt.Errorf("tenant name is required")
	}

	if len(params.Name) > 120 {
		return nil, fmt.Errorf(
			"tenant name cannot exceed 120 characters",
		)
	}

	// Validate organization slug.
	if params.Slug == "" {
		return nil, fmt.Errorf("tenant slug is required")
	}

	if !tenantSlugPattern.MatchString(params.Slug) {
		return nil, fmt.Errorf(
			"tenant slug must contain lowercase letters, numbers and hyphens only",
		)
	}

	// Validate organization contact email.
	if !isValidEmail(params.ContactEmail) {
		return nil, fmt.Errorf("valid contact email is required")
	}

	// Validate first-admin name.
	if params.AdminFullName == "" {
		return nil, fmt.Errorf("organization admin name is required")
	}

	if len(params.AdminFullName) > 120 {
		return nil, fmt.Errorf(
			"organization admin name cannot exceed 120 characters",
		)
	}

	// Validate first-admin email.
	if !isValidEmail(params.AdminEmail) {
		return nil, fmt.Errorf(
			"valid organization admin email is required",
		)
	}

	// Validate password length.
	// bcrypt supports a maximum input length of 72 bytes.
	passwordLength := len([]byte(params.AdminPassword))

	if passwordLength < 8 {
		return nil, fmt.Errorf(
			"organization admin password must contain at least 8 characters",
		)
	}

	if passwordLength > 72 {
		return nil, fmt.Errorf(
			"organization admin password cannot exceed 72 bytes",
		)
	}

	// Hash the password before passing it to the repository.
	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(params.AdminPassword),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"hashing organization admin password: %w",
			err,
		)
	}

	// Pass only the password hash to the repository.
	createdTenant, err := s.repository.Create(
		ctx,
		repository.TenantCreateParams{
			ActorID:           params.ActorID,
			Name:              params.Name,
			Slug:              params.Slug,
			ContactEmail:      params.ContactEmail,
			AdminFullName:     params.AdminFullName,
			AdminEmail:        params.AdminEmail,
			AdminPasswordHash: string(passwordHash),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("creating tenant: %w", err)
	}

	return createdTenant, nil
}

// UpdateStatus validates and updates a tenant's status.
func (s *TenantService) UpdateStatus(
	ctx context.Context,
	params repository.TenantStatusUpdateParams,
) (*ent.Tenant, error) {

	if s.repository == nil {
		return nil, fmt.Errorf("tenant repository is not configured")
	}

	if params.ActorID == uuid.Nil {
		return nil, fmt.Errorf("valid Super Admin ID is required")
	}

	if params.TenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	params.Status = strings.ToUpper(
		strings.TrimSpace(params.Status),
	)

	if params.Status != "ACTIVE" &&
		params.Status != "INACTIVE" {
		return nil, repository.ErrInvalidTenantStatus
	}

	updatedTenant, err := s.repository.UpdateStatus(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("updating tenant status: %w", err)
	}

	return updatedTenant, nil
}

// isValidEmail validates an email address.
func isValidEmail(value string) bool {
	if value == "" {
		return false
	}

	parsedEmail, err := mail.ParseAddress(value)

	return err == nil && parsedEmail.Address == value
}
