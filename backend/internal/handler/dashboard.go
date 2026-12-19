package handler

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/projectsphere/backend/internal/response"
	"github.com/projectsphere/backend/internal/service"
)

// DashboardHandler handles dashboard HTTP requests.
type DashboardHandler struct {
	service *service.DashboardService
}

// NewDashboardHandler creates a new DashboardHandler.
func NewDashboardHandler(
	dashboardService *service.DashboardService,
) *DashboardHandler {
	return &DashboardHandler{
		service: dashboardService,
	}
}

// SuperAdmin returns platform-wide dashboard statistics.
//
// @Summary Super Admin dashboard
// @Description Returns platform-wide tenant, user, project and task statistics.
// @Tags admin-dashboard
// @Security BearerAuth
// @Produce json
// @Success 200 {object} repository.SuperAdminDashboardStats
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /admin/dashboard [get]
func (h *DashboardHandler) SuperAdmin(c *gin.Context) {
	if h.service == nil {
		response.InternalServerError(c)
		return
	}

	stats, err := h.service.SuperAdminDashboard(
		c.Request.Context(),
	)
	if err != nil {
		slog.Error(
			"retrieving Super Admin dashboard failed",
			"error", err,
		)

		response.InternalServerError(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"dashboard": stats,
	})
}

// Tenant returns dashboard statistics for the authenticated organization.
//
// @Summary Tenant dashboard
// @Description Returns users, projects, task statuses and overdue task statistics for the authenticated organization.
// @Tags dashboard
// @Security BearerAuth
// @Produce json
// @Success 200 {object} repository.TenantDashboardStats
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /dashboard [get]
func (h *DashboardHandler) Tenant(c *gin.Context) {
	if h.service == nil {
		response.InternalServerError(c)
		return
	}

	tenantID, err := tenantIDFromContext(c)
	if err != nil {
		response.Forbidden(
			c,
			"Verified tenant context is required",
		)
		return
	}

	stats, err := h.service.TenantDashboard(
		c.Request.Context(),
		tenantID,
	)
	if err != nil {
		slog.Error(
			"retrieving tenant dashboard failed",
			"error", err,
			"tenant_id", tenantID,
		)

		response.InternalServerError(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"dashboard": stats,
	})
}
