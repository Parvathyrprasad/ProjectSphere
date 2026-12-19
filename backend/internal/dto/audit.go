package dto

import (
	"time"

	"github.com/projectsphere/backend/ent"
)

// AuditLogResponse represents an audit log returned by the API.
type AuditLogResponse struct {
	ID         string                 `json:"id"`
	TenantID   *string                `json:"tenant_id"`
	ActorID    string                 `json:"actor_id"`
	Action     string                 `json:"action"`
	EntityType string                 `json:"entity_type"`
	EntityID   string                 `json:"entity_id"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt  time.Time              `json:"created_at"`
}

// ToAuditLogResponse converts an Ent audit log into an API response.
func ToAuditLogResponse(log *ent.AuditLog) AuditLogResponse {
	var tenantID *string

	if log.TenantID != nil {
		id := log.TenantID.String()
		tenantID = &id
	}

	return AuditLogResponse{
		ID:         log.ID.String(),
		TenantID:   tenantID,
		ActorID:    log.ActorID.String(),
		Action:     log.Action,
		EntityType: log.EntityType,
		EntityID:   log.EntityID,
		Metadata:   log.Metadata,
		CreatedAt:  log.CreatedAt,
	}
}

// ToAuditLogResponses converts multiple Ent audit logs into API responses.
func ToAuditLogResponses(logs []*ent.AuditLog) []AuditLogResponse {
	responses := make([]AuditLogResponse, 0, len(logs))

	for _, log := range logs {
		responses = append(responses, ToAuditLogResponse(log))
	}

	return responses
}
