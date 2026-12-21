package service

import (
	"context"
	"fmt"
	"net/mail"
	"regexp"
	"strings"

	"github.com/google/uuid"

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
		return nil, fmt.Errorf("status must be ACTIVE or INACTIVE")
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

// Create validates and creates a tenant.
func (s *TenantService) Create(
	ctx context.Context,
	params repository.TenantCreateParams,
) (*ent.Tenant, error) {

	if s.repository == nil {
		return nil, fmt.Errorf("tenant repository is not configured")
	}

	if params.ActorID == uuid.Nil {
		return nil, fmt.Errorf("valid Super Admin ID is required")
	}

	params.Name = strings.TrimSpace(params.Name)
	params.Slug = strings.ToLower(strings.TrimSpace(params.Slug))
	params.ContactEmail = strings.ToLower(
		strings.TrimSpace(params.ContactEmail),
	)

	if params.Name == "" {
		return nil, fmt.Errorf("tenant name is required")
	}

	if params.Slug == "" {
		return nil, fmt.Errorf("tenant slug is required")
	}

	if !tenantSlugPattern.MatchString(params.Slug) {
		return nil, fmt.Errorf(
			"tenant slug must contain lowercase letters, numbers and hyphens only",
		)
	}

	if params.ContactEmail == "" {
		return nil, fmt.Errorf("contact email is required")
	}

	parsedEmail, err := mail.ParseAddress(params.ContactEmail)
	if err != nil || parsedEmail.Address != params.ContactEmail {
		return nil, fmt.Errorf("valid contact email is required")
	}

	createdTenant, err := s.repository.Create(ctx, params)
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

// GetProfile retrieves the authenticated organization's profile.
func (s *TenantService) GetProfile(
	ctx context.Context,
	tenantID uuid.UUID,
) (*ent.Tenant, error) {

	if s.repository == nil {
		return nil, fmt.Errorf("tenant repository is not configured")
	}

	if tenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	tenant, err := s.repository.GetProfile(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf("getting organization profile: %w", err)
	}

	return tenant, nil
}

// UpdateProfile validates and updates an organization's profile.
func (s *TenantService) UpdateProfile(
	ctx context.Context,
	params repository.TenantProfileUpdateParams,
) (*ent.Tenant, error) {

	if s.repository == nil {
		return nil, fmt.Errorf("tenant repository is not configured")
	}

	if params.ActorID == uuid.Nil {
		return nil, fmt.Errorf("valid organization admin ID is required")
	}

	if params.TenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	params.Name = strings.TrimSpace(params.Name)
	params.ContactEmail = strings.ToLower(
		strings.TrimSpace(params.ContactEmail),
	)

	if params.Name == "" || params.ContactEmail == "" {
		return nil, repository.ErrInvalidTenantProfile
	}

	parsedEmail, err := mail.ParseAddress(params.ContactEmail)
	if err != nil || parsedEmail.Address != params.ContactEmail {
		return nil, repository.ErrInvalidTenantProfile
	}

	updatedTenant, err := s.repository.UpdateProfile(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("updating organization profile: %w", err)
	}

	return updatedTenant, nil
}
