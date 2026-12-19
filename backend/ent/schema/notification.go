package schema

import (
	"github.com/google/uuid"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type Notification struct {
	ent.Schema
}

func (Notification) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
	}
}

func (Notification) Fields() []ent.Field {
	return []ent.Field{
		// Organization that owns this notification.
		field.UUID("tenant_id", uuid.UUID{}),

		// User who receives this notification.
		field.UUID("user_id", uuid.UUID{}),

		field.String("title").
			NotEmpty(),

		field.String("message").
			NotEmpty(),

		field.Bool("is_read").
			Default(false),
	}
}

func (Notification) Edges() []ent.Edge {
	return []ent.Edge{
		// Every notification belongs to one tenant.
		edge.From("tenant", Tenant.Type).
			Ref("notifications").
			Field("tenant_id").
			Unique().
			Required(),

		// Every notification belongs to one user.
		edge.From("user", User.Type).
			Ref("notifications").
			Field("user_id").
			Unique().
			Required(),
	}
}

func (Notification) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "user_id"),
		index.Fields("tenant_id", "is_read"),
	}
}