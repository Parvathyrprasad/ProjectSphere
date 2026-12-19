package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
)

// TaskCommentResponse defines the comment data returned by the API.
type TaskCommentResponse struct {
	ID        uuid.UUID `json:"id"`
	TaskID    uuid.UUID `json:"task_id"`
	AuthorID  uuid.UUID `json:"author_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

// ToTaskCommentResponse converts an Ent TaskComment entity
// into an API response.
func ToTaskCommentResponse(
	comment *ent.TaskComment,
) TaskCommentResponse {

	if comment == nil {
		return TaskCommentResponse{}
	}

	return TaskCommentResponse{
		ID:        comment.ID,
		TaskID:    comment.TaskID,
		AuthorID:  comment.AuthorID,
		Body:      comment.Body,
		CreatedAt: comment.CreatedAt,
	}
}

// ToTaskCommentResponses converts multiple Ent TaskComment
// entities into API responses.
func ToTaskCommentResponses(
	comments []*ent.TaskComment,
) []TaskCommentResponse {

	responses := make(
		[]TaskCommentResponse,
		0,
		len(comments),
	)

	for _, comment := range comments {
		if comment == nil {
			continue
		}

		responses = append(
			responses,
			ToTaskCommentResponse(comment),
		)
	}

	return responses
}
