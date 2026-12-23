package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/projectsphere/backend/internal/repository"
	"github.com/projectsphere/backend/internal/service"
	"github.com/projectsphere/backend/internal/response"
)

// ProjectMemberHandler handles project membership HTTP requests.
type ProjectMemberHandler struct {
	service *service.ProjectMemberService
}

// NewProjectMemberHandler creates a ProjectMemberHandler.
func NewProjectMemberHandler(
	projectMemberService *service.ProjectMemberService,
) *ProjectMemberHandler {
	return &ProjectMemberHandler{
		service: projectMemberService,
	}
}

type addProjectMemberRequest struct {
	UserID string `json:"user_id" binding:"required,uuid"`
}

// writeProjectMemberError converts membership errors into HTTP responses.
func writeProjectMemberError(
	c *gin.Context,
	err error,
	operation string,
) {
	switch {
	case errors.Is(err, repository.ErrProjectMemberProjectNotFound):
		response.NotFound(c, "Project not found")

	case errors.Is(err, repository.ErrProjectMemberAccessDenied):
		response.Forbidden(c, "You cannot manage members of this project")

	case errors.Is(err, repository.ErrProjectMemberUserNotFound):
		response.BadRequest(
			c,
			"Selected user must be an active Team Member in your organization",
		)

	case errors.Is(err, repository.ErrProjectMemberAlreadyExists):
		response.WriteError(
			c,
			http.StatusConflict,
			"PROJECT_MEMBER_EXISTS",
			"User is already a member of this project",
		)

	case errors.Is(err, repository.ErrProjectMemberNotFound):
		response.NotFound(c, "Project membership not found")

	case errors.Is(err, repository.ErrProjectMemberCannotRemoveManager):
		response.BadRequest(
			c,
			"The project manager cannot be removed from the project",
		)

	case errors.Is(err, repository.ErrProjectMemberHasAssignedTasks):
		response.WriteError(
			c,
			http.StatusConflict,
			"PROJECT_MEMBER_HAS_ASSIGNED_TASKS",
			"Reassign this member's project tasks before removing the member",
		)

	default:
		slog.Error(
			"project member operation failed",
			"operation", operation,
			"error", err,
		)
		response.InternalServerError(c)
	}
}

// List returns all members of a project.
func (h *ProjectMemberHandler) List(c *gin.Context) {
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

	members, err := h.service.List(
		c.Request.Context(),
		tenantID,
		actorID,
		projectID,
	)

	if err != nil {
		writeProjectMemberError(c, err, "list")
		return
	}

	result := make([]gin.H, 0, len(members))

	for _, member := range members {
		memberUser := member.Edges.User

		if memberUser == nil {
			continue
		}

		result = append(result, gin.H{
			"id":              member.ID.String(),
			"tenant_id":       member.TenantID.String(),
			"project_id":      member.ProjectID.String(),
			"user_id":         member.UserID.String(),
			"full_name":       memberUser.FullName,
			"email":           memberUser.Email,
			"role":            string(memberUser.Role),
			"role_in_project": member.RoleInProject,
			"joined_at":       member.JoinedAt,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"members": result,
	})
}

// AvailableUsers returns active Team Members not yet added to a project.
func (h *ProjectMemberHandler) AvailableUsers(c *gin.Context) {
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

	users, err := h.service.AvailableUsers(
		c.Request.Context(),
		tenantID,
		actorID,
		projectID,
	)

	if err != nil {
		writeProjectMemberError(c, err, "available users")
		return
	}

	result := make([]gin.H, 0, len(users))

	for _, member := range users {
		result = append(result, gin.H{
			"id":        member.ID.String(),
			"full_name": member.FullName,
			"email":     member.Email,
			"role":      string(member.Role),
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"users": result,
	})
}

// Add adds an active Team Member to a project.
func (h *ProjectMemberHandler) Add(c *gin.Context) {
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

	userID, err := uuid.Parse(req.UserID)
	if err != nil || userID == uuid.Nil {
		response.BadRequest(c, "Invalid user ID")
		return
	}

	err = h.service.Add(
		c.Request.Context(),
		tenantID,
		actorID,
		projectID,
		userID,
	)

	if err != nil {
		writeProjectMemberError(c, err, "add")
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Project member added successfully",
	})
}

// Remove removes a project member.
func (h *ProjectMemberHandler) Remove(c *gin.Context) {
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
		response.BadRequest(c, "Invalid user ID")
		return
	}

	err = h.service.Remove(
		c.Request.Context(),
		tenantID,
		actorID,
		projectID,
		userID,
	)

	if err != nil {
		writeProjectMemberError(c, err, "remove")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Project member removed successfully",
	})
}