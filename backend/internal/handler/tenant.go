package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/internal/dto"
	"github.com/projectsphere/backend/internal/repository"
	"github.com/projectsphere/backend/internal/response"
	"github.com/projectsphere/backend/internal/service"
)

// TenantHandler handles Super Admin tenant management requests.
type TenantHandler struct {
	service *service.TenantService
}

// NewTenantHandler creates a new TenantHandler.
func NewTenantHandler(tenantService *service.TenantService) *TenantHandler {
	return &TenantHandler{
		service: tenantService,
	}
}

// createTenantRequest represents a new organization
// and its first Organization Admin.
type createTenantRequest struct {
	Name         string `json:"name" binding:"required,max=120"`
	Slug         string `json:"slug" binding:"required"`
	ContactEmail string `json:"contact_email" binding:"required,email"`

	AdminFullName string `json:"admin_full_name" binding:"required,max=120"`
	AdminEmail    string `json:"admin_email" binding:"required,email"`
	AdminPassword string `json:"admin_password" binding:"required,min=8"`
}

// updateTenantStatusRequest represents a tenant status update.
type updateTenantStatusRequest struct {
	Status string `json:"status" binding:"required,oneof=ACTIVE INACTIVE"`
}

// parseTenantListParams reads tenant listing filters and pagination.
func parseTenantListParams(
	c *gin.Context,
) (repository.TenantListParams, error) {

	params := repository.TenantListParams{
		Search:   c.Query("search"),
		Status:   c.Query("status"),
		Page:     1,
		PageSize: 10,
	}

	if value := c.Query("page"); value != "" {
		page, err := strconv.Atoi(value)
		if err != nil || page < 1 {
			return params, errors.New(
				"page must be a positive integer",
			)
		}

		params.Page = page
	}

	if value := c.Query("page_size"); value != "" {
		pageSize, err := strconv.Atoi(value)
		if err != nil || pageSize < 1 {
			return params, errors.New(
				"page_size must be a positive integer",
			)
		}

		if pageSize > 100 {
			return params, errors.New(
				"page_size cannot exceed 100",
			)
		}

		params.PageSize = pageSize
	}

	return params, nil
}

// List returns all tenants with optional filtering and pagination.
//
// @Summary List tenants
// @Description Returns a paginated list of platform tenants. Super Admin only.
// @Tags admin-tenants
// @Security BearerAuth
// @Produce json
// @Param search query string false "Search by tenant name"
// @Param status query string false "ACTIVE or INACTIVE"
// @Param page query int false "Page number"
// @Param page_size query int false "Number of records per page"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /admin/tenants [get]
func (h *TenantHandler) List(c *gin.Context) {
	if h.service == nil {
		response.InternalServerError(c)
		return
	}

	params, err := parseTenantListParams(c)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	result, err := h.service.List(
		c.Request.Context(),
		params,
	)
	if err != nil {
		slog.Error(
			"listing tenants failed",
			"error", err,
		)

		response.InternalServerError(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"tenants":   dto.ToTenantResponses(result.Tenants),
		"total":     result.Total,
		"page":      result.Page,
		"page_size": result.PageSize,
	})
}

// Create creates a new organization and its first Organization Admin.
//
// @Summary Create tenant
// @Description Creates an organization and its first Organization Admin. Super Admin only.
// @Tags admin-tenants
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body createTenantRequest true "Organization and admin details"
// @Success 201 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 409 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /admin/tenants [post]
func (h *TenantHandler) Create(c *gin.Context) {
	if h.service == nil {
		response.InternalServerError(c)
		return
	}

	var req createTenantRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	actorID, err := authenticatedUserID(c)
	if err != nil {
		response.Unauthorized(
			c,
			"Valid authenticated user is required",
		)
		return
	}

	createdTenant, err := h.service.Create(
		c.Request.Context(),
		service.TenantCreateParams{
			ActorID:       actorID,
			Name:          req.Name,
			Slug:          req.Slug,
			ContactEmail:  req.ContactEmail,
			AdminFullName: req.AdminFullName,
			AdminEmail:    req.AdminEmail,
			AdminPassword: req.AdminPassword,
		},
	)

	if err != nil {
		// Return a conflict when the first admin email is already registered.
		if errors.Is(err, repository.ErrTenantAdminEmailExists) {
			response.WriteError(
				c,
				http.StatusConflict,
				"ADMIN_EMAIL_CONFLICT",
				"An account with this admin email already exists",
			)
			return
		}

		// Return a conflict for duplicate organization records.
		if ent.IsConstraintError(err) {
			response.WriteError(
				c,
				http.StatusConflict,
				"TENANT_CONFLICT",
				"A tenant with this slug already exists",
			)
			return
		}

		slog.Error(
			"creating tenant and first admin failed",
			"error", err,
			"actor_id", actorID,
		)

		response.InternalServerError(c)
		return
	}

	// Never include the admin password or password hash in this response.
	c.JSON(http.StatusCreated, gin.H{
		"message": "Organization and first admin created successfully",
		"tenant":  dto.ToTenantResponse(createdTenant),
	})
}

// UpdateStatus activates or deactivates a tenant.
//
// @Summary Update tenant status
// @Description Activates or deactivates an organization. Super Admin only.
// @Tags admin-tenants
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Tenant UUID"
// @Param request body updateTenantStatusRequest true "New tenant status"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 404 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /admin/tenants/{id}/status [patch]
func (h *TenantHandler) UpdateStatus(c *gin.Context) {
	if h.service == nil {
		response.InternalServerError(c)
		return
	}

	tenantID, err := uuid.Parse(c.Param("id"))
	if err != nil || tenantID == uuid.Nil {
		response.BadRequest(c, "Invalid tenant ID")
		return
	}

	var req updateTenantStatusRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	actorID, err := authenticatedUserID(c)
	if err != nil {
		response.Unauthorized(
			c,
			"Valid authenticated user is required",
		)
		return
	}

	updatedTenant, err := h.service.UpdateStatus(
		c.Request.Context(),
		repository.TenantStatusUpdateParams{
			ActorID:  actorID,
			TenantID: tenantID,
			Status:   req.Status,
		},
	)

	if err != nil {
		if errors.Is(err, repository.ErrTenantNotFound) {
			response.NotFound(c, "Tenant not found")
			return
		}

		if errors.Is(err, repository.ErrInvalidTenantStatus) {
			response.BadRequest(c, err.Error())
			return
		}

		slog.Error(
			"updating tenant status failed",
			"error", err,
			"tenant_id", tenantID,
			"actor_id", actorID,
		)

		response.InternalServerError(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Tenant status updated successfully",
		"tenant":  dto.ToTenantResponse(updatedTenant),
	})
}
