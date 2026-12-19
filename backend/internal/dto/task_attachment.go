package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
)

// TaskAttachmentResponse defines attachment data returned by the API.
// Internal storage paths are intentionally excluded.
type TaskAttachmentResponse struct {
	ID           uuid.UUID `json:"id"`
	TaskID       uuid.UUID `json:"task_id"`
	UploadedByID uuid.UUID `json:"uploaded_by_id"`
	FileName     string    `json:"file_name"`
	MimeType     string    `json:"mime_type"`
	SizeBytes    int64     `json:"size_bytes"`
	CreatedAt    time.Time `json:"created_at"`
}

// ToTaskAttachmentResponse converts an Ent TaskAttachment
// entity into an API response.
func ToTaskAttachmentResponse(
	attachment *ent.TaskAttachment,
) TaskAttachmentResponse {

	if attachment == nil {
		return TaskAttachmentResponse{}
	}

	return TaskAttachmentResponse{
		ID:           attachment.ID,
		TaskID:       attachment.TaskID,
		UploadedByID: attachment.UploadedByID,
		FileName:     attachment.FileName,
		MimeType:     attachment.MimeType,
		SizeBytes:    attachment.SizeBytes,
		CreatedAt:    attachment.CreatedAt,
	}
}

// ToTaskAttachmentResponses converts multiple Ent TaskAttachment
// entities into API responses.
func ToTaskAttachmentResponses(
	attachments []*ent.TaskAttachment,
) []TaskAttachmentResponse {

	responses := make(
		[]TaskAttachmentResponse,
		0,
		len(attachments),
	)

	for _, attachment := range attachments {
		if attachment == nil {
			continue
		}

		responses = append(
			responses,
			ToTaskAttachmentResponse(attachment),
		)
	}

	return responses
}
