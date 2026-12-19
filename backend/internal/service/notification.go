package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/internal/repository"
)

// NotificationService handles notification business logic.
type NotificationService struct {
	repository *repository.NotificationRepository
}

// NotificationListResult represents a paginated notification response.
type NotificationListResult struct {
	Notifications []*ent.Notification `json:"notifications"`
	Total         int                 `json:"total"`
	Page          int                 `json:"page"`
	PageSize      int                 `json:"page_size"`
}

// NewNotificationService creates a NotificationService.
func NewNotificationService(
	notificationRepository *repository.NotificationRepository,
) *NotificationService {
	return &NotificationService{
		repository: notificationRepository,
	}
}

// List retrieves notifications belonging to the authenticated user.
func (s *NotificationService) List(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
	params repository.NotificationListParams,
) (*NotificationListResult, error) {

	if s.repository == nil {
		return nil, fmt.Errorf(
			"notification repository is not configured",
		)
	}

	if tenantID == uuid.Nil || userID == uuid.Nil {
		return nil, fmt.Errorf(
			"valid tenant and user IDs are required",
		)
	}

	// Apply pagination defaults.
	if params.Page < 1 {
		params.Page = 1
	}

	if params.PageSize < 1 {
		params.PageSize = 10
	}

	if params.PageSize > 100 {
		params.PageSize = 100
	}

	notifications, total, err := s.repository.List(
		ctx,
		tenantID,
		userID,
		params,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"listing notifications: %w",
			err,
		)
	}

	return &NotificationListResult{
		Notifications: notifications,
		Total:         total,
		Page:          params.Page,
		PageSize:      params.PageSize,
	}, nil
}

// UnreadCount retrieves the authenticated user's unread notification count.
func (s *NotificationService) UnreadCount(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
) (int, error) {

	if s.repository == nil {
		return 0, fmt.Errorf(
			"notification repository is not configured",
		)
	}

	if tenantID == uuid.Nil || userID == uuid.Nil {
		return 0, fmt.Errorf(
			"valid tenant and user IDs are required",
		)
	}

	count, err := s.repository.UnreadCount(
		ctx,
		tenantID,
		userID,
	)
	if err != nil {
		return 0, fmt.Errorf(
			"getting unread notification count: %w",
			err,
		)
	}

	return count, nil
}

// MarkRead marks one notification as read.
func (s *NotificationService) MarkRead(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
	notificationID uuid.UUID,
) error {

	if s.repository == nil {
		return fmt.Errorf(
			"notification repository is not configured",
		)
	}

	if tenantID == uuid.Nil ||
		userID == uuid.Nil ||
		notificationID == uuid.Nil {
		return fmt.Errorf(
			"valid tenant, user and notification IDs are required",
		)
	}

	if err := s.repository.MarkRead(
		ctx,
		tenantID,
		userID,
		notificationID,
	); err != nil {
		return fmt.Errorf(
			"marking notification as read: %w",
			err,
		)
	}

	return nil
}

// MarkAllRead marks all unread notifications as read.
func (s *NotificationService) MarkAllRead(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
) (int, error) {

	if s.repository == nil {
		return 0, fmt.Errorf(
			"notification repository is not configured",
		)
	}

	if tenantID == uuid.Nil || userID == uuid.Nil {
		return 0, fmt.Errorf(
			"valid tenant and user IDs are required",
		)
	}

	updatedCount, err := s.repository.MarkAllRead(
		ctx,
		tenantID,
		userID,
	)
	if err != nil {
		return 0, fmt.Errorf(
			"marking all notifications as read: %w",
			err,
		)
	}

	return updatedCount, nil
}
