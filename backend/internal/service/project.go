package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/internal/repository"
)

// ProjectService handles project business logic.
type ProjectService struct {
	repository *repository.ProjectRepository
}

// ProjectListResult represents a paginated project response.
type ProjectListResult struct {
	Projects []*ent.Project `json:"projects"`
	Total    int            `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
}

// NewProjectService creates a new ProjectService.
func NewProjectService(
	projectRepository *repository.ProjectRepository,
) *ProjectService {
	return &ProjectService{
		repository: projectRepository,
	}
}

// List retrieves projects belonging to the specified tenant.
func (s *ProjectService) List(
	ctx context.Context,
	tenantID uuid.UUID,
	params repository.ProjectListParams,
) (*ProjectListResult, error) {
	if s.repository == nil {
		return nil, fmt.Errorf("project repository is not configured")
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

	projects, total, err := s.repository.List(
		ctx,
		tenantID,
		params,
	)
	if err != nil {
		return nil, fmt.Errorf("listing projects: %w", err)
	}

	return &ProjectListResult{
		Projects: projects,
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
	}, nil
}

// Get retrieves one project belonging to the specified tenant.
func (s *ProjectService) Get(
	ctx context.Context,
	tenantID uuid.UUID,
	projectID uuid.UUID,
) (*ent.Project, error) {
	if s.repository == nil {
		return nil, fmt.Errorf("project repository is not configured")
	}

	if tenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	if projectID == uuid.Nil {
		return nil, fmt.Errorf("valid project ID is required")
	}

	result, err := s.repository.GetByID(
		ctx,
		tenantID,
		projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("getting project: %w", err)
	}

	return result, nil
}

// Create creates a project and its audit record.
// TenantID and ActorID must come from verified authentication context.
func (s *ProjectService) Create(
	ctx context.Context,
	params repository.ProjectCreateParams,
) (*ent.Project, error) {
	if s.repository == nil {
		return nil, fmt.Errorf("project repository is not configured")
	}

	if params.TenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	if params.ActorID == uuid.Nil {
		return nil, fmt.Errorf("valid authenticated user ID is required")
	}

	if params.ManagerID == uuid.Nil {
		return nil, fmt.Errorf("valid project manager ID is required")
	}

	createdProject, err := s.repository.Create(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("creating project: %w", err)
	}

	return createdProject, nil
}

// Update updates a project belonging to the specified tenant
// and records the update in the audit log.
//
// TenantID and ActorID must come from verified authentication context.
// A nil ManagerID retains the existing project manager.
func (s *ProjectService) Update(
	ctx context.Context,
	params repository.ProjectUpdateParams,
) (*ent.Project, error) {
	if s.repository == nil {
		return nil, fmt.Errorf("project repository is not configured")
	}

	if params.TenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	if params.ActorID == uuid.Nil {
		return nil, fmt.Errorf("valid authenticated user ID is required")
	}

	if params.ProjectID == uuid.Nil {
		return nil, fmt.Errorf("valid project ID is required")
	}

	updatedProject, err := s.repository.Update(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("updating project: %w", err)
	}

	return updatedProject, nil
}

// Delete deletes a project belonging to the specified tenant
// and records the deletion in the audit log.
//
// TenantID and ActorID must come from verified authentication context.
func (s *ProjectService) Delete(
	ctx context.Context,
	params repository.ProjectDeleteParams,
) error {
	if s.repository == nil {
		return fmt.Errorf("project repository is not configured")
	}

	if params.TenantID == uuid.Nil {
		return fmt.Errorf("valid tenant ID is required")
	}

	if params.ActorID == uuid.Nil {
		return fmt.Errorf("valid authenticated user ID is required")
	}

	if params.ProjectID == uuid.Nil {
		return fmt.Errorf("valid project ID is required")
	}

	if err := s.repository.Delete(ctx, params); err != nil {
		return fmt.Errorf("deleting project: %w", err)
	}

	return nil
}

// ListMembers retrieves members belonging to a tenant's project.
func (s *ProjectService) ListMembers(
	ctx context.Context,
	tenantID uuid.UUID,
	projectID uuid.UUID,
) ([]*ent.ProjectMember, error) {
	if s.repository == nil {
		return nil, fmt.Errorf("project repository is not configured")
	}

	if tenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	if projectID == uuid.Nil {
		return nil, fmt.Errorf("valid project ID is required")
	}

	members, err := s.repository.ListMembers(
		ctx,
		tenantID,
		projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing project members: %w", err)
	}

	return members, nil
}

// AddMember adds an existing organization user to a project.
// TenantID and ActorID must come from verified authentication context.
func (s *ProjectService) AddMember(
	ctx context.Context,
	params repository.ProjectMemberCreateParams,
) (*ent.ProjectMember, error) {
	if s.repository == nil {
		return nil, fmt.Errorf("project repository is not configured")
	}

	if params.TenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	if params.ActorID == uuid.Nil {
		return nil, fmt.Errorf("valid authenticated user ID is required")
	}

	if params.ProjectID == uuid.Nil {
		return nil, fmt.Errorf("valid project ID is required")
	}

	if params.UserID == uuid.Nil {
		return nil, fmt.Errorf("valid member user ID is required")
	}

	member, err := s.repository.AddMember(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("adding project member: %w", err)
	}

	return member, nil
}

// RemoveMember removes a user from a project.
// TenantID and ActorID must come from verified authentication context.
func (s *ProjectService) RemoveMember(
	ctx context.Context,
	params repository.ProjectMemberDeleteParams,
) error {
	if s.repository == nil {
		return fmt.Errorf("project repository is not configured")
	}

	if params.TenantID == uuid.Nil {
		return fmt.Errorf("valid tenant ID is required")
	}

	if params.ActorID == uuid.Nil {
		return fmt.Errorf("valid authenticated user ID is required")
	}

	if params.ProjectID == uuid.Nil {
		return fmt.Errorf("valid project ID is required")
	}

	if params.UserID == uuid.Nil {
		return fmt.Errorf("valid member user ID is required")
	}

	if err := s.repository.RemoveMember(ctx, params); err != nil {
		return fmt.Errorf("removing project member: %w", err)
	}

	return nil
}
