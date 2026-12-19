package schema

import (
	"github.com/google/uuid"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type TaskComment struct {
	ent.Schema
}

func (TaskComment) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

func (TaskComment) Fields() []ent.Field {
	return []ent.Field{
		// Organization that owns this comment.
		field.UUID("tenant_id", uuid.UUID{}),

		// Task to which this comment belongs.
		field.UUID("task_id", uuid.UUID{}),

		// User who wrote this comment.
		field.UUID("author_id", uuid.UUID{}),

		field.String("body").
			NotEmpty(),
	}
}

func (TaskComment) Edges() []ent.Edge {
	return []ent.Edge{
		// Every comment belongs to one tenant.
		edge.From("tenant", Tenant.Type).
			Ref("task_comments").
			Field("tenant_id").
			Unique().
			Required(),

		// Every comment belongs to one task.
		edge.From("task", Task.Type).
			Ref("comments").
			Field("task_id").
			Unique().
			Required(),

		// Every comment has one author.
		edge.From("author", User.Type).
			Ref("comments").
			Field("author_id").
			Unique().
			Required(),
	}
}

func (TaskComment) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "task_id"),
		index.Fields("tenant_id", "author_id"),
		index.Fields("tenant_id", "created_at"),
	}
}