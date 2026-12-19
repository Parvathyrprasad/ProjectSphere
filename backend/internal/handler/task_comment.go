package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/projectsphere/backend/internal/dto"
	"github.com/projectsphere/backend/internal/repository"
	"github.com/projectsphere/backend/internal/response"
	"github.com/projectsphere/backend/internal/service"
)

// TaskCommentHandler handles Task Comment HTTP requests.
type TaskCommentHandler struct {
	service *service.TaskCommentService
}

// NewTaskCommentHandler creates a new TaskCommentHandler.
func NewTaskCommentHandler(
	commentService *service.TaskCommentService,
) *TaskCommentHandler {
	return &TaskCommentHandler{
		service: commentService,
	}
}

// createTaskCommentRequest represents a comment creation request.
// TenantID and AuthorID must never come from request JSON.
type createTaskCommentRequest struct {
	Body string `json:"body" binding:"required"`
}

// List retrieves comments belonging to a task
// in the authenticated tenant.
//
// @Summary List task comments
// @Description Returns comments belonging to a task in the authenticated organization.
// @Tags task-comments
// @Security BearerAuth
// @Produce json
// @Param id path string true "Task UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 404 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /tasks/{id}/comments [get]
func (h *TaskCommentHandler) List(c *gin.Context) {
	if h.service == nil {
		response.InternalServerError(c)
		return
	}

	// Get the verified tenant from authentication middleware.
	tenantID, err := tenantIDFromContext(c)
	if err != nil {
		response.Forbidden(
			c,
			"Verified tenant context is required",
		)
		return
	}

	// Extract the task ID from the URL.
	taskID, err := taskCommentTaskIDFromPath(c)
	if err != nil {
		response.BadRequest(c, "Invalid task ID")
		return
	}

	// Retrieve comments belonging to this task and tenant.
	comments, err := h.service.List(
		c.Request.Context(),
		tenantID,
		taskID,
	)

	if err != nil {
		if errors.Is(
			err,
			repository.ErrTaskCommentTaskNotFound,
		) {
			response.NotFound(c, "Task not found")
			return
		}

		slog.Error(
			"listing task comments failed",
			"error", err,
			"task_id", taskID,
			"tenant_id", tenantID,
		)

		response.InternalServerError(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"comments": dto.ToTaskCommentResponses(comments),
	})
}

// Create creates a comment on a task
// belonging to the authenticated tenant.
//
// @Summary Create task comment
// @Description Creates a comment on a task belonging to the authenticated organization.
// @Tags task-comments
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Task UUID"
// @Param comment body createTaskCommentRequest true "Comment details"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 404 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /tasks/{id}/comments [post]
func (h *TaskCommentHandler) Create(c *gin.Context) {
	if h.service == nil {
		response.InternalServerError(c)
		return
	}

	// Get the verified tenant from authentication middleware.
	tenantID, err := tenantIDFromContext(c)
	if err != nil {
		response.Forbidden(
			c,
			"Verified tenant context is required",
		)
		return
	}

	// Get the authenticated user ID.
	// The client must not supply the author ID.
	authorID, err := authenticatedUserID(c)
	if err != nil {
		response.Unauthorized(
			c,
			"Invalid authenticated user identity",
		)
		return
	}

	// Extract the task ID from the URL.
	taskID, err := taskCommentTaskIDFromPath(c)
	if err != nil {
		response.BadRequest(c, "Invalid task ID")
		return
	}

	// Read the request body.
	var req createTaskCommentRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(
			c,
			"Invalid task comment creation request",
		)
		return
	}

	// Normalize and validate the comment.
	req.Body = strings.TrimSpace(req.Body)

	if req.Body == "" {
		response.BadRequest(
			c,
			"Comment body is required",
		)
		return
	}

	// Create the comment.
	createdComment, err := h.service.Create(
		c.Request.Context(),
		repository.TaskCommentCreateParams{
			TenantID: tenantID,
			TaskID:   taskID,
			AuthorID: authorID,
			Body:     req.Body,
		},
	)

	if err != nil {
		if errors.Is(
			err,
			repository.ErrTaskCommentTaskNotFound,
		) {
			response.NotFound(c, "Task not found")
			return
		}

		slog.Error(
			"creating task comment failed",
			"error", err,
			"task_id", taskID,
			"tenant_id", tenantID,
			"author_id", authorID,
		)

		response.InternalServerError(c)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Task comment created successfully",
		"comment": dto.ToTaskCommentResponse(createdComment),
	})
}

// taskCommentTaskIDFromPath extracts and validates
// the task UUID from the URL parameter named "id".
func taskCommentTaskIDFromPath(
	c *gin.Context,
) (uuid.UUID, error) {

	taskID, err := uuid.Parse(c.Param("id"))

	if err != nil || taskID == uuid.Nil {
		return uuid.Nil, errors.New("invalid task ID")
	}

	return taskID, nil
}
