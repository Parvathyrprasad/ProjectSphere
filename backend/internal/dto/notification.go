package dto

import (
	"time"

	"github.com/projectsphere/backend/ent"
)

// NotificationResponse represents a notification returned by the API.
type NotificationResponse struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	UserID    string    `json:"user_id"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	IsRead    bool      `json:"is_read"`
	CreatedAt time.Time `json:"created_at"`
}

// ToNotificationResponse converts an Ent notification into an API response.
func ToNotificationResponse(
	n *ent.Notification,
) NotificationResponse {
	return NotificationResponse{
		ID:        n.ID.String(),
		TenantID:  n.TenantID.String(),
		UserID:    n.UserID.String(),
		Title:     n.Title,
		Message:   n.Message,
		IsRead:    n.IsRead,
		CreatedAt: n.CreatedAt,
	}
}

// ToNotificationResponses converts multiple notifications into API responses.
func ToNotificationResponses(
	notifications []*ent.Notification,
) []NotificationResponse {
	responses := make([]NotificationResponse, 0, len(notifications))

	for _, n := range notifications {
		responses = append(
			responses,
			ToNotificationResponse(n),
		)
	}

	return responses
}
