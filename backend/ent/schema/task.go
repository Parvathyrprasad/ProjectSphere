package schema

import (
	"github.com/google/uuid"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type Task struct {
	ent.Schema
}

func (Task) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
		UpdatedMixin{},
	}
}

func (Task) Fields() []ent.Field {
	return []ent.Field{
		// Organization that owns this task.
		field.UUID("tenant_id", uuid.UUID{}),

		// Project to which this task belongs.
		field.UUID("project_id", uuid.UUID{}),

		// Employee assigned to this task (optional).
		field.UUID("assignee_id", uuid.UUID{}).
			Optional().
			Nillable(),

		// User who created this task.
		field.UUID("created_by_id", uuid.UUID{}),

		field.String("title").
			NotEmpty(),

		// Optional task description.
		field.Text("description").
			Optional(),

		// Current task progress.
		field.Enum("status").
			Values(
				"TODO",
				"IN_PROGRESS",
				"REVIEW",
				"DONE",
			).
			Default("TODO"),

		// Task importance.
		field.Enum("priority").
			Values(
				"LOW",
				"MEDIUM",
				"HIGH",
			).
			Default("MEDIUM"),

		field.Time("due_date").
			Optional().
			Nillable(),
	}
}

func (Task) Edges() []ent.Edge {
	return []ent.Edge{
		// Every task belongs to one tenant.
		edge.From("tenant", Tenant.Type).
			Ref("tasks").
			Field("tenant_id").
			Unique().
			Required(),

		// Every task belongs to one project.
		edge.From("project", Project.Type).
			Ref("tasks").
			Field("project_id").
			Unique().
			Required(),

		// A task can have one optional assignee.
		edge.From("assignee", User.Type).
			Ref("assigned_tasks").
			Field("assignee_id").
			Unique(),

		// Every task has one creator.
		edge.From("creator", User.Type).
			Ref("created_tasks").
			Field("created_by_id").
			Unique().
			Required(),

		// A task can have multiple comments.
		edge.To("comments", TaskComment.Type),

		// A task can have multiple attachments.
		edge.To("attachments", TaskAttachment.Type),
	}
}

func (Task) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "project_id"),
		index.Fields("tenant_id", "status"),
		index.Fields("tenant_id", "assignee_id"),
		index.Fields("tenant_id", "due_date"),
	}
}
