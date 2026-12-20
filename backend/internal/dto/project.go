
package dto

import (
	"time"

	"github.com/projectsphere/backend/ent"
)

// ProjectResponse represents a project returned by the API.
type ProjectResponse struct {
	ID          string     `json:"id"`
	TenantID    string     `json:"tenant_id"`
	ManagerID   string     `json:"manager_id"`
	ManagerName string     `json:"manager_name"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	StartDate   *time.Time `json:"start_date,omitempty"`
	EndDate     *time.Time `json:"end_date,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// ToProjectResponse converts an Ent project into an API response.
func ToProjectResponse(p *ent.Project) ProjectResponse {
	if p == nil {
		return ProjectResponse{}
	}

	managerName := ""

	// Manager details must be eager-loaded using WithManager().
	if p.Edges.Manager != nil {
		managerName = p.Edges.Manager.FullName
	}

	return ProjectResponse{
		ID:          p.ID.String(),
		TenantID:    p.TenantID.String(),
		ManagerID:   p.ManagerID.String(),
		ManagerName: managerName,
		Name:        p.Name,
		Description: p.Description,
		Status:      string(p.Status),
		Priority:    string(p.Priority),
		StartDate:   p.StartDate,
		EndDate:     p.EndDate,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
}
