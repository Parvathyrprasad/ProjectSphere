package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/internal/repository"
)

// ProjectMemberService handles project membership business operations.
type ProjectMemberService struct {
	repository *repository.ProjectMemberRepository
}

// NewProjectMemberService creates a ProjectMemberService.
func NewProjectMemberService(
	projectMemberRepository *repository.ProjectMemberRepository,
) *ProjectMemberService {
	return &ProjectMemberService{
		repository: projectMemberRepository,
	}
}

// List retrieves project members.
func (s *ProjectMemberService) List(
	ctx context.Context,
	tenantID uuid.UUID,
	actorID uuid.UUID,
	projectID uuid.UUID,
) ([]*ent.ProjectMember, error) {
	if s.repository == nil {
		return nil, fmt.Errorf("project member repository is not configured")
	}

	if tenantID == uuid.Nil ||
		actorID == uuid.Nil ||
		projectID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant, actor and project IDs are required")
	}

	return s.repository.List(ctx, tenantID, actorID, projectID)
}

// AvailableUsers retrieves active Team Members who are not already
// added to the specified project.
func (s *ProjectMemberService) AvailableUsers(
	ctx context.Context,
	tenantID uuid.UUID,
	actorID uuid.UUID,
	projectID uuid.UUID,
) ([]*ent.User, error) {
	if s.repository == nil {
		return nil, fmt.Errorf("project member repository is not configured")
	}

	if tenantID == uuid.Nil ||
		actorID == uuid.Nil ||
		projectID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant, actor and project IDs are required")
	}

	return s.repository.AvailableUsers(
		ctx,
		tenantID,
		actorID,
		projectID,
	)
}

// Add adds an active Team Member to a project.
func (s *ProjectMemberService) Add(
	ctx context.Context,
	tenantID uuid.UUID,
	actorID uuid.UUID,
	projectID uuid.UUID,
	userID uuid.UUID,
) error {
	if s.repository == nil {
		return fmt.Errorf("project member repository is not configured")
	}

	if tenantID == uuid.Nil ||
		actorID == uuid.Nil ||
		projectID == uuid.Nil ||
		userID == uuid.Nil {
		return fmt.Errorf("valid tenant, actor, project and user IDs are required")
	}

	return s.repository.Add(
		ctx,
		tenantID,
		actorID,
		projectID,
		userID,
	)
}

// Remove removes a project member when the membership rules permit it.
func (s *ProjectMemberService) Remove(
	ctx context.Context,
	tenantID uuid.UUID,
	actorID uuid.UUID,
	projectID uuid.UUID,
	userID uuid.UUID,
) error {
	if s.repository == nil {
		return fmt.Errorf("project member repository is not configured")
	}

	if tenantID == uuid.Nil ||
		actorID == uuid.Nil ||
		projectID == uuid.Nil ||
		userID == uuid.Nil {
		return fmt.Errorf("valid tenant, actor, project and user IDs are required")
	}

	return s.repository.Remove(
		ctx,
		tenantID,
		actorID,
		projectID,
		userID,
	)
}