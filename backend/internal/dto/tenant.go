package dto

import (
	"time"

	"github.com/projectsphere/backend/ent"
)

// TenantResponse represents a tenant returned by the API.
type TenantResponse struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Slug         string    `json:"slug"`
	ContactEmail string    `json:"contact_email"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ToTenantResponse converts an Ent tenant into an API response.
func ToTenantResponse(t *ent.Tenant) TenantResponse {
	return TenantResponse{
		ID:           t.ID.String(),
		Name:         t.Name,
		Slug:         t.Slug,
		ContactEmail: t.ContactEmail,
		Status:       string(t.Status),
		CreatedAt:    t.CreatedAt,
		UpdatedAt:    t.UpdatedAt,
	}
}

// ToTenantResponses converts multiple Ent tenants into API responses.
func ToTenantResponses(tenants []*ent.Tenant) []TenantResponse {
	responses := make([]TenantResponse, 0, len(tenants))

	for _, t := range tenants {
		responses = append(responses, ToTenantResponse(t))
	}

	return responses
}
