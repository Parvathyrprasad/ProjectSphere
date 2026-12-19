package repository

import (
	"context"
	"errors"
	"fmt"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/ent/notification"
	"github.com/projectsphere/backend/ent/predicate"
)

var ErrNotificationNotFound = errors.New("notification not found")

// NotificationRepository handles notification database operations.
type NotificationRepository struct {
	client *ent.Client
}

// NotificationListParams contains notification listing filters and pagination.
type NotificationListParams struct {
	IsRead   *bool
	Page     int
	PageSize int
}

// NewNotificationRepository creates a NotificationRepository.
func NewNotificationRepository(client *ent.Client) *NotificationRepository {
	return &NotificationRepository{
		client: client,
	}
}

// List retrieves notifications belonging to one authenticated user
// inside the specified tenant.
func (r *NotificationRepository) List(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
	params NotificationListParams,
) ([]*ent.Notification, int, error) {

	if r.client == nil {
		return nil, 0, fmt.Errorf(
			"notification repository has no database client",
		)
	}

	if tenantID == uuid.Nil || userID == uuid.Nil {
		return nil, 0, fmt.Errorf(
			"valid tenant and user IDs are required",
		)
	}

	// Apply default pagination.
	if params.Page < 1 {
		params.Page = 1
	}

	if params.PageSize < 1 {
		params.PageSize = 10
	}

	if params.PageSize > 100 {
		params.PageSize = 100
	}

	// Both conditions are mandatory for tenant and user isolation.
	conditions := []predicate.Notification{
		notification.TenantIDEQ(tenantID),
		notification.UserIDEQ(userID),
	}

	// Apply optional read/unread filtering.
	if params.IsRead != nil {
		conditions = append(
			conditions,
			notification.IsReadEQ(*params.IsRead),
		)
	}

	// Count matching notifications.
	total, err := r.client.Notification.Query().
		Where(conditions...).
		Count(ctx)

	if err != nil {
		return nil, 0, fmt.Errorf(
			"counting user notifications: %w",
			err,
		)
	}

	offset := (params.Page - 1) * params.PageSize

	// Retrieve notifications newest first.
	notifications, err := r.client.Notification.Query().
		Where(conditions...).
		Order(notification.ByCreatedAt(sql.OrderDesc())).
		Limit(params.PageSize).
		Offset(offset).
		All(ctx)

	if err != nil {
		return nil, 0, fmt.Errorf(
			"listing user notifications: %w",
			err,
		)
	}

	return notifications, total, nil
}

// UnreadCount returns the number of unread notifications
// belonging to the specified user and tenant.
func (r *NotificationRepository) UnreadCount(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
) (int, error) {

	if r.client == nil {
		return 0, fmt.Errorf(
			"notification repository has no database client",
		)
	}

	if tenantID == uuid.Nil || userID == uuid.Nil {
		return 0, fmt.Errorf(
			"valid tenant and user IDs are required",
		)
	}

	count, err := r.client.Notification.Query().
		Where(
			notification.TenantIDEQ(tenantID),
			notification.UserIDEQ(userID),
			notification.IsReadEQ(false),
		).
		Count(ctx)

	if err != nil {
		return 0, fmt.Errorf(
			"counting unread notifications: %w",
			err,
		)
	}

	return count, nil
}

// MarkRead marks one notification as read.
// The notification must belong to the specified tenant and user.
func (r *NotificationRepository) MarkRead(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
	notificationID uuid.UUID,
) error {

	if r.client == nil {
		return fmt.Errorf(
			"notification repository has no database client",
		)
	}

	if tenantID == uuid.Nil ||
		userID == uuid.Nil ||
		notificationID == uuid.Nil {
		return fmt.Errorf(
			"valid tenant, user and notification IDs are required",
		)
	}

	// Update only the notification owned by this tenant and user.
	affected, err := r.client.Notification.Update().
		Where(
			notification.ID(notificationID),
			notification.TenantIDEQ(tenantID),
			notification.UserIDEQ(userID),
		).
		SetIsRead(true).
		Save(ctx)

	if err != nil {
		return fmt.Errorf(
			"marking notification as read: %w",
			err,
		)
	}

	if affected == 0 {
		return ErrNotificationNotFound
	}

	return nil
}

// MarkAllRead marks all unread notifications belonging to
// the specified tenant and user as read.
func (r *NotificationRepository) MarkAllRead(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
) (int, error) {

	if r.client == nil {
		return 0, fmt.Errorf(
			"notification repository has no database client",
		)
	}

	if tenantID == uuid.Nil || userID == uuid.Nil {
		return 0, fmt.Errorf(
			"valid tenant and user IDs are required",
		)
	}

	// Only unread notifications owned by this user are updated.
	affected, err := r.client.Notification.Update().
		Where(
			notification.TenantIDEQ(tenantID),
			notification.UserIDEQ(userID),
			notification.IsReadEQ(false),
		).
		SetIsRead(true).
		Save(ctx)

	if err != nil {
		return 0, fmt.Errorf(
			"marking all notifications as read: %w",
			err,
		)
	}

	return affected, nil
}
