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

	"github.com/projectsphere/backend/internal/dto"
	"github.com/projectsphere/backend/internal/repository"
	"github.com/projectsphere/backend/internal/response"
	"github.com/projectsphere/backend/internal/service"
)

// AuditHandler handles audit log HTTP requests.
type AuditHandler struct {
	service *service.AuditService
}

// NewAuditHandler creates a new AuditHandler.
func NewAuditHandler(auditService *service.AuditService) *AuditHandler {
	return &AuditHandler{
		service: auditService,
	}
}

// parseAuditListParams parses audit log filters and pagination.
func parseAuditListParams(
	c *gin.Context,
) (repository.AuditListParams, error) {
	params := repository.AuditListParams{
		Page:     1,
		PageSize: 10,
	}

	if value := c.Query("actor_id"); value != "" {
		actorID, err := uuid.Parse(value)
		if err != nil || actorID == uuid.Nil {
			return params, errors.New("actor_id must be a valid UUID")
		}
		params.ActorID = &actorID
	}

	params.Action = strings.TrimSpace(c.Query("action"))
	params.EntityType = strings.TrimSpace(c.Query("entity_type"))
	params.EntityID = strings.TrimSpace(c.Query("entity_id"))

	if value := c.Query("from"); value != "" {
		from, err := parseAuditTime(value)
		if err != nil {
			return params, errors.New(
				"from must be a valid date in YYYY-MM-DD or RFC3339 format",
			)
		}
		params.From = &from
	}

	if value := c.Query("to"); value != "" {
		to, err := parseAuditTime(value)
		if err != nil {
			return params, errors.New(
				"to must be a valid date in YYYY-MM-DD or RFC3339 format",
			)
		}
		params.To = &to
	}

	if params.From != nil && params.To != nil &&
		params.From.After(*params.To) {
		return params, errors.New("from date cannot be after to date")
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
		if err != nil || pageSize < 1 || pageSize > 100 {
			return params, errors.New(
				"page_size must be between 1 and 100",
			)
		}
		params.PageSize = pageSize
	}

	return params, nil
}

// parseAuditTime accepts YYYY-MM-DD or RFC3339 timestamps.
func parseAuditTime(value string) (time.Time, error) {
	parsed, err := time.Parse(time.RFC3339, value)
	if err == nil {
		return parsed, nil
	}

	return time.Parse("2006-01-02", value)
}

// ListTenant retrieves audit logs belonging to the authenticated tenant.
//
// @Summary List tenant audit logs
// @Description Returns audit logs belonging to the authenticated tenant.
// @Tags audit-logs
// @Security BearerAuth
// @Produce json
// @Param actor_id query string false "Filter by actor UUID"
// @Param action query string false "Filter by action"
// @Param entity_type query string false "Filter by entity type"
// @Param entity_id query string false "Filter by entity ID"
// @Param from query string false "Start date (YYYY-MM-DD or RFC3339)"
// @Param to query string false "End date (YYYY-MM-DD or RFC3339)"
// @Param page query int false "Page number"
// @Param page_size query int false "Number of records per page (maximum 100)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /audit-logs [get]
func (h *AuditHandler) ListTenant(c *gin.Context) {
	if h.service == nil {
		response.InternalServerError(c)
		return
	}

	tenantID, err := tenantIDFromContext(c)
	if err != nil {
		response.Forbidden(c, "Verified tenant context is required")
		return
	}

	params, err := parseAuditListParams(c)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	result, err := h.service.ListTenant(
		c.Request.Context(),
		tenantID,
		params,
	)
	if err != nil {
		slog.Error(
			"listing tenant audit logs failed",
			"error", err,
			"tenant_id", tenantID,
		)
		response.InternalServerError(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"audit_logs": dto.ToAuditLogResponses(result.AuditLogs),
		"total":      result.Total,
		"page":       result.Page,
		"page_size":  result.PageSize,
	})
}

// ListAll retrieves audit logs across all tenants and platform operations.
//
// @Summary List all audit logs
// @Description Returns audit logs across all tenants and platform operations. Super Admin only.
// @Tags admin
// @Security BearerAuth
// @Produce json
// @Param actor_id query string false "Filter by actor UUID"
// @Param action query string false "Filter by action"
// @Param entity_type query string false "Filter by entity type"
// @Param entity_id query string false "Filter by entity ID"
// @Param from query string false "Start date (YYYY-MM-DD or RFC3339)"
// @Param to query string false "End date (YYYY-MM-DD or RFC3339)"
// @Param page query int false "Page number"
// @Param page_size query int false "Number of records per page (maximum 100)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /admin/audit-logs [get]
func (h *AuditHandler) ListAll(c *gin.Context) {
	if h.service == nil {
		response.InternalServerError(c)
		return
	}

	params, err := parseAuditListParams(c)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	result, err := h.service.ListAll(
		c.Request.Context(),
		params,
	)
	if err != nil {
		slog.Error(
			"listing all audit logs failed",
			"error", err,
		)
		response.InternalServerError(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"audit_logs": dto.ToAuditLogResponses(result.AuditLogs),
		"total":      result.Total,
		"page":       result.Page,
		"page_size":  result.PageSize,
	})
}
