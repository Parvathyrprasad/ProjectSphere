package handler

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/internal/dto"
	"github.com/projectsphere/backend/internal/repository"
	"github.com/projectsphere/backend/internal/response"
	"github.com/projectsphere/backend/internal/service"
)

// TaskHandler handles Task Management HTTP requests.
type TaskHandler struct {
	service *service.TaskService
}

// NewTaskHandler creates a new TaskHandler.
func NewTaskHandler(taskService *service.TaskService) *TaskHandler {
	return &TaskHandler{
		service: taskService,
	}
}

// createTaskRequest represents a task creation request.
// TenantID and ActorID must never come from request JSON.
type createTaskRequest struct {
	ProjectID   string     `json:"project_id" binding:"required,uuid"`
	AssigneeID  *string    `json:"assignee_id"`
	Title       string     `json:"title" binding:"required"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	DueDate     *time.Time `json:"due_date"`
}

// updateTaskRequest represents a full task update request.
// A missing/null assignee_id or due_date clears that field.
type updateTaskRequest struct {
	Title       string     `json:"title" binding:"required"`
	Description string     `json:"description"`
	AssigneeID  *string    `json:"assignee_id"`
	Status      string     `json:"status" binding:"required"`
	Priority    string     `json:"priority" binding:"required"`
	DueDate     *time.Time `json:"due_date"`
}

// updateTaskStatusRequest represents a status-only update request.
// No other task fields are accepted.
type updateTaskStatusRequest struct {
	Status string `json:"status"`
}

// List returns paginated tasks belonging to the authenticated tenant.
//
// @Summary List tasks
// @Description Returns tasks belonging to the authenticated organization.
// @Tags tasks
// @Security BearerAuth
// @Produce json
// @Param search query string false "Search task title or description"
// @Param project_id query string false "Filter by project UUID"
// @Param assignee_id query string false "Filter by assignee UUID"
// @Param status query string false "Filter by task status"
// @Param priority query string false "Filter by task priority"
// @Param sort_by query string false "Sort by title or created_at"
// @Param sort_order query string false "asc or desc"
// @Param page query int false "Page number"
// @Param page_size query int false "Number of records per page"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /tasks [get]
func (h *TaskHandler) List(c *gin.Context) {
	if h.service == nil {
		response.InternalServerError(c)
		return
	}

	tenantID, err := tenantIDFromContext(c)
	if err != nil {
		response.Forbidden(c, "Verified tenant context is required")
		return
	}

	params, err := parseTaskListParams(c)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	result, err := h.service.List(
		c.Request.Context(),
		tenantID,
		params,
	)
	if err != nil {
		slog.Error(
			"listing tasks failed",
			"error", err,
			"tenant_id", tenantID,
		)

		response.InternalServerError(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"tasks":     dto.ToTaskResponses(result.Tasks),
		"total":     result.Total,
		"page":      result.Page,
		"page_size": result.PageSize,
	})
}

// Get retrieves one task belonging to the authenticated tenant.
//
// @Summary Get task
// @Description Returns one task belonging to the authenticated organization.
// @Tags tasks
// @Security BearerAuth
// @Produce json
// @Param id path string true "Task UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 404 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /tasks/{id} [get]
func (h *TaskHandler) Get(c *gin.Context) {
	if h.service == nil {
		response.InternalServerError(c)
		return
	}

	tenantID, err := tenantIDFromContext(c)
	if err != nil {
		response.Forbidden(c, "Verified tenant context is required")
		return
	}

	taskID, err := taskIDFromPath(c)
	if err != nil {
		response.BadRequest(c, "Invalid task ID")
		return
	}

	result, err := h.service.Get(
		c.Request.Context(),
		tenantID,
		taskID,
	)

	if err != nil {
		if errors.Is(err, repository.ErrTaskNotFound) ||
			ent.IsNotFound(err) {
			response.NotFound(c, "Task not found")
			return
		}

		slog.Error(
			"getting task failed",
			"error", err,
			"task_id", taskID,
			"tenant_id", tenantID,
		)

		response.InternalServerError(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"task": dto.ToTaskResponse(result),
	})
}

// Create creates a task inside the authenticated tenant.
//
// @Summary Create task
// @Description Creates a task inside a project belonging to the authenticated organization.
// @Tags tasks
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param task body createTaskRequest true "Task details"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /tasks [post]
func (h *TaskHandler) Create(c *gin.Context) {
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

	var req createTaskRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid task creation request")
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)
	req.Status = strings.ToUpper(strings.TrimSpace(req.Status))
	req.Priority = strings.ToUpper(strings.TrimSpace(req.Priority))

	if err := validateTaskRequest(
		req.Title,
		req.Description,
	); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if req.Status != "" {
		if err := validateTaskStatusRequest(req.Status); err != nil {
			response.BadRequest(c, err.Error())
			return
		}
	}

	if req.Priority != "" {
		if err := validateTaskPriorityRequest(req.Priority); err != nil {
			response.BadRequest(c, err.Error())
			return
		}
	}

	projectID, err := uuid.Parse(req.ProjectID)
	if err != nil || projectID == uuid.Nil {
		response.BadRequest(c, "Invalid project ID")
		return
	}

	assigneeID, err := parseOptionalTaskUUID(req.AssigneeID)
	if err != nil {
		response.BadRequest(c, "Invalid assignee ID")
		return
	}

	createdTask, err := h.service.Create(
		c.Request.Context(),
		repository.TaskCreateParams{
			TenantID:    tenantID,
			ActorID:     actorID,
			ProjectID:   projectID,
			AssigneeID:  assigneeID,
			Title:       req.Title,
			Description: req.Description,
			Status:      req.Status,
			Priority:    req.Priority,
			DueDate:     req.DueDate,
		},
	)

	if err != nil {
		switch {
		case errors.Is(err, repository.ErrTaskProjectNotFound):
			response.BadRequest(
				c,
				"Project not found in your organization",
			)

		case errors.Is(err, repository.ErrTaskAssigneeNotFound):
			response.BadRequest(
				c,
				"Assignee must be an active user in your organization",
			)

		case errors.Is(err, repository.ErrTaskAssigneeNotProjectMember):
			response.BadRequest(
				c,
				"Assignee must be a member of the selected project",
			)

		default:
			slog.Error(
				"creating task failed",
				"error", err,
				"tenant_id", tenantID,
				"actor_id", actorID,
			)

			response.InternalServerError(c)
		}

		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Task created successfully",
		"task":    dto.ToTaskResponse(createdTask),
	})
}

// Update updates a task belonging to the authenticated tenant.
//
// @Summary Update task
// @Description Updates the details of a task belonging to the authenticated organization.
// @Tags tasks
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Task UUID"
// @Param task body updateTaskRequest true "Updated task details"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 404 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /tasks/{id} [put]
func (h *TaskHandler) Update(c *gin.Context) {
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

	taskID, err := taskIDFromPath(c)
	if err != nil {
		response.BadRequest(c, "Invalid task ID")
		return
	}

	var req updateTaskRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid task update request")
		return
	}

	req.Title = strings.TrimSpace(req.Title)
	req.Description = strings.TrimSpace(req.Description)
	req.Status = strings.ToUpper(strings.TrimSpace(req.Status))
	req.Priority = strings.ToUpper(strings.TrimSpace(req.Priority))

	if err := validateTaskRequest(
		req.Title,
		req.Description,
	); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := validateTaskStatusRequest(req.Status); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if err := validateTaskPriorityRequest(req.Priority); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	assigneeID, err := parseOptionalTaskUUID(req.AssigneeID)
	if err != nil {
		response.BadRequest(c, "Invalid assignee ID")
		return
	}

	updatedTask, err := h.service.Update(
		c.Request.Context(),
		repository.TaskUpdateParams{
			TenantID:    tenantID,
			ActorID:     actorID,
			TaskID:      taskID,
			AssigneeID:  assigneeID,
			Title:       req.Title,
			Description: req.Description,
			Status:      req.Status,
			Priority:    req.Priority,
			DueDate:     req.DueDate,
		},
	)

	if err != nil {
		switch {
		case errors.Is(err, repository.ErrTaskNotFound):
			response.NotFound(c, "Task not found")

		case errors.Is(err, repository.ErrTaskAssigneeNotFound):
			response.BadRequest(
				c,
				"Assignee must be an active user in your organization",
			)

		case errors.Is(err, repository.ErrTaskAssigneeNotProjectMember):
			response.BadRequest(
				c,
				"Assignee must be a member of the task's project",
			)

		default:
			slog.Error(
				"updating task failed",
				"error", err,
				"task_id", taskID,
				"tenant_id", tenantID,
				"actor_id", actorID,
			)

			response.InternalServerError(c)
		}

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Task updated successfully",
		"task":    dto.ToTaskResponse(updatedTask),
	})
}

// UpdateStatus allows an authenticated Team Member to update
// only the status of a task assigned to them.
//
// @Summary Update assigned task status
// @Description Allows the authenticated assignee to update only the status of their assigned task.
// @Tags tasks
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Task UUID"
// @Param status body updateTaskStatusRequest true "New task status"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 404 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /tasks/{id}/status [patch]
func (h *TaskHandler) UpdateStatus(c *gin.Context) {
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

	taskID, err := taskIDFromPath(c)
	if err != nil {
		response.BadRequest(c, "Invalid task ID")
		return
	}

	var req updateTaskStatusRequest

	// Reject unknown fields so this endpoint cannot be used
	// to submit title, description, priority or assignee changes.
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		response.BadRequest(
			c,
			"Invalid status update request. Only the status field is allowed.",
		)
		return
	}

	// Reject trailing JSON values or additional request content.
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		response.BadRequest(c, "Invalid status update request")
		return
	}

	req.Status = strings.ToUpper(strings.TrimSpace(req.Status))

	if err := validateTaskStatusRequest(req.Status); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	updatedTask, err := h.service.UpdateStatusAsAssignee(
		c.Request.Context(),
		repository.TaskStatusUpdateParams{
			TenantID: tenantID,
			ActorID:  actorID,
			TaskID:   taskID,
			Status:   req.Status,
		},
	)

	if err != nil {
		switch {
		case errors.Is(err, repository.ErrTaskNotFound):
			response.NotFound(c, "Task not found")

		case errors.Is(err, repository.ErrTaskNotAssignedToActor):
			response.Forbidden(
				c,
				"You can update the status only of tasks assigned to you",
			)

		default:
			slog.Error(
				"updating assigned task status failed",
				"error", err,
				"task_id", taskID,
				"tenant_id", tenantID,
				"actor_id", actorID,
			)

			response.InternalServerError(c)
		}

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Task status updated successfully",
		"task":    dto.ToTaskResponse(updatedTask),
	})
}

// Delete deletes a task belonging to the authenticated tenant.
//
// @Summary Delete task
// @Description Deletes a task that has no related comments or attachments.
// @Tags tasks
// @Security BearerAuth
// @Produce json
// @Param id path string true "Task UUID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 404 {object} response.ErrorEnvelope
// @Failure 409 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /tasks/{id} [delete]
func (h *TaskHandler) Delete(c *gin.Context) {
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

	taskID, err := taskIDFromPath(c)
	if err != nil {
		response.BadRequest(c, "Invalid task ID")
		return
	}

	err = h.service.Delete(
		c.Request.Context(),
		repository.TaskDeleteParams{
			TenantID: tenantID,
			ActorID:  actorID,
			TaskID:   taskID,
		},
	)

	if err != nil {
		switch {
		case errors.Is(err, repository.ErrTaskNotFound):
			response.NotFound(c, "Task not found")

		case errors.Is(err, repository.ErrTaskHasRelatedRecords):
			response.WriteError(
				c,
				http.StatusConflict,
				"TASK_HAS_RELATED_RECORDS",
				"Task cannot be deleted while comments or attachments exist",
			)

		default:
			slog.Error(
				"deleting task failed",
				"error", err,
				"task_id", taskID,
				"tenant_id", tenantID,
				"actor_id", actorID,
			)

			response.InternalServerError(c)
		}

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Task deleted successfully",
	})
}

// taskIDFromPath extracts and validates a task UUID from the URL.
func taskIDFromPath(c *gin.Context) (uuid.UUID, error) {
	taskID, err := uuid.Parse(c.Param("id"))
	if err != nil || taskID == uuid.Nil {
		return uuid.Nil, errors.New("invalid task ID")
	}

	return taskID, nil
}

// parseOptionalTaskUUID parses an optional UUID.
// An absent or null value means the task will have no assignee.
func parseOptionalTaskUUID(value *string) (uuid.UUID, error) {
	if value == nil {
		return uuid.Nil, nil
	}

	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return uuid.Nil, nil
	}

	id, err := uuid.Parse(trimmed)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, errors.New("invalid UUID")
	}

	return id, nil
}

// parseTaskListParams validates task filters, sorting and pagination.
func parseTaskListParams(
	c *gin.Context,
) (repository.TaskListParams, error) {

	params := repository.TaskListParams{
		Search:    strings.TrimSpace(c.Query("search")),
		Status:    strings.ToUpper(strings.TrimSpace(c.Query("status"))),
		Priority:  strings.ToUpper(strings.TrimSpace(c.Query("priority"))),
		SortBy:    strings.ToLower(strings.TrimSpace(c.Query("sort_by"))),
		SortOrder: strings.ToLower(strings.TrimSpace(c.Query("sort_order"))),
		Page:      1,
		PageSize:  10,
	}

	if len(params.Search) > 200 {
		return params, errors.New(
			"search cannot exceed 200 characters",
		)
	}

	if value := strings.TrimSpace(c.Query("project_id")); value != "" {
		id, err := uuid.Parse(value)
		if err != nil || id == uuid.Nil {
			return params, errors.New("invalid project_id")
		}

		params.ProjectID = id
	}

	if value := strings.TrimSpace(c.Query("assignee_id")); value != "" {
		id, err := uuid.Parse(value)
		if err != nil || id == uuid.Nil {
			return params, errors.New("invalid assignee_id")
		}

		params.AssigneeID = id
	}

	if params.Status != "" {
		if err := validateTaskStatusRequest(params.Status); err != nil {
			return params, err
		}
	}

	if params.Priority != "" {
		if err := validateTaskPriorityRequest(params.Priority); err != nil {
			return params, err
		}
	}

	if params.SortBy == "" {
		params.SortBy = "created_at"
	}

	if params.SortBy != "title" &&
		params.SortBy != "created_at" {
		return params, errors.New(
			"sort_by must be title or created_at",
		)
	}

	if params.SortOrder == "" {
		params.SortOrder = "desc"
	}

	if params.SortOrder != "asc" &&
		params.SortOrder != "desc" {
		return params, errors.New(
			"sort_order must be asc or desc",
		)
	}

	page, err := parseTaskQueryInt(c, "page", 1)
	if err != nil {
		return params, errors.New(
			"page must be a valid positive integer",
		)
	}

	pageSize, err := parseTaskQueryInt(c, "page_size", 10)
	if err != nil {
		return params, errors.New(
			"page_size must be a valid positive integer",
		)
	}

	if page > 1000000 {
		return params, errors.New("page number is too large")
	}

	if pageSize > 100 {
		return params, errors.New(
			"page_size cannot exceed 100",
		)
	}

	params.Page = page
	params.PageSize = pageSize

	return params, nil
}

// parseTaskQueryInt parses a positive integer query parameter.
func parseTaskQueryInt(
	c *gin.Context,
	key string,
	defaultValue int,
) (int, error) {

	value := strings.TrimSpace(c.Query(key))
	if value == "" {
		return defaultValue, nil
	}

	number, err := strconv.Atoi(value)
	if err != nil || number < 1 {
		return 0, errors.New("invalid positive integer")
	}

	return number, nil
}

// validateTaskRequest validates the common task fields.
func validateTaskRequest(
	title string,
	description string,
) error {

	if title == "" {
		return errors.New("task title is required")
	}

	if len(title) > 200 {
		return errors.New(
			"task title cannot exceed 200 characters",
		)
	}

	if len(description) > 10000 {
		return errors.New(
			"task description cannot exceed 10000 characters",
		)
	}

	return nil
}

// validateTaskStatusRequest validates the supported task statuses.
func validateTaskStatusRequest(status string) error {
	switch status {
	case "TODO", "IN_PROGRESS", "REVIEW", "DONE":
		return nil

	default:
		return errors.New("invalid task status")
	}
}

// validateTaskPriorityRequest validates the supported task priorities.
func validateTaskPriorityRequest(priority string) error {
	switch priority {
	case "LOW", "MEDIUM", "HIGH":
		return nil

	default:
		return errors.New("invalid task priority")
	}
}
