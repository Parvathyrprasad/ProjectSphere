package handler

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/projectsphere/backend/internal/dto"
	"github.com/projectsphere/backend/internal/repository"
	"github.com/projectsphere/backend/internal/response"
	"github.com/projectsphere/backend/internal/service"
)

// NotificationHandler handles notification HTTP requests.
type NotificationHandler struct {
	service *service.NotificationService
}

// NewNotificationHandler creates a new NotificationHandler.
func NewNotificationHandler(
	notificationService *service.NotificationService,
) *NotificationHandler {
	return &NotificationHandler{
		service: notificationService,
	}
}

// parseNotificationListParams parses notification filters and pagination.
func parseNotificationListParams(
	c *gin.Context,
) (repository.NotificationListParams, error) {

	params := repository.NotificationListParams{
		Page:     1,
		PageSize: 10,
	}

	if value := c.Query("is_read"); value != "" {
		isRead, err := strconv.ParseBool(value)
		if err != nil {
			return params, errors.New(
				"is_read must be true or false",
			)
		}
		params.IsRead = &isRead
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

// List retrieves notifications belonging to the authenticated user.
//
// @Summary List notifications
// @Description Returns notifications belonging to the authenticated user.
// @Tags notifications
// @Security BearerAuth
// @Produce json
// @Param is_read query bool false "Filter by read status"
// @Param page query int false "Page number"
// @Param page_size query int false "Number of records per page"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /notifications [get]
func (h *NotificationHandler) List(c *gin.Context) {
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

	userID, err := authenticatedUserID(c)
	if err != nil {
		response.Unauthorized(
			c,
			"Valid authenticated user is required",
		)
		return
	}

	params, err := parseNotificationListParams(c)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	result, err := h.service.List(
		c.Request.Context(),
		tenantID,
		userID,
		params,
	)
	if err != nil {
		slog.Error(
			"listing notifications failed",
			"error", err,
			"tenant_id", tenantID,
			"user_id", userID,
		)

		response.InternalServerError(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"notifications": dto.ToNotificationResponses(
			result.Notifications,
		),
		"total":     result.Total,
		"page":      result.Page,
		"page_size": result.PageSize,
	})
}

// UnreadCount returns the authenticated user's unread notification count.
//
// @Summary Get unread notification count
// @Description Returns the unread notification count for the authenticated user.
// @Tags notifications
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]int
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /notifications/unread-count [get]
func (h *NotificationHandler) UnreadCount(c *gin.Context) {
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

	userID, err := authenticatedUserID(c)
	if err != nil {
		response.Unauthorized(
			c,
			"Valid authenticated user is required",
		)
		return
	}

	count, err := h.service.UnreadCount(
		c.Request.Context(),
		tenantID,
		userID,
	)
	if err != nil {
		slog.Error(
			"counting unread notifications failed",
			"error", err,
			"tenant_id", tenantID,
			"user_id", userID,
		)

		response.InternalServerError(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"unread_count": count,
	})
}

// MarkRead marks one notification as read.
//
// @Summary Mark notification as read
// @Description Marks a notification as read if it belongs to the authenticated user.
// @Tags notifications
// @Security BearerAuth
// @Produce json
// @Param id path string true "Notification UUID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} response.ErrorEnvelope
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 404 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /notifications/{id}/read [patch]
func (h *NotificationHandler) MarkRead(c *gin.Context) {
	if h.service == nil {
		response.InternalServerError(c)
		return
	}

	notificationID, err := uuid.Parse(c.Param("id"))
	if err != nil || notificationID == uuid.Nil {
		response.BadRequest(c, "Invalid notification ID")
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

	userID, err := authenticatedUserID(c)
	if err != nil {
		response.Unauthorized(
			c,
			"Valid authenticated user is required",
		)
		return
	}

	err = h.service.MarkRead(
		c.Request.Context(),
		tenantID,
		userID,
		notificationID,
	)
	if err != nil {
		if errors.Is(err, repository.ErrNotificationNotFound) {
			response.NotFound(c, "Notification not found")
			return
		}

		slog.Error(
			"marking notification as read failed",
			"error", err,
			"notification_id", notificationID,
			"user_id", userID,
		)

		response.InternalServerError(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Notification marked as read",
	})
}

// MarkAllRead marks all unread notifications as read.
//
// @Summary Mark all notifications as read
// @Description Marks all unread notifications belonging to the authenticated user as read.
// @Tags notifications
// @Security BearerAuth
// @Produce json
// @Success 200 {object} map[string]interface{}
// @Failure 401 {object} response.ErrorEnvelope
// @Failure 403 {object} response.ErrorEnvelope
// @Failure 500 {object} response.ErrorEnvelope
// @Router /notifications/read-all [patch]
func (h *NotificationHandler) MarkAllRead(c *gin.Context) {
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

	userID, err := authenticatedUserID(c)
	if err != nil {
		response.Unauthorized(
			c,
			"Valid authenticated user is required",
		)
		return
	}

	updatedCount, err := h.service.MarkAllRead(
		c.Request.Context(),
		tenantID,
		userID,
	)
	if err != nil {
		slog.Error(
			"marking all notifications as read failed",
			"error", err,
			"tenant_id", tenantID,
			"user_id", userID,
		)

		response.InternalServerError(c)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":       "Notifications marked as read",
		"updated_count": updatedCount,
	})
}
