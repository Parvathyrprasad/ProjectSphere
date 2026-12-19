package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
)

// TaskResponse defines the task data returned by the API.
// Internal database details are intentionally excluded.
type TaskResponse struct {
	ID          uuid.UUID  `json:"id"`
	ProjectID   uuid.UUID  `json:"project_id"`
	AssigneeID  *uuid.UUID `json:"assignee_id"`
	CreatedByID uuid.UUID  `json:"created_by_id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Priority    string     `json:"priority"`
	DueDate     *time.Time `json:"due_date"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// ToTaskResponse converts an Ent Task entity into an API response.
func ToTaskResponse(task *ent.Task) TaskResponse {
	if task == nil {
		return TaskResponse{}
	}

	return TaskResponse{
		ID:          task.ID,
		ProjectID:   task.ProjectID,
		AssigneeID:  task.AssigneeID,
		CreatedByID: task.CreatedByID,
		Title:       task.Title,
		Description: task.Description,
		Status:      string(task.Status),
		Priority:    string(task.Priority),
		DueDate:     task.DueDate,
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}
}

// ToTaskResponses converts multiple Ent Task entities into API responses.
func ToTaskResponses(tasks []*ent.Task) []TaskResponse {
	responses := make([]TaskResponse, 0, len(tasks))

	for _, task := range tasks {
		if task == nil {
			continue
		}

		responses = append(
			responses,
			ToTaskResponse(task),
		)
	}

	return responses
}
