package schema

import (
	"time"

	"github.com/google/uuid"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type ProjectMember struct {
	ent.Schema
}

// The existing database table has no updated_at column.
func (ProjectMember) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

func (ProjectMember) Fields() []ent.Field {
	return []ent.Field{
		// Organization that owns this membership.
		field.UUID("tenant_id", uuid.UUID{}),

		// Project the user belongs to.
		field.UUID("project_id", uuid.UUID{}),

		// User who is a member of the project.
		field.UUID("user_id", uuid.UUID{}),

		// Role of the user within the project.
		field.String("role_in_project").
			Default("MEMBER"),

		// Date when the user joined the project.
		field.Time("joined_at").
			Default(time.Now).
			Immutable(),
	}
}

func (ProjectMember) Edges() []ent.Edge {
	return []ent.Edge{
		// Every membership belongs to one tenant.
		edge.From("tenant", Tenant.Type).
			Ref("project_members").
			Field("tenant_id").
			Unique().
			Required(),

		// Every membership belongs to one project.
		edge.From("project", Project.Type).
			Ref("members").
			Field("project_id").
			Unique().
			Required(),

		// Every membership belongs to one user.
		edge.From("user", User.Type).
			Ref("memberships").
			Field("user_id").
			Unique().
			Required(),
	}
}

func (ProjectMember) Indexes() []ent.Index {
	return []ent.Index{
		// Prevent duplicate membership within a tenant.
		index.Fields(
			"tenant_id",
			"project_id",
			"user_id",
		).Unique(),
	}
}
