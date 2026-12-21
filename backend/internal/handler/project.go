package handler

import (
	"errors"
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

// ProjectHandler handles project HTTP requests.
type ProjectHandler struct {
	service *service.ProjectService
}

// NewProjectHandler creates a ProjectHandler.
func NewProjectHandler(projectService *service.ProjectService) *ProjectHandler {
	return &ProjectHandler{
		service: projectService,
	}
}

// createProjectRequest represents the project creation request.
type createProjectRequest struct {
	ManagerID   string     `json:"manager_id" binding:"required,uuid"`
	Name        string     `json:"name" binding:"required"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
}

// updateProjectRequest represents the project update request.
// An empty ManagerID retains the existing manager.
// TenantID and ActorID are intentionally excluded.
type updateProjectRequest struct {
	ManagerID   string     `json:"manager_id"`
	Name        string     `json:"name" binding:"required"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	StartDate   *time.Time `json:"start_date"`
	EndDate     *time.Time `json:"end_date"`
}

// tenantIDFromContext extracts the tenant ID verified by JWT middleware.
func tenantIDFromContext(c *gin.Context) (uuid.UUID, error) {
	tenantID, err := uuid.Parse(c.GetString("tenant_id"))
	if err != nil || tenantID == uuid.Nil {
		return uuid.Nil, errInvalidTenantContext
	}

	return tenantID, nil
}

type contextError string

func (e contextError) Error() string {
	return string(e)
}

const errInvalidTenantContext = contextError(
	"verified tenant context is missing",
)

// authenticatedUserID extracts the authenticated user ID from middleware.
func authenticatedUserID(c *gin.Context) (uuid.UUID, error) {
	userID, err := uuid.Parse(c.GetString("user_id"))
	if err != nil || userID == uuid.Nil {
		return uuid.Nil, errors.New("invalid authenticated user identity")
	}

	return userID, nil
}

// projectIDFromPath extracts and validates the project UUID from the URL.
func projectIDFromPath(c *gin.Context) (uuid.UUID, error) {
	projectID, err := uuid.Parse(c.Param("id"))
	if err != nil || projectID == uuid.Nil {
		return uuid.Nil, errors.New("invalid project ID")
	}

	return projectID, nil
}

// List returns paginated projects for the authenticated tenant.
//
// @Summary List projects
// @Description Returns projects belonging to the authenticated tenant.
// @Tags projects
// @Security BearerAuth
// @Produce json
// @Param search query string false "Search project name"
// @Param status query string false "Project status"
// @Param priority query string false "Project priority"
// @Param sort_by query string false "Sort field: name or created_at"
// @Param sort_order query string false "Sort direction: asc or desc"
// @Param page query int false "Page number"
// @Param page_size query int false "Number of records per page"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /projects [get]
func (h *ProjectHandler) List(c *gin.Context) {
	if h.service == nil {
		response.InternalServerError(c)
		return
	}

	tenantID, err := tenantIDFromContext(c)
	if err != nil {
		response.Forbidden(c, "Verified tenant context is required")
		return
	}

	params, err := parseProjectListParams(c)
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
		slog.Error("listing projects failed", "error", err, "tenant_id", tenantID)
		response.InternalServerError(c)
		return
	}

	projects := make([]dto.ProjectResponse, 0, len(result.Projects))

	for _, p := range result.Projects {
		projects = append(projects, dto.ToProjectResponse(p))
	}

	c.JSON(http.StatusOK, gin.H{
		"projects":  projects,
		"total":     result.Total,
		"page":      result.Page,
		"page_size": result.PageSize,
	})
}

// Get returns one project belonging to the authenticated tenant.
//
// @Summary Get project
// @Description Returns a project belonging to the authenticated tenant.
// @Tags projects
// @Security BearerAuth
// @Produce json
// @Param id path string true "Project UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 404 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /projects/{id} [get]
func (h *ProjectHandler) Get(c *gin.Context) {
	if h.service == nil {
		response.InternalServerError(c)
		return
	}

	tenantID, err := tenantIDFromContext(c)
	if err != nil {
		response.Forbidden(c, "Verified tenant context is required")
		return
	}

	projectID, err := projectIDFromPath(c)
	if err != nil {
		response.BadRequest(c, "Invalid project ID")
		return
	}

	result, err := h.service.Get(
		c.Request.Context(),
		tenantID,
		projectID,
	)

	if err != nil {
		if ent.IsNotFound(err) {
			response.NotFound(c, "Project not found")
			return
		}

		slog.Error(
			"getting project failed",
			"error", err,
			"project_id", projectID,
			"tenant_id", tenantID,
		)
		response.InternalServerError(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"project": dto.ToProjectResponse(result),
	})
}

// Create creates a project for the authenticated tenant.
//
// @Summary Create project
// @Description Creates a project for the authenticated organization.
// @Tags projects
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param project body createProjectRequest true "Project details"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /projects [post]
func (h *ProjectHandler) Create(c *gin.Context) {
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

	var req createProjectRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid project request")
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Description = strings.TrimSpace(req.Description)
	req.Status = strings.ToUpper(strings.TrimSpace(req.Status))
	req.Priority = strings.ToUpper(strings.TrimSpace(req.Priority))

	if err := validateProjectRequest(
		req.Name,
		req.Description,
		req.Status,
		req.Priority,
		req.StartDate,
		req.EndDate,
	); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	managerID, err := uuid.Parse(req.ManagerID)
	if err != nil || managerID == uuid.Nil {
		response.BadRequest(c, "Invalid project manager ID")
		return
	}

	createdProject, err := h.service.Create(
		c.Request.Context(),
		repository.ProjectCreateParams{
			TenantID:    tenantID,
			ActorID:     actorID,
			ManagerID:   managerID,
			Name:        req.Name,
			Description: req.Description,
			Status:      req.Status,
			Priority:    req.Priority,
			StartDate:   req.StartDate,
			EndDate:     req.EndDate,
		},
	)

	if err != nil {
		if errors.Is(err, repository.ErrProjectManagerNotFound) {
			response.BadRequest(
				c,
				"Manager must be an active Project Manager in your organization",
			)
			return
		}

		slog.Error(
			"creating project failed",
			"error", err,
			"tenant_id", tenantID,
			"actor_id", actorID,
		)
		response.InternalServerError(c)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Project created successfully",
		"project": dto.ToProjectResponse(createdProject),
	})
}

// Update updates a project belonging to the authenticated tenant.
//
// @Summary Update project
// @Description Updates a project belonging to the authenticated organization.
// @Tags projects
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Project UUID"
// @Param project body updateProjectRequest true "Updated project details"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 404 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /projects/{id} [put]
func (h *ProjectHandler) Update(c *gin.Context) {
	if h.service == nil {
		response.InternalServerError(c)
		return
	}

	// Obtain tenant and actor from verified authentication context.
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

	projectID, err := projectIDFromPath(c)
	if err != nil {
		response.BadRequest(c, "Invalid project ID")
		return
	}

	var req updateProjectRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid project update request")
		return
	}

	req.ManagerID = strings.TrimSpace(req.ManagerID)
	req.Name = strings.TrimSpace(req.Name)
	req.Description = strings.TrimSpace(req.Description)
	req.Status = strings.ToUpper(strings.TrimSpace(req.Status))
	req.Priority = strings.ToUpper(strings.TrimSpace(req.Priority))

	if err := validateProjectRequest(
		req.Name,
		req.Description,
		req.Status,
		req.Priority,
		req.StartDate,
		req.EndDate,
	); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	var managerID uuid.UUID

	if req.ManagerID != "" {
		managerID, err = uuid.Parse(req.ManagerID)
		if err != nil || managerID == uuid.Nil {
			response.BadRequest(c, "Invalid project manager ID")
			return
		}
	}

	updatedProject, err := h.service.Update(
		c.Request.Context(),
		repository.ProjectUpdateParams{
			TenantID:    tenantID,
			ActorID:     actorID,
			ProjectID:   projectID,
			ManagerID:   managerID,
			Name:        req.Name,
			Description: req.Description,
			Status:      req.Status,
			Priority:    req.Priority,
			StartDate:   req.StartDate,
			EndDate:     req.EndDate,
		},
	)

	if err != nil {
		// Log the underlying error in the backend terminal.
		// Do not expose database details to the API client.
		slog.Error(
			"Project update failed",
			"error", err,
			"project_id", projectID,
			"tenant_id", tenantID,
			"actor_id", actorID,
		)

		switch {
		case errors.Is(err, repository.ErrProjectManagerNotFound):
			response.BadRequest(
				c,
				"Manager must be an active Project Manager in your organization",
			)

		case ent.IsNotFound(err):
			response.NotFound(c, "Project not found")

		default:
			response.InternalServerError(c)
		}

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Project updated successfully",
		"project": dto.ToProjectResponse(updatedProject),
	})
}

// Delete deletes a project belonging to the authenticated tenant.
//
// Projects containing tasks or members cannot be deleted.
//
// @Summary Delete project
// @Description Deletes a project with no tasks or members.
// @Tags projects
// @Security BearerAuth
// @Produce json
// @Param id path string true "Project UUID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 404 {object} response.ErrorEnvelope
// @Failure 409 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /projects/{id} [delete]
func (h *ProjectHandler) Delete(c *gin.Context) {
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

	projectID, err := projectIDFromPath(c)
	if err != nil {
		response.BadRequest(c, "Invalid project ID")
		return
	}

	err = h.service.Delete(
		c.Request.Context(),
		repository.ProjectDeleteParams{
			TenantID:  tenantID,
			ActorID:   actorID,
			ProjectID: projectID,
		},
	)

	if err != nil {
		slog.Error(
			"Project deletion failed",
			"error", err,
			"project_id", projectID,
			"tenant_id", tenantID,
			"actor_id", actorID,
		)

		switch {
		case errors.Is(err, repository.ErrProjectHasRelatedRecords):
			response.WriteError(
				c,
				http.StatusConflict,
				"PROJECT_HAS_RELATED_RECORDS",
				"Project cannot be deleted while it has tasks or members",
			)

		case ent.IsNotFound(err):
			response.NotFound(c, "Project not found")

		default:
			response.InternalServerError(c)
		}

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Project deleted successfully",
	})
}

// validateProjectRequest validates common project request fields.
func validateProjectRequest(
	name string,
	description string,
	status string,
	priority string,
	startDate *time.Time,
	endDate *time.Time,
) error {
	if name == "" {
		return contextError("Project name is required")
	}

	if len(name) > 200 {
		return contextError("Project name cannot exceed 200 characters")
	}

	if len(description) > 5000 {
		return contextError("Project description cannot exceed 5000 characters")
	}

	if status != "" {
		switch status {
		case "PLANNED", "ACTIVE", "COMPLETED", "ON_HOLD":
		default:
			return contextError("Invalid project status")
		}
	}

	if priority != "" {
		switch priority {
		case "LOW", "MEDIUM", "HIGH":
		default:
			return contextError("Invalid project priority")
		}
	}

	if startDate != nil && endDate != nil && endDate.Before(*startDate) {
		return contextError("End date cannot be before start date")
	}

	return nil
}

// parseProjectListParams validates search, filters and pagination.
func parseProjectListParams(
	c *gin.Context,
) (repository.ProjectListParams, error) {
	params := repository.ProjectListParams{
		Search:    strings.TrimSpace(c.Query("search")),
		Status:    strings.ToUpper(strings.TrimSpace(c.Query("status"))),
		Priority:  strings.ToUpper(strings.TrimSpace(c.Query("priority"))),
		SortBy:    strings.ToLower(strings.TrimSpace(c.Query("sort_by"))),
		SortOrder: strings.ToLower(strings.TrimSpace(c.Query("sort_order"))),
		Page:      1,
		PageSize:  10,
	}

	if len(params.Search) > 200 {
		return params, contextError("search cannot exceed 200 characters")
	}

	if params.Status != "" {
		switch params.Status {
		case "PLANNED", "ACTIVE", "COMPLETED", "ON_HOLD":
		default:
			return params, contextError("invalid project status")
		}
	}

	if params.Priority != "" {
		switch params.Priority {
		case "LOW", "MEDIUM", "HIGH":
		default:
			return params, contextError("invalid project priority")
		}
	}

	if params.SortBy == "" {
		params.SortBy = "created_at"
	}

	switch params.SortBy {
	case "name", "created_at":
	default:
		return params, contextError("invalid sort_by value")
	}

	if params.SortOrder == "" {
		params.SortOrder = "desc"
	}

	if params.SortOrder != "asc" && params.SortOrder != "desc" {
		return params, contextError("sort_order must be asc or desc")
	}

	page, err := parsePositiveQueryInt(c, "page", 1)
	if err != nil {
		return params, contextError("page must be a valid positive integer")
	}

	pageSize, err := parsePositiveQueryInt(c, "page_size", 10)
	if err != nil {
		return params, contextError("page_size must be a valid positive integer")
	}

	if page > 1000000 {
		return params, contextError("page number is too large")
	}

	if pageSize > 100 {
		return params, contextError("page_size cannot exceed 100")
	}

	params.Page = page
	params.PageSize = pageSize

	return params, nil
}

// parsePositiveQueryInt parses a positive integer query parameter.
func parsePositiveQueryInt(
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
		return 0, contextError("invalid integer parameter")
	}

	return number, nil
}

// addProjectMemberRequest represents a request to add a user to a project.
type addProjectMemberRequest struct {
	UserID string `json:"user_id" binding:"required,uuid"`
}

// ListMembers returns members belonging to a project in the authenticated tenant.
//
// @Summary List project members
// @Tags projects
// @Security BearerAuth
// @Produce json
// @Param id path string true "Project UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 404 {object} response.ErrorEnvelope
// @Router /projects/{id}/members [get]
func (h *ProjectHandler) ListMembers(c *gin.Context) {
	if h.service == nil {
		response.InternalServerError(c)
		return
	}

	tenantID, err := tenantIDFromContext(c)
	if err != nil {
		response.Forbidden(c, "Verified tenant context is required")
		return
	}

	projectID, err := projectIDFromPath(c)
	if err != nil {
		response.BadRequest(c, "Invalid project ID")
		return
	}

	members, err := h.service.ListMembers(
		c.Request.Context(),
		tenantID,
		projectID,
	)
	if err != nil {
		if ent.IsNotFound(err) {
			response.NotFound(c, "Project not found")
			return
		}

		slog.Error(
			"listing project members failed",
			"error", err,
			"project_id", projectID,
			"tenant_id", tenantID,
		)

		response.InternalServerError(c)
		return
	}

	result := make([]gin.H, 0, len(members))

	for _, member := range members {
		item := gin.H{
			"id":              member.ID.String(),
			"project_id":      member.ProjectID.String(),
			"user_id":         member.UserID.String(),
			"role_in_project": member.RoleInProject,
			"joined_at":       member.JoinedAt,
		}

		if member.Edges.User != nil {
			item["user"] = gin.H{
				"id":        member.Edges.User.ID.String(),
				"full_name": member.Edges.User.FullName,
				"email":     member.Edges.User.Email,
				"role":      member.Edges.User.Role,
				"is_active": member.Edges.User.IsActive,
			}
		}

		result = append(result, item)
	}

	c.JSON(http.StatusOK, gin.H{
		"members": result,
		"total":   len(result),
	})
}

// AddMember adds an existing active organization user to a project.
//
// @Summary Add project member
// @Tags projects
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Project UUID"
// @Param member body addProjectMemberRequest true "Member user ID"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 404 {object} response.ErrorEnvelope
// @Failure 409 {object} response.ErrorEnvelope
// @Router /projects/{id}/members [post]
func (h *ProjectHandler) AddMember(c *gin.Context) {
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

	projectID, err := projectIDFromPath(c)
	if err != nil {
		response.BadRequest(c, "Invalid project ID")
		return
	}

	var req addProjectMemberRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "A valid user_id is required")
		return
	}

	userID, err := uuid.Parse(strings.TrimSpace(req.UserID))
	if err != nil || userID == uuid.Nil {
		response.BadRequest(c, "Invalid member user ID")
		return
	}

	member, err := h.service.AddMember(
		c.Request.Context(),
		repository.ProjectMemberCreateParams{
			TenantID:  tenantID,
			ActorID:   actorID,
			ProjectID: projectID,
			UserID:    userID,
		},
	)

	if err != nil {
		switch {
		case errors.Is(err, repository.ErrProjectMemberAlreadyExists):
			response.WriteError(
				c,
				http.StatusConflict,
				"PROJECT_MEMBER_ALREADY_EXISTS",
				"User is already a member of this project",
			)

		case errors.Is(err, repository.ErrProjectMemberUserNotFound):
			response.BadRequest(
				c,
				"User must be active and belong to your organization",
			)

		case ent.IsNotFound(err):
			response.NotFound(c, "Project not found")

		default:
			slog.Error(
				"adding project member failed",
				"error", err,
				"project_id", projectID,
				"user_id", userID,
				"tenant_id", tenantID,
				"actor_id", actorID,
			)
			response.InternalServerError(c)
		}

		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Project member added successfully",
		"member": gin.H{
			"id":              member.ID.String(),
			"project_id":      member.ProjectID.String(),
			"user_id":         member.UserID.String(),
			"role_in_project": member.RoleInProject,
			"joined_at":       member.JoinedAt,
		},
	})
}

// RemoveMember removes a user from a project.
//
// A user with assigned tasks cannot be removed until those tasks are reassigned.
//
// @Summary Remove project member
// @Tags projects
// @Security BearerAuth
// @Produce json
// @Param id path string true "Project UUID"
// @Param user_id path string true "User UUID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 404 {object} response.ErrorEnvelope
// @Failure 409 {object} response.ErrorEnvelope
// @Router /projects/{id}/members/{user_id} [delete]
func (h *ProjectHandler) RemoveMember(c *gin.Context) {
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

	projectID, err := projectIDFromPath(c)
	if err != nil {
		response.BadRequest(c, "Invalid project ID")
		return
	}

	userID, err := uuid.Parse(c.Param("user_id"))
	if err != nil || userID == uuid.Nil {
		response.BadRequest(c, "Invalid member user ID")
		return
	}

	err = h.service.RemoveMember(
		c.Request.Context(),
		repository.ProjectMemberDeleteParams{
			TenantID:  tenantID,
			ActorID:   actorID,
			ProjectID: projectID,
			UserID:    userID,
		},
	)

	if err != nil {
		switch {
		case errors.Is(err, repository.ErrProjectMemberNotFound):
			response.NotFound(c, "Project membership not found")

		case errors.Is(err, repository.ErrProjectMemberHasAssignedTasks):
			response.WriteError(
				c,
				http.StatusConflict,
				"PROJECT_MEMBER_HAS_ASSIGNED_TASKS",
				"Reassign this member's tasks before removing them from the project",
			)

		case ent.IsNotFound(err):
			response.NotFound(c, "Project not found")

		default:
			slog.Error(
				"removing project member failed",
				"error", err,
				"project_id", projectID,
				"user_id", userID,
				"tenant_id", tenantID,
				"actor_id", actorID,
			)
			response.InternalServerError(c)
		}

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Project member removed successfully",
	})
}
