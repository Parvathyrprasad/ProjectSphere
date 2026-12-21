package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"net/mail"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/internal/dto"
	"github.com/projectsphere/backend/internal/repository"
	"github.com/projectsphere/backend/internal/response"
	"github.com/projectsphere/backend/internal/service"
)

// UserHandler handles User Management HTTP requests.
type UserHandler struct {
	service *service.UserService
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		service: userService,
	}
}

// createUserRequest represents a new tenant user.
type createUserRequest struct {
	FullName string `json:"full_name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
	Role     string `json:"role" binding:"required"`
}

// updateUserRequest represents an existing tenant user update.
type updateUserRequest struct {
	FullName string `json:"full_name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password"`
	Role     string `json:"role"`
	IsActive *bool  `json:"is_active"`
}

// List returns paginated users belonging to the authenticated tenant.
//
// Project Managers are restricted to active TEAM_MEMBER accounts.
// Organization Admins retain the existing list filters.
//
// @Summary List organization users
// @Description Returns users belonging to the authenticated organization.
// @Tags users
// @Security BearerAuth
// @Produce json
// @Param search query string false "Search by name or email"
// @Param role query string false "Filter by role"
// @Param is_active query bool false "Filter by account status"
// @Param sort_by query string false "Sort by full_name or created_at"
// @Param sort_order query string false "asc or desc"
// @Param page query int false "Page number"
// @Param page_size query int false "Number of records per page"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /users [get]
func (h *UserHandler) List(c *gin.Context) {
	if h.service == nil {
		response.InternalServerError(c)
		return
	}

	tenantID, err := tenantIDFromContext(c)
	if err != nil {
		response.Forbidden(c, "Verified tenant context is required")
		return
	}

	params, err := parseUserListParams(c)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	// Project Managers may only view active Team Members.
	// Do not trust role or account-status filters supplied by the client.
	if c.GetString("role") == "PROJECT_MANAGER" {
		active := true
		params.Role = "TEAM_MEMBER"
		params.IsActive = &active
	}

	result, err := h.service.List(
		c.Request.Context(),
		tenantID,
		params,
	)
	if err != nil {
		slog.Error(
			"listing users failed",
			"error", err,
			"tenant_id", tenantID,
		)

		response.InternalServerError(c)
		return
	}

	users := make([]dto.UserResponse, 0, len(result.Users))

	for _, u := range result.Users {
		users = append(users, dto.ToUserResponse(u))
	}

	c.JSON(http.StatusOK, gin.H{
		"users":     users,
		"total":     result.Total,
		"page":      result.Page,
		"page_size": result.PageSize,
	})
}

// Get retrieves one user belonging to the authenticated tenant.
//
// @Summary Get organization user
// @Description Returns one user belonging to the authenticated organization.
// @Tags users
// @Security BearerAuth
// @Produce json
// @Param id path string true "User UUID"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 404 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /users/{id} [get]
func (h *UserHandler) Get(c *gin.Context) {
	if h.service == nil {
		response.InternalServerError(c)
		return
	}

	tenantID, err := tenantIDFromContext(c)
	if err != nil {
		response.Forbidden(c, "Verified tenant context is required")
		return
	}

	userID, err := userIDFromPath(c)
	if err != nil {
		response.BadRequest(c, "Invalid user ID")
		return
	}

	result, err := h.service.Get(
		c.Request.Context(),
		tenantID,
		userID,
	)

	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) ||
			ent.IsNotFound(err) {
			response.NotFound(c, "User not found")
			return
		}

		slog.Error(
			"getting user failed",
			"error", err,
			"user_id", userID,
			"tenant_id", tenantID,
		)

		response.InternalServerError(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"user": dto.ToUserResponse(result),
	})
}

// Create creates a user inside the authenticated organization.
//
// TenantID and ActorID are extracted from verified middleware context.
// An organization admin cannot create a Super Admin.
//
// @Summary Create organization user
// @Description Creates a user inside the authenticated organization.
// @Tags users
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param user body createUserRequest true "New user details"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 409 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /users [post]
func (h *UserHandler) Create(c *gin.Context) {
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

	var req createUserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid user creation request")
		return
	}

	req.FullName = strings.TrimSpace(req.FullName)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Role = strings.ToUpper(strings.TrimSpace(req.Role))

	if err := validateUserRequest(
		req.FullName,
		req.Email,
		req.Password,
		req.Role,
	); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	createdUser, err := h.service.Create(
		c.Request.Context(),
		service.UserCreateInput{
			TenantID: tenantID,
			ActorID:  actorID,
			FullName: req.FullName,
			Email:    req.Email,
			Password: req.Password,
			Role:     req.Role,
		},
	)

	if err != nil {
		switch {
		case errors.Is(err, repository.ErrUserEmailAlreadyExists):
			response.WriteError(
				c,
				http.StatusConflict,
				"EMAIL_ALREADY_EXISTS",
				"This email address is already registered",
			)

		case errors.Is(err, repository.ErrInvalidUserRole):
			response.BadRequest(c, "Invalid tenant user role")

		case errors.Is(err, repository.ErrUserAdminNotFound):
			response.Forbidden(
				c,
				"Only an active organization admin can manage users",
			)

		default:
			slog.Error(
				"creating user failed",
				"error", err,
				"tenant_id", tenantID,
				"actor_id", actorID,
			)

			response.InternalServerError(c)
		}

		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "User created successfully",
		"user":    dto.ToUserResponse(createdUser),
	})
}

// Update updates a user belonging to the authenticated organization.
//
// @Summary Update organization user
// @Description Updates an organization user's details, role, password or active status.
// @Tags users
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "User UUID"
// @Param user body updateUserRequest true "Updated user details"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 404 {object} response.ErrorEnvelope
// @Failure 409 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /users/{id} [put]
func (h *UserHandler) Update(c *gin.Context) {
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

	userID, err := userIDFromPath(c)
	if err != nil {
		response.BadRequest(c, "Invalid user ID")
		return
	}

	var req updateUserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid user update request")
		return
	}

	req.FullName = strings.TrimSpace(req.FullName)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Role = strings.ToUpper(strings.TrimSpace(req.Role))

	if req.FullName == "" || len(req.FullName) > 150 {
		response.BadRequest(
			c,
			"Full name is required and cannot exceed 150 characters",
		)
		return
	}

	if err := validateEmail(req.Email); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	if req.Password != "" {
		if err := validateUserPassword(req.Password); err != nil {
			response.BadRequest(c, err.Error())
			return
		}
	}

	if req.Role != "" && !isAllowedTenantRole(req.Role) {
		response.BadRequest(c, "Invalid tenant user role")
		return
	}

	updatedUser, err := h.service.Update(
		c.Request.Context(),
		service.UserUpdateInput{
			TenantID: tenantID,
			ActorID:  actorID,
			UserID:   userID,
			FullName: req.FullName,
			Email:    req.Email,
			Password: req.Password,
			Role:     req.Role,
			IsActive: req.IsActive,
		},
	)

	if err != nil {
		switch {
		case errors.Is(err, repository.ErrUserNotFound):
			response.NotFound(c, "User not found")

		case errors.Is(err, repository.ErrUserEmailAlreadyExists):
			response.WriteError(
				c,
				http.StatusConflict,
				"EMAIL_ALREADY_EXISTS",
				"This email address is already registered",
			)

		case errors.Is(err, repository.ErrInvalidUserRole):
			response.BadRequest(c, "Invalid tenant user role")

		case errors.Is(err, repository.ErrUserAdminNotFound):
			response.Forbidden(
				c,
				"Only an active organization admin can manage users",
			)

		case errors.Is(err, repository.ErrCannotDeactivateSelf):
			response.WriteError(
				c,
				http.StatusConflict,
				"USER_STATUS_CONFLICT",
				"An organization admin cannot deactivate their own account",
			)

		case errors.Is(err, repository.ErrCannotChangeOwnRole):
			response.WriteError(
				c,
				http.StatusConflict,
				"USER_ROLE_CONFLICT",
				"An organization admin cannot change their own role",
			)

		case errors.Is(err, repository.ErrLastActiveOrgAdmin):
			response.WriteError(
				c,
				http.StatusConflict,
				"LAST_ACTIVE_ADMIN",
				"Cannot deactivate or demote the last active organization admin",
			)

		default:
			slog.Error(
				"updating user failed",
				"error", err,
				"user_id", userID,
				"tenant_id", tenantID,
				"actor_id", actorID,
			)

			response.InternalServerError(c)
		}

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User updated successfully",
		"user":    dto.ToUserResponse(updatedUser),
	})
}

// Delete safely deactivates a user instead of physically deleting the record.
//
// @Summary Deactivate organization user
// @Description Deactivates a user while preserving historical relationships and audit records.
// @Tags users
// @Security BearerAuth
// @Produce json
// @Param id path string true "User UUID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 404 {object} response.ErrorEnvelope
// @Failure 409 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /users/{id} [delete]
func (h *UserHandler) Delete(c *gin.Context) {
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

	userID, err := userIDFromPath(c)
	if err != nil {
		response.BadRequest(c, "Invalid user ID")
		return
	}

	err = h.service.Deactivate(
		c.Request.Context(),
		repository.UserDeleteParams{
			TenantID: tenantID,
			ActorID:  actorID,
			UserID:   userID,
		},
	)

	if err != nil {
		switch {
		case errors.Is(err, repository.ErrUserNotFound):
			response.NotFound(c, "User not found")

		case errors.Is(err, repository.ErrUserAdminNotFound):
			response.Forbidden(
				c,
				"Only an active organization admin can manage users",
			)

		case errors.Is(err, repository.ErrCannotDeactivateSelf):
			response.WriteError(
				c,
				http.StatusConflict,
				"USER_STATUS_CONFLICT",
				"An organization admin cannot deactivate their own account",
			)

		case errors.Is(err, repository.ErrLastActiveOrgAdmin):
			response.WriteError(
				c,
				http.StatusConflict,
				"LAST_ACTIVE_ADMIN",
				"Cannot deactivate the last active organization admin",
			)

		default:
			slog.Error(
				"deactivating user failed",
				"error", err,
				"user_id", userID,
				"tenant_id", tenantID,
				"actor_id", actorID,
			)

			response.InternalServerError(c)
		}

		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User deactivated successfully",
	})
}

// userIDFromPath extracts and validates the user ID from the URL.
func userIDFromPath(c *gin.Context) (uuid.UUID, error) {
	userID, err := uuid.Parse(c.Param("id"))
	if err != nil || userID == uuid.Nil {
		return uuid.Nil, errors.New("invalid user ID")
	}

	return userID, nil
}

// parseUserListParams validates search, filters and pagination.
func parseUserListParams(
	c *gin.Context,
) (repository.UserListParams, error) {

	params := repository.UserListParams{
		Search:    strings.TrimSpace(c.Query("search")),
		Role:      strings.ToUpper(strings.TrimSpace(c.Query("role"))),
		SortBy:    strings.ToLower(strings.TrimSpace(c.Query("sort_by"))),
		SortOrder: strings.ToLower(strings.TrimSpace(c.Query("sort_order"))),
		Page:      1,
		PageSize:  10,
	}

	if len(params.Search) > 200 {
		return params, errors.New("search cannot exceed 200 characters")
	}

	if params.Role != "" && !isAllowedTenantRole(params.Role) {
		return params, errors.New("invalid tenant user role")
	}

	if value := strings.TrimSpace(c.Query("is_active")); value != "" {
		isActive, err := strconv.ParseBool(value)
		if err != nil {
			return params, errors.New("is_active must be true or false")
		}

		params.IsActive = &isActive
	}

	if params.SortBy == "" {
		params.SortBy = "created_at"
	}

	if params.SortBy != "full_name" &&
		params.SortBy != "created_at" {
		return params, errors.New(
			"sort_by must be full_name or created_at",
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

	page, err := parsePositiveQueryInt(c, "page", 1)
	if err != nil {
		return params, errors.New(
			"page must be a valid positive integer",
		)
	}

	pageSize, err := parsePositiveQueryInt(c, "page_size", 10)
	if err != nil {
		return params, errors.New(
			"page_size must be a valid positive integer",
		)
	}

	if page > 1000000 {
		return params, errors.New("page number is too large")
	}

	if pageSize > 100 {
		return params, errors.New("page_size cannot exceed 100")
	}

	params.Page = page
	params.PageSize = pageSize

	return params, nil
}

// validateUserRequest validates the fields required to create a user.
func validateUserRequest(
	fullName string,
	email string,
	password string,
	role string,
) error {

	if fullName == "" || len(fullName) > 150 {
		return errors.New(
			"full name is required and cannot exceed 150 characters",
		)
	}

	if err := validateEmail(email); err != nil {
		return err
	}

	if err := validateUserPassword(password); err != nil {
		return err
	}

	if !isAllowedTenantRole(role) {
		return errors.New(
			"role must be ORG_ADMIN, PROJECT_MANAGER or TEAM_MEMBER",
		)
	}

	return nil
}

// validateEmail checks email syntax using the standard library.
func validateEmail(email string) error {
	if email == "" || len(email) > 254 {
		return errors.New("valid email address is required")
	}

	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return errors.New("invalid email address")
	}

	return nil
}

// validateUserPassword applies bcrypt-compatible password limits.
func validateUserPassword(password string) error {
	if len(password) < 8 {
		return errors.New(
			"password must contain at least 8 characters",
		)
	}

	if len([]byte(password)) > 72 {
		return errors.New(
			"password cannot exceed 72 bytes",
		)
	}

	return nil
}

// isAllowedTenantRole prevents tenant admins from assigning Super Admin.
func isAllowedTenantRole(role string) bool {
	switch role {
	case "ORG_ADMIN", "PROJECT_MANAGER", "TEAM_MEMBER":
		return true

	default:
		return false
	}
}
