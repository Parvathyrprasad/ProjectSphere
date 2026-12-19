package handler

import (
	"errors"
	"log/slog"
	"mime"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/projectsphere/backend/internal/dto"
	"github.com/projectsphere/backend/internal/repository"
	"github.com/projectsphere/backend/internal/response"
	"github.com/projectsphere/backend/internal/service"
)

const (
	maxAttachmentUploadSize  int64 = 10 * 1024 * 1024
	maxAttachmentRequestSize int64 = 11 * 1024 * 1024
)

// TaskAttachmentHandler handles Task Attachment HTTP requests.
type TaskAttachmentHandler struct {
	service *service.TaskAttachmentService
}

// NewTaskAttachmentHandler creates a new TaskAttachmentHandler.
func NewTaskAttachmentHandler(
	attachmentService *service.TaskAttachmentService,
) *TaskAttachmentHandler {
	return &TaskAttachmentHandler{
		service: attachmentService,
	}
}

// List retrieves attachments belonging to a task
// in the authenticated tenant.
//
// @Summary List task attachments
// @Description Lists files attached to a task in the authenticated organization.
// @Tags task-attachments
// @Security BearerAuth
// @Produce json
// @Param id path string true "Task UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 404 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /tasks/{id}/attachments [get]
func (h *TaskAttachmentHandler) List(c *gin.Context) {
	if h.service == nil {
		response.InternalServerError(c)
		return
	}

	tenantID, err := tenantIDFromContext(c)
	if err != nil {
		response.Forbidden(c, "Verified tenant context is required")
		return
	}

	taskID, err := taskAttachmentTaskIDFromPath(c)
	if err != nil {
		response.BadRequest(c, "Invalid task ID")
		return
	}

	attachments, err := h.service.List(
		c.Request.Context(),
		tenantID,
		taskID,
	)

	if err != nil {
		if errors.Is(err, repository.ErrTaskAttachmentTaskNotFound) {
			response.NotFound(c, "Task not found")
			return
		}

		slog.Error(
			"listing task attachments failed",
			"error", err,
			"task_id", taskID,
			"tenant_id", tenantID,
		)

		response.InternalServerError(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"attachments": dto.ToTaskAttachmentResponses(attachments),
	})
}

// Upload uploads a file and registers its metadata.
//
// The file field must be provided as multipart/form-data.
//
// @Summary Upload task attachment
// @Description Uploads a file to a task belonging to the authenticated organization.
// @Tags task-attachments
// @Security BearerAuth
// @Accept multipart/form-data
// @Produce json
// @Param id path string true "Task UUID"
// @Param file formData file true "Attachment file (maximum 10 MB)"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 404 {object} response.ErrorEnvelope
// @Failure 413 {object} response.ErrorEnvelope
// @Failure 415 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /tasks/{id}/attachments [post]
func (h *TaskAttachmentHandler) Upload(c *gin.Context) {
	if h.service == nil {
		response.InternalServerError(c)
		return
	}

	tenantID, err := tenantIDFromContext(c)
	if err != nil {
		response.Forbidden(c, "Verified tenant context is required")
		return
	}

	uploaderID, err := authenticatedUserID(c)
	if err != nil {
		response.Unauthorized(c, "Invalid authenticated user identity")
		return
	}

	taskID, err := taskAttachmentTaskIDFromPath(c)
	if err != nil {
		response.BadRequest(c, "Invalid task ID")
		return
	}

	// Limit the entire multipart request, including its headers.
	c.Request.Body = http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		maxAttachmentRequestSize,
	)

	fileHeader, err := c.FormFile("file")
	if err != nil {
		var maxBytesError *http.MaxBytesError

		if errors.As(err, &maxBytesError) {
			response.WriteError(
				c,
				http.StatusRequestEntityTooLarge,
				"FILE_TOO_LARGE",
				"Upload request exceeds the allowed size",
			)
			return
		}

		response.BadRequest(
			c,
			"Please provide a file using the file form field",
		)
		return
	}

	if c.Request.MultipartForm != nil {
		defer func() {
			_ = c.Request.MultipartForm.RemoveAll()
		}()
	}

	if fileHeader.Size <= 0 {
		response.BadRequest(c, "Uploaded file is empty")
		return
	}

	if fileHeader.Size > maxAttachmentUploadSize {
		response.WriteError(
			c,
			http.StatusRequestEntityTooLarge,
			"FILE_TOO_LARGE",
			"File size cannot exceed 10 MB",
		)
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		response.BadRequest(c, "Unable to open uploaded file")
		return
	}
	defer file.Close()

	attachment, err := h.service.Upload(
		c.Request.Context(),
		service.TaskAttachmentUploadParams{
			TenantID:   tenantID,
			TaskID:     taskID,
			UploaderID: uploaderID,
			FileName:   fileHeader.Filename,
			File:       file,
		},
	)

	if err != nil {
		switch {
		case errors.Is(err, repository.ErrTaskAttachmentTaskNotFound):
			response.NotFound(c, "Task not found")

		case errors.Is(err, service.ErrTaskAttachmentTooLarge):
			response.WriteError(
				c,
				http.StatusRequestEntityTooLarge,
				"FILE_TOO_LARGE",
				"File size cannot exceed 10 MB",
			)

		case errors.Is(err, service.ErrTaskAttachmentUnsupportedType):
			response.WriteError(
				c,
				http.StatusUnsupportedMediaType,
				"UNSUPPORTED_FILE_TYPE",
				"Only PDF, PNG, JPEG, GIF, TXT and CSV files are allowed",
			)

		case errors.Is(err, service.ErrTaskAttachmentInvalidFile):
			response.BadRequest(c, "Invalid or empty attachment file")

		default:
			slog.Error(
				"uploading task attachment failed",
				"error", err,
				"task_id", taskID,
				"tenant_id", tenantID,
				"uploader_id", uploaderID,
			)

			response.InternalServerError(c)
		}

		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":    "Task attachment uploaded successfully",
		"attachment": dto.ToTaskAttachmentResponse(attachment),
	})
}

// Download retrieves a stored file after verifying tenant,
// task and attachment ownership.
//
// @Summary Download task attachment
// @Description Downloads an attachment belonging to a task in the authenticated organization.
// @Tags task-attachments
// @Security BearerAuth
// @Produce octet-stream
// @Param id path string true "Task UUID"
// @Param attachment_id path string true "Attachment UUID"
// @Success 200 {file} file
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 404 {object} response.ErrorEnvelope
// @500 {object} response.ErrorEnvelope
// @Router /tasks/{id}/attachments/{attachment_id}/download [get]
func (h *TaskAttachmentHandler) Download(c *gin.Context) {
	if h.service == nil {
		response.InternalServerError(c)
		return
	}

	tenantID, err := tenantIDFromContext(c)
	if err != nil {
		response.Forbidden(c, "Verified tenant context is required")
		return
	}

	taskID, err := taskAttachmentTaskIDFromPath(c)
	if err != nil {
		response.BadRequest(c, "Invalid task ID")
		return
	}

	attachmentID, err := taskAttachmentIDFromPath(c)
	if err != nil {
		response.BadRequest(c, "Invalid attachment ID")
		return
	}

	attachment, file, err := h.service.Open(
		c.Request.Context(),
		tenantID,
		taskID,
		attachmentID,
	)

	if err != nil {
		if errors.Is(err, repository.ErrTaskAttachmentNotFound) ||
			errors.Is(err, service.ErrTaskAttachmentFileNotFound) {
			response.NotFound(c, "Attachment not found")
			return
		}

		slog.Error(
			"downloading task attachment failed",
			"error", err,
			"task_id", taskID,
			"attachment_id", attachmentID,
			"tenant_id", tenantID,
		)

		response.InternalServerError(c)
		return
	}
	defer file.Close()

	disposition := mime.FormatMediaType(
		"attachment",
		map[string]string{
			"filename": attachment.FileName,
		},
	)

	c.Header("Content-Disposition", disposition)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, no-store")

	c.DataFromReader(
		http.StatusOK,
		attachment.SizeBytes,
		attachment.MimeType,
		file,
		nil,
	)
}

// Delete removes an attachment from a task.
//
// @Summary Delete task attachment
// @Description Deletes an attachment belonging to a task in the authenticated organization.
// @Tags task-attachments
// @Security BearerAuth
// @Produce json
// @Param id path string true "Task UUID"
// @Param attachment_id path string true "Attachment UUID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 404 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /tasks/{id}/attachments/{attachment_id} [delete]
func (h *TaskAttachmentHandler) Delete(c *gin.Context) {
	if h.service == nil {
		response.InternalServerError(c)
		return
	}

	tenantID, err := tenantIDFromContext(c)
	if err != nil {
		response.Forbidden(c, "Verified tenant context is required")
		return
	}

	actorID, err := authenticatedUserID(c)
	if err != nil {
		response.Unauthorized(c, "Invalid authenticated user identity")
		return
	}

	taskID, err := taskAttachmentTaskIDFromPath(c)
	if err != nil {
		response.BadRequest(c, "Invalid task ID")
		return
	}

	attachmentID, err := taskAttachmentIDFromPath(c)
	if err != nil {
		response.BadRequest(c, "Invalid attachment ID")
		return
	}

	err = h.service.Delete(
		c.Request.Context(),
		tenantID,
		actorID,
		taskID,
		attachmentID,
	)

	if err != nil {
		switch {
		case errors.Is(err, repository.ErrTaskAttachmentNotFound),
			errors.Is(err, service.ErrTaskAttachmentFileNotFound):
			response.NotFound(c, "Attachment not found")

		default:
			slog.Error(
				"deleting task attachment failed",
				"error", err,
				"task_id", taskID,
				"attachment_id", attachmentID,
				"tenant_id", tenantID,
				"actor_id", actorID,
			)

			response.InternalServerError(c)
		}

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Task attachment deleted successfully",
	})
}

// taskAttachmentTaskIDFromPath extracts the task UUID
// from the URL parameter named "id".
func taskAttachmentTaskIDFromPath(c *gin.Context) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, errors.New("invalid task ID")
	}

	return id, nil
}

// taskAttachmentIDFromPath extracts the attachment UUID
// from the URL parameter named "attachment_id".
func taskAttachmentIDFromPath(c *gin.Context) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Param("attachment_id"))
	if err != nil || id == uuid.Nil {
		return uuid.Nil, errors.New("invalid attachment ID")
	}

	return id, nil
}

// Keep strings imported for future filename normalization
// and explicitly reject empty values where required.
var _ = strings.TrimSpace
