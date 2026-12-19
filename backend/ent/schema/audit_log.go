package schema

import (
	"github.com/google/uuid"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type AuditLog struct {
	ent.Schema
}

func (AuditLog) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

func (AuditLog) Fields() []ent.Field {
	return []ent.Field{
		// Nullable because platform-level actions
		// do not belong to a particular tenant.
		field.UUID("tenant_id", uuid.UUID{}).
			Optional().
			Nillable(),

		// User who performed the action.
		field.UUID("actor_id", uuid.UUID{}),

		field.String("action").
			NotEmpty(),

		field.String("entity_type").
			NotEmpty(),

		field.String("entity_id").
			NotEmpty(),

		// Additional information stored as JSON.
		field.JSON("metadata", map[string]interface{}{}).
			Optional(),
	}
}

func (AuditLog) Edges() []ent.Edge {
	return []ent.Edge{
		// Optional relationship to an organization.
		edge.From("tenant", Tenant.Type).
			Ref("audit_logs").
			Field("tenant_id").
			Unique(),

		// Every audit record has an actor.
		edge.From("actor", User.Type).
			Ref("audit_logs").
			Field("actor_id").
			Unique().
			Required(),
	}
}

func (AuditLog) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "created_at"),
		index.Fields("tenant_id", "entity_type"),
		index.Fields("actor_id"),
	}
}