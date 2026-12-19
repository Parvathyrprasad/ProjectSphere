package schema

import (
	"github.com/google/uuid"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type Project struct {
	ent.Schema
}

func (Project) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
		UpdatedMixin{},
	}
}

func (Project) Fields() []ent.Field {
	return []ent.Field{
		// Every project must belong to an organization.
		field.UUID("tenant_id", uuid.UUID{}),

		// Every project must have a project manager.
		field.UUID("manager_id", uuid.UUID{}),

		field.String("name").
			NotEmpty(),

		// Optional project description.
		field.Text("description").
			Optional(),

		field.Enum("status").
			Values(
				"PLANNED",
				"ACTIVE",
				"COMPLETED",
				"ON_HOLD",
			).
			Default("PLANNED"),

		field.Enum("priority").
			Values(
				"LOW",
				"MEDIUM",
				"HIGH",
			).
			Default("MEDIUM"),

		field.Time("start_date").
			Optional().
			Nillable(),

		field.Time("end_date").
			Optional().
			Nillable(),
	}
}

func (Project) Edges() []ent.Edge {
	return []ent.Edge{
		// Every project belongs to one tenant.
		edge.From("tenant", Tenant.Type).
			Ref("projects").
			Field("tenant_id").
			Unique().
			Required(),

		// Every project has one manager.
		edge.From("manager", User.Type).
			Ref("managed_projects").
			Field("manager_id").
			Unique().
			Required(),

		// A project can have multiple members.
		edge.To("members", ProjectMember.Type),

		// A project can contain multiple tasks.
		edge.To("tasks", Task.Type),
	}
}

func (Project) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "status"),
		index.Fields("tenant_id", "priority"),
		index.Fields("tenant_id", "manager_id"),
	}
}
