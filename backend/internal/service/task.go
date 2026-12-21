package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/internal/repository"
)

// TaskService handles task business logic.
type TaskService struct {
	repository *repository.TaskRepository
}

// TaskListResult represents a paginated task response.
type TaskListResult struct {
	Tasks    []*ent.Task `json:"tasks"`
	Total    int         `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

// NewTaskService creates a new TaskService.
func NewTaskService(
	taskRepository *repository.TaskRepository,
) *TaskService {
	return &TaskService{
		repository: taskRepository,
	}
}

// List retrieves tasks belonging to the specified tenant.
func (s *TaskService) List(
	ctx context.Context,
	tenantID uuid.UUID,
	params repository.TaskListParams,
) (*TaskListResult, error) {

	if s.repository == nil {
		return nil, fmt.Errorf("task repository is not configured")
	}

	if tenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	params.Search = strings.TrimSpace(params.Search)
	params.Status = strings.ToUpper(strings.TrimSpace(params.Status))
	params.Priority = strings.ToUpper(strings.TrimSpace(params.Priority))
	params.SortBy = strings.ToLower(strings.TrimSpace(params.SortBy))
	params.SortOrder = strings.ToLower(strings.TrimSpace(params.SortOrder))

	// Apply pagination defaults.
	if params.Page < 1 {
		params.Page = 1
	}

	if params.Page > 1000000 {
		return nil, fmt.Errorf("page number is too large")
	}

	if params.PageSize < 1 {
		params.PageSize = 10
	}

	if params.PageSize > 100 {
		params.PageSize = 100
	}

	// Validate task status filter.
	if params.Status != "" {
		if err := validateTaskStatus(params.Status); err != nil {
			return nil, err
		}
	}

	// Validate task priority filter.
	if params.Priority != "" {
		if err := validateTaskPriority(params.Priority); err != nil {
			return nil, err
		}
	}

	// Validate sorting.
	if params.SortBy == "" {
		params.SortBy = "created_at"
	}

	if params.SortBy != "title" &&
		params.SortBy != "created_at" {
		return nil, fmt.Errorf("unsupported task sort field")
	}

	if params.SortOrder == "" {
		params.SortOrder = "desc"
	}

	if params.SortOrder != "asc" &&
		params.SortOrder != "desc" {
		return nil, fmt.Errorf("sort_order must be asc or desc")
	}

	tasks, total, err := s.repository.List(
		ctx,
		tenantID,
		params,
	)
	if err != nil {
		return nil, fmt.Errorf("listing tasks: %w", err)
	}

	return &TaskListResult{
		Tasks:    tasks,
		Total:    total,
		Page:     params.Page,
		PageSize: params.PageSize,
	}, nil
}

// Get retrieves one task belonging to the specified tenant.
func (s *TaskService) Get(
	ctx context.Context,
	tenantID uuid.UUID,
	taskID uuid.UUID,
) (*ent.Task, error) {

	if s.repository == nil {
		return nil, fmt.Errorf("task repository is not configured")
	}

	if tenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	if taskID == uuid.Nil {
		return nil, fmt.Errorf("valid task ID is required")
	}

	result, err := s.repository.GetByID(
		ctx,
		tenantID,
		taskID,
	)
	if err != nil {
		return nil, fmt.Errorf("getting task: %w", err)
	}

	return result, nil
}

// Create creates a task inside the authenticated tenant.
func (s *TaskService) Create(
	ctx context.Context,
	params repository.TaskCreateParams,
) (*ent.Task, error) {

	if s.repository == nil {
		return nil, fmt.Errorf("task repository is not configured")
	}

	if params.TenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	if params.ActorID == uuid.Nil {
		return nil, fmt.Errorf("valid authenticated actor ID is required")
	}

	if params.ProjectID == uuid.Nil {
		return nil, fmt.Errorf("valid project ID is required")
	}

	// Normalize user-provided values.
	params.Title = strings.TrimSpace(params.Title)
	params.Description = strings.TrimSpace(params.Description)
	params.Status = strings.ToUpper(strings.TrimSpace(params.Status))
	params.Priority = strings.ToUpper(strings.TrimSpace(params.Priority))

	if err := validateTaskInput(
		params.Title,
		params.Description,
	); err != nil {
		return nil, err
	}

	if params.Status != "" {
		if err := validateTaskStatus(params.Status); err != nil {
			return nil, err
		}
	}

	if params.Priority != "" {
		if err := validateTaskPriority(params.Priority); err != nil {
			return nil, err
		}
	}

	createdTask, err := s.repository.Create(
		ctx,
		params,
	)
	if err != nil {
		return nil, fmt.Errorf("creating task: %w", err)
	}

	return createdTask, nil
}

// Update updates an existing task.
// This operation uses full-update semantics: title, status and priority
// must be supplied. A nil assignee or due date clears that value.
func (s *TaskService) Update(
	ctx context.Context,
	params repository.TaskUpdateParams,
) (*ent.Task, error) {

	if s.repository == nil {
		return nil, fmt.Errorf("task repository is not configured")
	}

	if params.TenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	if params.ActorID == uuid.Nil {
		return nil, fmt.Errorf("valid authenticated actor ID is required")
	}

	if params.TaskID == uuid.Nil {
		return nil, fmt.Errorf("valid task ID is required")
	}

	// Normalize user-provided values.
	params.Title = strings.TrimSpace(params.Title)
	params.Description = strings.TrimSpace(params.Description)
	params.Status = strings.ToUpper(strings.TrimSpace(params.Status))
	params.Priority = strings.ToUpper(strings.TrimSpace(params.Priority))

	if err := validateTaskInput(
		params.Title,
		params.Description,
	); err != nil {
		return nil, err
	}

	if err := validateTaskStatus(params.Status); err != nil {
		return nil, err
	}

	if err := validateTaskPriority(params.Priority); err != nil {
		return nil, err
	}

	updatedTask, err := s.repository.Update(
		ctx,
		params,
	)
	if err != nil {
		return nil, fmt.Errorf("updating task: %w", err)
	}

	return updatedTask, nil
}

// UpdateStatusAsAssignee allows a Team Member to update
// only the status of a task assigned to them.
func (s *TaskService) UpdateStatusAsAssignee(
	ctx context.Context,
	params repository.TaskStatusUpdateParams,
) (*ent.Task, error) {

	if s.repository == nil {
		return nil, fmt.Errorf("task repository is not configured")
	}

	if params.TenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	if params.ActorID == uuid.Nil {
		return nil, fmt.Errorf("valid authenticated actor ID is required")
	}

	if params.TaskID == uuid.Nil {
		return nil, fmt.Errorf("valid task ID is required")
	}

	// Normalize the requested status.
	params.Status = strings.ToUpper(strings.TrimSpace(params.Status))

	if err := validateTaskStatus(params.Status); err != nil {
		return nil, err
	}

	updatedTask, err := s.repository.UpdateStatusAsAssignee(
		ctx,
		params,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"updating assigned task status: %w",
			err,
		)
	}

	return updatedTask, nil
}

// Delete deletes a task belonging to the authenticated tenant.
func (s *TaskService) Delete(
	ctx context.Context,
	params repository.TaskDeleteParams,
) error {

	if s.repository == nil {
		return fmt.Errorf("task repository is not configured")
	}

	if params.TenantID == uuid.Nil {
		return fmt.Errorf("valid tenant ID is required")
	}

	if params.ActorID == uuid.Nil {
		return fmt.Errorf("valid authenticated actor ID is required")
	}

	if params.TaskID == uuid.Nil {
		return fmt.Errorf("valid task ID is required")
	}

	if err := s.repository.Delete(ctx, params); err != nil {
		return fmt.Errorf("deleting task: %w", err)
	}

	return nil
}

// validateTaskInput validates the common task fields.
func validateTaskInput(
	title string,
	description string,
) error {

	if title == "" {
		return fmt.Errorf("task title is required")
	}

	if len(title) > 200 {
		return fmt.Errorf("task title cannot exceed 200 characters")
	}

	if len(description) > 10000 {
		return fmt.Errorf("task description cannot exceed 10000 characters")
	}

	return nil
}

// validateTaskStatus validates the supported task statuses.
func validateTaskStatus(status string) error {

	switch status {
	case "TODO", "IN_PROGRESS", "REVIEW", "DONE":
		return nil

	default:
		return fmt.Errorf("invalid task status")
	}
}

// validateTaskPriority validates the supported task priorities.
func validateTaskPriority(priority string) error {

	switch priority {
	case "LOW", "MEDIUM", "HIGH":
		return nil

	default:
		return fmt.Errorf("invalid task priority")
	}
}
