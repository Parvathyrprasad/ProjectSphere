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

// Tenant returns role-specific dashboard statistics.
//
// Organization Admins receive organization-wide statistics.
// Project Managers receive statistics for their managed projects.
// Team Members receive statistics only for their assigned tasks.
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

	var stats any

	switch c.GetString("role") {
	case "ORG_ADMIN":
		stats, err = h.service.TenantDashboard(
			c.Request.Context(),
			tenantID,
		)

	case "PROJECT_MANAGER":
		managerID, identityErr := authenticatedUserID(c)
		if identityErr != nil {
			response.Unauthorized(
				c,
				"Invalid authenticated user identity",
			)
			return
		}

		stats, err = h.service.ProjectManagerDashboard(
			c.Request.Context(),
			tenantID,
			managerID,
		)

	case "TEAM_MEMBER":
		memberID, identityErr := authenticatedUserID(c)
		if identityErr != nil {
			response.Unauthorized(
				c,
				"Invalid authenticated user identity",
			)
			return
		}

		stats, err = h.service.TeamMemberDashboard(
			c.Request.Context(),
			tenantID,
			memberID,
		)

	default:
		response.Forbidden(
			c,
			"You do not have permission to access this dashboard",
		)
		return
	}

	if err != nil {
		slog.Error(
			"retrieving tenant dashboard failed",
			"error", err,
			"tenant_id", tenantID,
			"role", c.GetString("role"),
		)

		response.InternalServerError(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"dashboard": stats,
	})
}
