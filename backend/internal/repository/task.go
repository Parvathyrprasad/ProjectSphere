package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/ent/predicate"
	"github.com/projectsphere/backend/ent/project"
	"github.com/projectsphere/backend/ent/projectmember"
	"github.com/projectsphere/backend/ent/task"
	"github.com/projectsphere/backend/ent/user"
)

var (
	ErrTaskNotFound = errors.New(
		"task not found",
	)

	ErrTaskProjectNotFound = errors.New(
		"project not found in tenant",
	)

	ErrTaskAssigneeNotFound = errors.New(
		"active task assignee not found in tenant",
	)

	ErrTaskAssigneeNotProjectMember = errors.New(
		"task assignee is not a member of the project",
	)

	ErrTaskNotAssignedToActor = errors.New(
		"task is not assigned to the authenticated user",
	)

	ErrTaskHasRelatedRecords = errors.New(
		"task has comments or attachments and cannot be deleted",
	)
)

// TaskRepository handles database operations for tasks.
type TaskRepository struct {
	client *ent.Client
}

// TaskListParams contains task-list filters.
type TaskListParams struct {
	Search     string
	ProjectID  uuid.UUID
	AssigneeID uuid.UUID
	Status     string
	Priority   string
	SortBy     string
	SortOrder  string
	Page       int
	PageSize   int
}

// TaskCreateParams contains data required to create a task.
type TaskCreateParams struct {
	TenantID    uuid.UUID
	ActorID     uuid.UUID
	ProjectID   uuid.UUID
	AssigneeID  uuid.UUID
	Title       string
	Description string
	Status      string
	Priority    string
	DueDate     *time.Time
}

// TaskUpdateParams contains data required to update a task.
type TaskUpdateParams struct {
	TenantID    uuid.UUID
	ActorID     uuid.UUID
	TaskID      uuid.UUID
	AssigneeID  uuid.UUID
	Title       string
	Description string
	Status      string
	Priority    string
	DueDate     *time.Time
}

// TaskStatusUpdateParams contains data required for an assignee
// to update only the status of their assigned task.
type TaskStatusUpdateParams struct {
	TenantID uuid.UUID
	ActorID  uuid.UUID
	TaskID   uuid.UUID
	Status   string
}

// TaskDeleteParams contains data required to delete a task.
type TaskDeleteParams struct {
	TenantID uuid.UUID
	ActorID  uuid.UUID
	TaskID   uuid.UUID
}

// NewTaskRepository creates a new TaskRepository.
func NewTaskRepository(client *ent.Client) *TaskRepository {
	return &TaskRepository{
		client: client,
	}
}

// List retrieves tasks belonging only to the specified tenant.
func (r *TaskRepository) List(
	ctx context.Context,
	tenantID uuid.UUID,
	params TaskListParams,
) ([]*ent.Task, int, error) {

	if r.client == nil {
		return nil, 0, fmt.Errorf(
			"task repository has no database client",
		)
	}

	if tenantID == uuid.Nil {
		return nil, 0, fmt.Errorf(
			"valid tenant ID is required",
		)
	}

	params, err := normalizeTaskListParams(params)
	if err != nil {
		return nil, 0, err
	}

	conditions := []predicate.Task{
		task.TenantIDEQ(tenantID),
	}

	if params.Search != "" {
		conditions = append(
			conditions,
			task.Or(
				task.TitleContainsFold(params.Search),
				task.DescriptionContainsFold(params.Search),
			),
		)
	}

	if params.ProjectID != uuid.Nil {
		conditions = append(
			conditions,
			task.ProjectIDEQ(params.ProjectID),
		)
	}

	if params.AssigneeID != uuid.Nil {
		conditions = append(
			conditions,
			task.AssigneeIDEQ(params.AssigneeID),
		)
	}

	if params.Status != "" {
		conditions = append(
			conditions,
			task.StatusEQ(task.Status(params.Status)),
		)
	}

	if params.Priority != "" {
		conditions = append(
			conditions,
			task.PriorityEQ(task.Priority(params.Priority)),
		)
	}

	total, err := r.client.Task.Query().
		Where(conditions...).
		Count(ctx)

	if err != nil {
		return nil, 0, fmt.Errorf(
			"counting tenant tasks: %w",
			err,
		)
	}

	orderOption := sql.OrderDesc()

	if params.SortOrder == "asc" {
		orderOption = sql.OrderAsc()
	}

	query := r.client.Task.Query().
		Where(conditions...)

	switch params.SortBy {
	case "title":
		query = query.Order(task.ByTitle(orderOption))

	case "created_at":
		query = query.Order(task.ByCreatedAt(orderOption))
	}

	offset := (params.Page - 1) * params.PageSize

	tasks, err := query.
		Limit(params.PageSize).
		Offset(offset).
		All(ctx)

	if err != nil {
		return nil, 0, fmt.Errorf(
			"listing tenant tasks: %w",
			err,
		)
	}

	return tasks, total, nil
}

// GetByID retrieves one task belonging to the specified tenant.
func (r *TaskRepository) GetByID(
	ctx context.Context,
	tenantID uuid.UUID,
	taskID uuid.UUID,
) (*ent.Task, error) {

	if r.client == nil {
		return nil, fmt.Errorf(
			"task repository has no database client",
		)
	}

	if tenantID == uuid.Nil || taskID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid tenant and task IDs are required",
		)
	}

	result, err := r.client.Task.Query().
		Where(
			task.ID(taskID),
			task.TenantIDEQ(tenantID),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return nil, ErrTaskNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"getting tenant task: %w",
			err,
		)
	}

	return result, nil
}

// Create creates a task, its notification and its audit record
// in one database transaction.
func (r *TaskRepository) Create(
	ctx context.Context,
	params TaskCreateParams,
) (*ent.Task, error) {

	if r.client == nil {
		return nil, fmt.Errorf(
			"task repository has no database client",
		)
	}

	if params.TenantID == uuid.Nil ||
		params.ActorID == uuid.Nil ||
		params.ProjectID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid tenant, actor and project IDs are required",
		)
	}

	params.Title = strings.TrimSpace(params.Title)
	params.Description = strings.TrimSpace(params.Description)
	params.Status = strings.ToUpper(strings.TrimSpace(params.Status))
	params.Priority = strings.ToUpper(strings.TrimSpace(params.Priority))

	if err := validateTaskFields(
		params.Title,
		params.Description,
		params.Status,
		params.Priority,
	); err != nil {
		return nil, err
	}

	if params.Status == "" {
		params.Status = "TODO"
	}

	if params.Priority == "" {
		params.Priority = "MEDIUM"
	}

	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"starting task creation transaction: %w",
			err,
		)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	if err := validateTaskActor(
		ctx,
		tx,
		params.TenantID,
		params.ActorID,
	); err != nil {
		return nil, err
	}

	if err := validateTaskProject(
		ctx,
		tx,
		params.TenantID,
		params.ProjectID,
	); err != nil {
		return nil, err
	}

	if params.AssigneeID != uuid.Nil {
		if err := validateTaskAssignee(
			ctx,
			tx,
			params.TenantID,
			params.ProjectID,
			params.AssigneeID,
		); err != nil {
			return nil, err
		}
	}

	createQuery := tx.Task.Create().
		SetTenantID(params.TenantID).
		SetProjectID(params.ProjectID).
		SetCreatedByID(params.ActorID).
		SetTitle(params.Title).
		SetDescription(params.Description).
		SetStatus(task.Status(params.Status)).
		SetPriority(task.Priority(params.Priority))

	if params.AssigneeID != uuid.Nil {
		createQuery.SetAssigneeID(params.AssigneeID)
	}

	if params.DueDate != nil {
		createQuery.SetDueDate(*params.DueDate)
	}

	createdTask, err := createQuery.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"creating task: %w",
			err,
		)
	}

	// Use the assignee actually stored on the task.
	if createdTask.AssigneeID != nil {
		if err := createTaskAssignmentNotification(
			ctx,
			tx,
			createdTask.TenantID,
			*createdTask.AssigneeID,
			"New Task Assigned",
			fmt.Sprintf(
				"You have been assigned a new task: %s",
				createdTask.Title,
			),
		); err != nil {
			return nil, err
		}
	}

	_, err = tx.AuditLog.Create().
		SetTenantID(params.TenantID).
		SetActorID(params.ActorID).
		SetAction("task_created").
		SetEntityType("task").
		SetEntityID(createdTask.ID.String()).
		SetMetadata(map[string]interface{}{
			"title":       createdTask.Title,
			"project_id":  params.ProjectID.String(),
			"assignee_id": taskAssigneeIDString(createdTask.AssigneeID),
			"status":      string(createdTask.Status),
			"priority":    string(createdTask.Priority),
		}).
		Save(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"creating task audit log: %w",
			err,
		)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf(
			"committing task creation transaction: %w",
			err,
		)
	}

	return createdTask, nil
}

// Update updates a task belonging to the authenticated tenant.
// A nil AssigneeID clears the existing assignee.
// A nil DueDate clears the existing due date.
func (r *TaskRepository) Update(
	ctx context.Context,
	params TaskUpdateParams,
) (*ent.Task, error) {

	if r.client == nil {
		return nil, fmt.Errorf(
			"task repository has no database client",
		)
	}

	if params.TenantID == uuid.Nil ||
		params.ActorID == uuid.Nil ||
		params.TaskID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid tenant, actor and task IDs are required",
		)
	}

	params.Title = strings.TrimSpace(params.Title)
	params.Description = strings.TrimSpace(params.Description)
	params.Status = strings.ToUpper(strings.TrimSpace(params.Status))
	params.Priority = strings.ToUpper(strings.TrimSpace(params.Priority))

	if err := validateTaskFields(
		params.Title,
		params.Description,
		params.Status,
		params.Priority,
	); err != nil {
		return nil, err
	}

	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"starting task update transaction: %w",
			err,
		)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	if err := validateTaskActor(
		ctx,
		tx,
		params.TenantID,
		params.ActorID,
	); err != nil {
		return nil, err
	}

	existingTask, err := tx.Task.Query().
		Where(
			task.ID(params.TaskID),
			task.TenantIDEQ(params.TenantID),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return nil, ErrTaskNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"getting task for update: %w",
			err,
		)
	}

	if err := validateTaskProject(
		ctx,
		tx,
		params.TenantID,
		existingTask.ProjectID,
	); err != nil {
		return nil, err
	}

	if params.AssigneeID != uuid.Nil {
		if err := validateTaskAssignee(
			ctx,
			tx,
			params.TenantID,
			existingTask.ProjectID,
			params.AssigneeID,
		); err != nil {
			return nil, err
		}
	}

	assigneeChanged := params.AssigneeID != uuid.Nil &&
		(existingTask.AssigneeID == nil ||
			*existingTask.AssigneeID != params.AssigneeID)

	updateQuery := tx.Task.UpdateOneID(params.TaskID).
		SetTitle(params.Title).
		SetDescription(params.Description).
		SetStatus(task.Status(params.Status)).
		SetPriority(task.Priority(params.Priority))

	if params.AssigneeID == uuid.Nil {
		updateQuery.ClearAssignee()
	} else {
		updateQuery.SetAssigneeID(params.AssigneeID)
	}

	if params.DueDate == nil {
		updateQuery.ClearDueDate()
	} else {
		updateQuery.SetDueDate(*params.DueDate)
	}

	updatedTask, err := updateQuery.Save(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"updating task: %w",
			err,
		)
	}

	// Notify only when a different assignee is assigned.
	if assigneeChanged && updatedTask.AssigneeID != nil {
		if err := createTaskAssignmentNotification(
			ctx,
			tx,
			updatedTask.TenantID,
			*updatedTask.AssigneeID,
			"Task Assigned",
			fmt.Sprintf(
				"You have been assigned the task: %s",
				updatedTask.Title,
			),
		); err != nil {
			return nil, err
		}
	}

	_, err = tx.AuditLog.Create().
		SetTenantID(params.TenantID).
		SetActorID(params.ActorID).
		SetAction("task_updated").
		SetEntityType("task").
		SetEntityID(updatedTask.ID.String()).
		SetMetadata(map[string]interface{}{
			"title":       updatedTask.Title,
			"status":      string(updatedTask.Status),
			"priority":    string(updatedTask.Priority),
			"assignee_id": taskAssigneeIDString(updatedTask.AssigneeID),
		}).
		Save(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"creating task update audit log: %w",
			err,
		)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf(
			"committing task update transaction: %w",
			err,
		)
	}

	return updatedTask, nil
}

// UpdateStatusAsAssignee allows only the assigned user to update
// the status of their own task. The status change and audit record
// are committed in one database transaction.
func (r *TaskRepository) UpdateStatusAsAssignee(
	ctx context.Context,
	params TaskStatusUpdateParams,
) (*ent.Task, error) {

	if r.client == nil {
		return nil, fmt.Errorf(
			"task repository has no database client",
		)
	}

	if params.TenantID == uuid.Nil ||
		params.ActorID == uuid.Nil ||
		params.TaskID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid tenant, actor and task IDs are required",
		)
	}

	params.Status = strings.ToUpper(strings.TrimSpace(params.Status))

	switch params.Status {
	case "TODO", "IN_PROGRESS", "REVIEW", "DONE":
		// Supported status.
	default:
		return nil, fmt.Errorf("invalid task status")
	}

	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"starting task status update transaction: %w",
			err,
		)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	if err := validateTaskActor(
		ctx,
		tx,
		params.TenantID,
		params.ActorID,
	); err != nil {
		return nil, err
	}

	// First scope the task to the authenticated tenant.
	// Cross-tenant task IDs are reported as not found.
	existingTask, err := tx.Task.Query().
		Where(
			task.ID(params.TaskID),
			task.TenantIDEQ(params.TenantID),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return nil, ErrTaskNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"getting task for status update: %w",
			err,
		)
	}

	// Only the current assignee can update the status.
	if existingTask.AssigneeID == nil ||
		*existingTask.AssigneeID != params.ActorID {
		return nil, ErrTaskNotAssignedToActor
	}

	// Repeat the assignee and tenant checks in the UPDATE predicate.
	// This prevents a concurrent reassignment from authorizing
	// the previous assignee.
	updatedCount, err := tx.Task.Update().
		Where(
			task.ID(params.TaskID),
			task.TenantIDEQ(params.TenantID),
			task.AssigneeIDEQ(params.ActorID),
		).
		SetStatus(task.Status(params.Status)).
		Save(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"updating assigned task status: %w",
			err,
		)
	}

	if updatedCount == 0 {
		return nil, ErrTaskNotAssignedToActor
	}

	updatedTask, err := tx.Task.Query().
		Where(
			task.ID(params.TaskID),
			task.TenantIDEQ(params.TenantID),
		).
		Only(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"reading updated task status: %w",
			err,
		)
	}

	_, err = tx.AuditLog.Create().
		SetTenantID(params.TenantID).
		SetActorID(params.ActorID).
		SetAction("task_status_updated").
		SetEntityType("task").
		SetEntityID(updatedTask.ID.String()).
		SetMetadata(map[string]interface{}{
			"previous_status": string(existingTask.Status),
			"new_status":      string(updatedTask.Status),
		}).
		Save(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"creating task status audit log: %w",
			err,
		)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf(
			"committing task status update: %w",
			err,
		)
	}

	return updatedTask, nil
}

// Delete deletes a task only when it has no comments or attachments.
// The deletion and audit record are performed in one transaction.
func (r *TaskRepository) Delete(
	ctx context.Context,
	params TaskDeleteParams,
) error {

	if r.client == nil {
		return fmt.Errorf(
			"task repository has no database client",
		)
	}

	if params.TenantID == uuid.Nil ||
		params.ActorID == uuid.Nil ||
		params.TaskID == uuid.Nil {
		return fmt.Errorf(
			"valid tenant, actor and task IDs are required",
		)
	}

	tx, err := r.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf(
			"starting task deletion transaction: %w",
			err,
		)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	if err := validateTaskActor(
		ctx,
		tx,
		params.TenantID,
		params.ActorID,
	); err != nil {
		return err
	}

	existingTask, err := tx.Task.Query().
		Where(
			task.ID(params.TaskID),
			task.TenantIDEQ(params.TenantID),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return ErrTaskNotFound
	}

	if err != nil {
		return fmt.Errorf(
			"getting task for deletion: %w",
			err,
		)
	}

	commentCount, err := existingTask.QueryComments().Count(ctx)
	if err != nil {
		return fmt.Errorf(
			"checking task comments: %w",
			err,
		)
	}

	attachmentCount, err := existingTask.QueryAttachments().Count(ctx)
	if err != nil {
		return fmt.Errorf(
			"checking task attachments: %w",
			err,
		)
	}

	if commentCount > 0 || attachmentCount > 0 {
		return ErrTaskHasRelatedRecords
	}

	_, err = tx.AuditLog.Create().
		SetTenantID(params.TenantID).
		SetActorID(params.ActorID).
		SetAction("task_deleted").
		SetEntityType("task").
		SetEntityID(existingTask.ID.String()).
		SetMetadata(map[string]interface{}{
			"title": existingTask.Title,
		}).
		Save(ctx)

	if err != nil {
		return fmt.Errorf(
			"creating task deletion audit log: %w",
			err,
		)
	}

	if err := tx.Task.DeleteOneID(params.TaskID).Exec(ctx); err != nil {
		return fmt.Errorf(
			"deleting task: %w",
			err,
		)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf(
			"committing task deletion transaction: %w",
			err,
		)
	}

	return nil
}

// createTaskAssignmentNotification inserts an assignment notification
// in the same transaction as the task and audit record.
func createTaskAssignmentNotification(
	ctx context.Context,
	tx *ent.Tx,
	tenantID uuid.UUID,
	assigneeID uuid.UUID,
	notificationTitle string,
	message string,
) error {

	if tx == nil {
		return fmt.Errorf(
			"task notification transaction is nil",
		)
	}

	if tenantID == uuid.Nil || assigneeID == uuid.Nil {
		return fmt.Errorf(
			"valid tenant and assignee IDs are required for task notification",
		)
	}

	_, err := tx.Notification.Create().
		SetTenantID(tenantID).
		SetUserID(assigneeID).
		SetTitle(notificationTitle).
		SetMessage(message).
		Save(ctx)

	if err != nil {
		return fmt.Errorf(
			"creating task assignment notification: %w",
			err,
		)
	}

	return nil
}

// taskAssigneeIDString returns an empty string for an unassigned task.
func taskAssigneeIDString(assigneeID *uuid.UUID) string {
	if assigneeID == nil {
		return ""
	}

	return assigneeID.String()
}

// validateTaskActor verifies that the actor is active
// and belongs to the authenticated tenant.
func validateTaskActor(
	ctx context.Context,
	tx *ent.Tx,
	tenantID uuid.UUID,
	actorID uuid.UUID,
) error {

	_, err := tx.User.Query().
		Where(
			user.ID(actorID),
			user.TenantIDEQ(tenantID),
			user.IsActive(true),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return fmt.Errorf(
			"authenticated user does not belong to tenant",
		)
	}

	if err != nil {
		return fmt.Errorf(
			"validating task actor: %w",
			err,
		)
	}

	return nil
}

// validateTaskProject verifies that the project belongs to the tenant.
func validateTaskProject(
	ctx context.Context,
	tx *ent.Tx,
	tenantID uuid.UUID,
	projectID uuid.UUID,
) error {

	_, err := tx.Project.Query().
		Where(
			project.ID(projectID),
			project.TenantIDEQ(tenantID),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return ErrTaskProjectNotFound
	}

	if err != nil {
		return fmt.Errorf(
			"validating task project: %w",
			err,
		)
	}

	return nil
}

// validateTaskAssignee verifies that the assignee is active,
// belongs to the tenant, and is a member of the selected project.
func validateTaskAssignee(
	ctx context.Context,
	tx *ent.Tx,
	tenantID uuid.UUID,
	projectID uuid.UUID,
	assigneeID uuid.UUID,
) error {

	_, err := tx.User.Query().
		Where(
			user.ID(assigneeID),
			user.TenantIDEQ(tenantID),
			user.IsActive(true),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return ErrTaskAssigneeNotFound
	}

	if err != nil {
		return fmt.Errorf(
			"validating task assignee: %w",
			err,
		)
	}

	exists, err := tx.ProjectMember.Query().
		Where(
			projectmember.TenantIDEQ(tenantID),
			projectmember.ProjectIDEQ(projectID),
			projectmember.UserIDEQ(assigneeID),
		).
		Exist(ctx)

	if err != nil {
		return fmt.Errorf(
			"checking project membership: %w",
			err,
		)
	}

	if !exists {
		return ErrTaskAssigneeNotProjectMember
	}

	return nil
}

// validateTaskFields validates common task fields.
func validateTaskFields(
	title string,
	description string,
	status string,
	priority string,
) error {

	if title == "" {
		return fmt.Errorf("task title is required")
	}

	if len(title) > 200 {
		return fmt.Errorf(
			"task title cannot exceed 200 characters",
		)
	}

	if len(description) > 10000 {
		return fmt.Errorf(
			"task description cannot exceed 10000 characters",
		)
	}

	if status != "" {
		switch status {
		case "TODO", "IN_PROGRESS", "REVIEW", "DONE":
		default:
			return fmt.Errorf("invalid task status")
		}
	}

	if priority != "" {
		switch priority {
		case "LOW", "MEDIUM", "HIGH":
		default:
			return fmt.Errorf("invalid task priority")
		}
	}

	return nil
}

// normalizeTaskListParams validates task filters and pagination.
func normalizeTaskListParams(
	params TaskListParams,
) (TaskListParams, error) {

	params.Search = strings.TrimSpace(params.Search)

	if len(params.Search) > 200 {
		return params, fmt.Errorf(
			"search query cannot exceed 200 characters",
		)
	}

	params.Status = strings.ToUpper(strings.TrimSpace(params.Status))

	if params.Status != "" {
		switch params.Status {
		case "TODO", "IN_PROGRESS", "REVIEW", "DONE":
		default:
			return params, fmt.Errorf("invalid task status")
		}
	}

	params.Priority = strings.ToUpper(strings.TrimSpace(params.Priority))

	if params.Priority != "" {
		switch params.Priority {
		case "LOW", "MEDIUM", "HIGH":
		default:
			return params, fmt.Errorf("invalid task priority")
		}
	}

	params.SortBy = strings.ToLower(strings.TrimSpace(params.SortBy))

	if params.SortBy == "" {
		params.SortBy = "created_at"
	}

	switch params.SortBy {
	case "title", "created_at":
	default:
		return params, fmt.Errorf(
			"unsupported task sort field",
		)
	}

	params.SortOrder = strings.ToLower(strings.TrimSpace(params.SortOrder))

	if params.SortOrder == "" {
		params.SortOrder = "desc"
	}

	if params.SortOrder != "asc" && params.SortOrder != "desc" {
		return params, fmt.Errorf(
			"sort_order must be asc or desc",
		)
	}

	if params.Page < 1 {
		params.Page = 1
	}

	if params.Page > 1000000 {
		return params, fmt.Errorf(
			"page number is too large",
		)
	}

	if params.PageSize < 1 {
		params.PageSize = 10
	}

	if params.PageSize > 100 {
		params.PageSize = 100
	}

	return params, nil
}
