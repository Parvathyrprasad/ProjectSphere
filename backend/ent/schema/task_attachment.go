package schema

import (
	"github.com/google/uuid"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type TaskAttachment struct {
	ent.Schema
}

func (TaskAttachment) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

func (TaskAttachment) Fields() []ent.Field {
	return []ent.Field{
		// Organization that owns this attachment.
		field.UUID("tenant_id", uuid.UUID{}),

		// Task associated with this attachment.
		field.UUID("task_id", uuid.UUID{}),

		// User who uploaded the file.
		field.UUID("uploaded_by_id", uuid.UUID{}),

		field.String("file_name").
			NotEmpty(),

		field.String("storage_path").
			NotEmpty(),

		field.String("mime_type").
			NotEmpty(),

		field.Int64("size_bytes").
			Positive(),
	}
}

func (TaskAttachment) Edges() []ent.Edge {
	return []ent.Edge{
		// Every attachment belongs to one tenant.
		edge.From("tenant", Tenant.Type).
			Ref("task_attachments").
			Field("tenant_id").
			Unique().
			Required(),

		// Every attachment belongs to one task.
		edge.From("task", Task.Type).
			Ref("attachments").
			Field("task_id").
			Unique().
			Required(),

		// Every attachment has one uploader.
		edge.From("uploader", User.Type).
			Ref("attachments").
			Field("uploaded_by_id").
			Unique().
			Required(),
	}
}

func (TaskAttachment) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "task_id"),
		index.Fields("tenant_id", "uploaded_by_id"),
	}
}