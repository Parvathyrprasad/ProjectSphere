package schema

import (
	"time"

	"github.com/google/uuid"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type SupportAccessGrant struct {
	ent.Schema
}

func (SupportAccessGrant) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable(),

		// Organization for which support access is granted.
		field.UUID("tenant_id", uuid.UUID{}),

		// Super Admin or support user granting access.
		field.UUID("granted_by", uuid.UUID{}),

		// User receiving the authorization.
		field.UUID("granted_to", uuid.UUID{}),

		field.String("reason").
			NotEmpty(),

		field.Time("expires_at"),

		// Null until the grant is revoked.
		field.Time("revoked_at").
			Optional().
			Nillable(),

		field.Time("created_at").
			Default(time.Now).
			Immutable(),
	}
}

func (SupportAccessGrant) Edges() []ent.Edge {
	return []ent.Edge{
		// Each grant belongs to one organization.
		edge.From("tenant", Tenant.Type).
			Ref("support_access_grants").
			Field("tenant_id").
			Unique().
			Required(),

		// User who grants access.
		edge.From("granting_user", User.Type).
			Ref("granted_support_access_grants").
			Field("granted_by").
			Unique().
			Required(),

		// User who receives access.
		edge.From("receiving_user", User.Type).
			Ref("received_support_access_grants").
			Field("granted_to").
			Unique().
			Required(),
	}
}

func (SupportAccessGrant) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "granted_to", "expires_at"),
		index.Fields("tenant_id", "granted_by"),
		index.Fields("tenant_id", "revoked_at"),
	}
}