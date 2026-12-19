package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/ent/task"
	"github.com/projectsphere/backend/ent/taskattachment"
)

var (
	ErrTaskAttachmentTaskNotFound = errors.New(
		"task not found in tenant",
	)

	ErrTaskAttachmentNotFound = errors.New(
		"attachment not found in tenant",
	)
)

// TaskAttachmentRepository handles database operations
// for task attachments.
type TaskAttachmentRepository struct {
	client *ent.Client
}

// TaskAttachmentCreateParams contains the information
// required to register an uploaded attachment.
//
// TenantID and UploaderID must come from authenticated context.
type TaskAttachmentCreateParams struct {
	TenantID    uuid.UUID
	TaskID      uuid.UUID
	UploaderID  uuid.UUID
	FileName    string
	StoragePath string
	MimeType    string
	SizeBytes   int64
}

// NewTaskAttachmentRepository creates a new repository.
func NewTaskAttachmentRepository(
	client *ent.Client,
) *TaskAttachmentRepository {
	return &TaskAttachmentRepository{
		client: client,
	}
}

// List retrieves attachments belonging to a task
// within the authenticated tenant.
func (r *TaskAttachmentRepository) List(
	ctx context.Context,
	tenantID uuid.UUID,
	taskID uuid.UUID,
) ([]*ent.TaskAttachment, error) {

	if r.client == nil {
		return nil, fmt.Errorf(
			"task attachment repository has no database client",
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
		return nil, ErrTaskAttachmentTaskNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"validating task for attachment listing: %w",
			err,
		)
	}

	// Retrieve only attachments belonging to this tenant and task.
	attachments, err := r.client.TaskAttachment.Query().
		Where(
			taskattachment.TenantIDEQ(tenantID),
			taskattachment.TaskIDEQ(taskID),
		).
		Order(taskattachment.ByCreatedAt()).
		All(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"listing task attachments: %w",
			err,
		)
	}

	return attachments, nil
}

// GetByID retrieves an attachment belonging to the tenant.
func (r *TaskAttachmentRepository) GetByID(
	ctx context.Context,
	tenantID uuid.UUID,
	attachmentID uuid.UUID,
) (*ent.TaskAttachment, error) {

	if r.client == nil {
		return nil, fmt.Errorf(
			"task attachment repository has no database client",
		)
	}

	if tenantID == uuid.Nil || attachmentID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid tenant and attachment IDs are required",
		)
	}

	attachment, err := r.client.TaskAttachment.Query().
		Where(
			taskattachment.ID(attachmentID),
			taskattachment.TenantIDEQ(tenantID),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return nil, ErrTaskAttachmentNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"getting tenant task attachment: %w",
			err,
		)
	}

	return attachment, nil
}

// Create registers an uploaded attachment and its audit record
// in one database transaction.
//
// The physical file must already have been stored successfully
// before this method is called.
func (r *TaskAttachmentRepository) Create(
	ctx context.Context,
	params TaskAttachmentCreateParams,
) (*ent.TaskAttachment, error) {

	if r.client == nil {
		return nil, fmt.Errorf(
			"task attachment repository has no database client",
		)
	}

	if params.TenantID == uuid.Nil ||
		params.TaskID == uuid.Nil ||
		params.UploaderID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid tenant, task and uploader IDs are required",
		)
	}

	params.FileName = strings.TrimSpace(params.FileName)
	params.StoragePath = strings.TrimSpace(params.StoragePath)
	params.MimeType = strings.TrimSpace(params.MimeType)

	if params.FileName == "" {
		return nil, fmt.Errorf(
			"attachment file name is required",
		)
	}

	if params.StoragePath == "" {
		return nil, fmt.Errorf(
			"attachment storage path is required",
		)
	}

	if params.MimeType == "" {
		return nil, fmt.Errorf(
			"attachment MIME type is required",
		)
	}

	if params.SizeBytes <= 0 {
		return nil, fmt.Errorf(
			"attachment size must be positive",
		)
	}

	// Start a database transaction.
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"starting attachment creation transaction: %w",
			err,
		)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	// Verify that the uploader is active and belongs to this tenant.
	if err := validateTaskActor(
		ctx,
		tx,
		params.TenantID,
		params.UploaderID,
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
		return nil, ErrTaskAttachmentTaskNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"validating task for attachment creation: %w",
			err,
		)
	}

	// Create the attachment metadata.
	createdAttachment, err := tx.TaskAttachment.Create().
		SetTenantID(params.TenantID).
		SetTaskID(params.TaskID).
		SetUploadedByID(params.UploaderID).
		SetFileName(params.FileName).
		SetStoragePath(params.StoragePath).
		SetMimeType(params.MimeType).
		SetSizeBytes(params.SizeBytes).
		Save(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"creating task attachment: %w",
			err,
		)
	}

	// Record the attachment creation in the audit log.
	_, err = tx.AuditLog.Create().
		SetTenantID(params.TenantID).
		SetActorID(params.UploaderID).
		SetAction("task_attachment_created").
		SetEntityType("task_attachment").
		SetEntityID(createdAttachment.ID.String()).
		SetMetadata(map[string]interface{}{
			"task_id":       params.TaskID.String(),
			"attachment_id": createdAttachment.ID.String(),
			"file_name":     createdAttachment.FileName,
			"mime_type":     createdAttachment.MimeType,
			"size_bytes":    createdAttachment.SizeBytes,
		}).
		Save(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"creating attachment audit log: %w",
			err,
		)
	}

	// Commit attachment metadata and audit record together.
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf(
			"committing attachment creation transaction: %w",
			err,
		)
	}

	return createdAttachment, nil
}

// Delete removes attachment metadata and creates an audit record
// in the same database transaction.
//
// The returned attachment contains the storage path so that
// the service can handle physical file cleanup separately.
func (r *TaskAttachmentRepository) Delete(
	ctx context.Context,
	tenantID uuid.UUID,
	actorID uuid.UUID,
	attachmentID uuid.UUID,
) (*ent.TaskAttachment, error) {

	if r.client == nil {
		return nil, fmt.Errorf(
			"task attachment repository has no database client",
		)
	}

	if tenantID == uuid.Nil ||
		actorID == uuid.Nil ||
		attachmentID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid tenant, actor and attachment IDs are required",
		)
	}

	// Start a transaction.
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"starting attachment deletion transaction: %w",
			err,
		)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	// Verify that the actor is active and belongs to this tenant.
	if err := validateTaskActor(
		ctx,
		tx,
		tenantID,
		actorID,
	); err != nil {
		return nil, err
	}

	// Retrieve the attachment only within this tenant.
	existingAttachment, err := tx.TaskAttachment.Query().
		Where(
			taskattachment.ID(attachmentID),
			taskattachment.TenantIDEQ(tenantID),
		).
		Only(ctx)

	if ent.IsNotFound(err) {
		return nil, ErrTaskAttachmentNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"getting attachment for deletion: %w",
			err,
		)
	}

	// Record deletion in the audit log.
	_, err = tx.AuditLog.Create().
		SetTenantID(tenantID).
		SetActorID(actorID).
		SetAction("task_attachment_deleted").
		SetEntityType("task_attachment").
		SetEntityID(existingAttachment.ID.String()).
		SetMetadata(map[string]interface{}{
			"task_id":       existingAttachment.TaskID.String(),
			"attachment_id": existingAttachment.ID.String(),
			"file_name":     existingAttachment.FileName,
		}).
		Save(ctx)

	if err != nil {
		return nil, fmt.Errorf(
			"creating attachment deletion audit log: %w",
			err,
		)
	}

	// Delete the database record.
	if err := tx.TaskAttachment.
		DeleteOneID(attachmentID).
		Exec(ctx); err != nil {
		return nil, fmt.Errorf(
			"deleting task attachment metadata: %w",
			err,
		)
	}

	// Commit deletion and audit entry.
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf(
			"committing attachment deletion transaction: %w",
			err,
		)
	}

	return existingAttachment, nil
}
