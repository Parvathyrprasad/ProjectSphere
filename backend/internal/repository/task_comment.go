package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/ent/task"
	"github.com/projectsphere/backend/ent/taskcomment"
)

var (
	ErrTaskCommentTaskNotFound = errors.New(
		"task not found in tenant",
	)
)

// TaskCommentRepository handles database operations for task comments.
type TaskCommentRepository struct {
	client *ent.Client
}

// TaskCommentCreateParams contains the information needed to create a comment.
// TenantID and AuthorID must come from authenticated middleware context.
type TaskCommentCreateParams struct {
	TenantID uuid.UUID
	TaskID   uuid.UUID
	AuthorID uuid.UUID
	Body     string
}

// NewTaskCommentRepository creates a TaskCommentRepository.
func NewTaskCommentRepository(
	client *ent.Client,
) *TaskCommentRepository {
	return &TaskCommentRepository{
		client: client,
	}
}

// List retrieves comments for a task within the authenticated tenant.
func (r *TaskCommentRepository) List(
	ctx context.Context,
	tenantID uuid.UUID,
	taskID uuid.UUID,
) ([]*ent.TaskComment, error) {

	if r.client == nil {
		return nil, fmt.Errorf(
			"task comment repository has no database client",
		)
	}

	if tenantID == uuid.Nil || taskID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid tenant and task IDs are required",
		)
	}

	// Verify that the task belongs to the authenticated tenant.
	_, err := r.client.Task.Query().
		Where(
			task.ID(taskID),
			task.TenantIDEQ(tenantID),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return nil, ErrTaskCommentTaskNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"validating task for comment listing: %w",
			err,
		)
	}

	// Retrieve only comments belonging to this tenant and task.
	comments, err := r.client.TaskComment.Query().
		Where(
			taskcomment.TenantIDEQ(tenantID),
			taskcomment.TaskIDEQ(taskID),
		).
		Order(taskcomment.ByCreatedAt()).
		All(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"listing task comments: %w",
			err,
		)
	}

	return comments, nil
}

// Create creates a comment and its audit record in one transaction.
func (r *TaskCommentRepository) Create(
	ctx context.Context,
	params TaskCommentCreateParams,
) (*ent.TaskComment, error) {

	if r.client == nil {
		return nil, fmt.Errorf(
			"task comment repository has no database client",
		)
	}

	if params.TenantID == uuid.Nil ||
		params.TaskID == uuid.Nil ||
		params.AuthorID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid tenant, task and author IDs are required",
		)
	}

	params.Body = strings.TrimSpace(params.Body)

	if params.Body == "" {
		return nil, fmt.Errorf(
			"comment body is required",
		)
	}

	// Start a transaction so comment creation and audit logging
	// either both succeed or both fail.
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"starting comment creation transaction: %w",
			err,
		)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	// Verify that the author is active and belongs to this tenant.
	if err := validateTaskActor(
		ctx,
		tx,
		params.TenantID,
		params.AuthorID,
	); err != nil {
		return nil, err
	}

	// Verify that the task belongs to this tenant.
	_, err = tx.Task.Query().
		Where(
			task.ID(params.TaskID),
			task.TenantIDEQ(params.TenantID),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return nil, ErrTaskCommentTaskNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"validating task for comment creation: %w",
			err,
		)
	}

	// Create the comment.
	createdComment, err := tx.TaskComment.Create().
		SetTenantID(params.TenantID).
		SetTaskID(params.TaskID).
		SetAuthorID(params.AuthorID).
		SetBody(params.Body).
		Save(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"creating task comment: %w",
			err,
		)
	}

	// Record the comment creation in the audit log.
	_, err = tx.AuditLog.Create().
		SetTenantID(params.TenantID).
		SetActorID(params.AuthorID).
		SetAction("task_comment_created").
		SetEntityType("task_comment").
		SetEntityID(createdComment.ID.String()).
		SetMetadata(map[string]interface{}{
			"task_id":    params.TaskID.String(),
			"comment_id": createdComment.ID.String(),
		}).
		Save(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"creating task comment audit log: %w",
			err,
		)
	}

	// Commit both operations.
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf(
			"committing task comment creation transaction: %w",
			err,
		)
	}

	return createdComment, nil
}
