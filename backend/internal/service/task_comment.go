package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/internal/repository"
)

// TaskCommentService handles task comment business logic.
type TaskCommentService struct {
	repository *repository.TaskCommentRepository
}

// NewTaskCommentService creates a new TaskCommentService.
func NewTaskCommentService(
	commentRepository *repository.TaskCommentRepository,
) *TaskCommentService {
	return &TaskCommentService{
		repository: commentRepository,
	}
}

// List retrieves comments belonging to a task within the tenant.
func (s *TaskCommentService) List(
	ctx context.Context,
	tenantID uuid.UUID,
	taskID uuid.UUID,
) ([]*ent.TaskComment, error) {

	if s.repository == nil {
		return nil, fmt.Errorf(
			"task comment repository is not configured",
		)
	}

	if tenantID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid tenant ID is required",
		)
	}

	if taskID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid task ID is required",
		)
	}

	comments, err := s.repository.List(
		ctx,
		tenantID,
		taskID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"listing task comments: %w",
			err,
		)
	}

	return comments, nil
}

// Create creates a comment using the authenticated user's identity.
func (s *TaskCommentService) Create(
	ctx context.Context,
	params repository.TaskCommentCreateParams,
) (*ent.TaskComment, error) {

	if s.repository == nil {
		return nil, fmt.Errorf(
			"task comment repository is not configured",
		)
	}

	if params.TenantID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid tenant ID is required",
		)
	}

	if params.TaskID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid task ID is required",
		)
	}

	if params.AuthorID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid authenticated author ID is required",
		)
	}

	// Normalize the comment before validation.
	params.Body = strings.TrimSpace(params.Body)

	if params.Body == "" {
		return nil, fmt.Errorf(
			"comment body is required",
		)
	}

	createdComment, err := s.repository.Create(
		ctx,
		params,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"creating task comment: %w",
			err,
		)
	}

	return createdComment, nil
}
