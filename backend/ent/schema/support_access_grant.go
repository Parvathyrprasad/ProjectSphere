package schema

import (
"time"

"entgo.io/ent"
"entgo.io/ent/schema/edge"
"entgo.io/ent/schema/field"
"entgo.io/ent/schema/index"
"github.com/google/uuid"
)

type SupportAccessGrant struct {
ent.Schema
}

func (SupportAccessGrant) Fields() []ent.Field {
return []ent.Field{
field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable().Unique(),
field.UUID("tenant_id", uuid.UUID{}),
field.UUID("granted_by", uuid.UUID{}),
field.UUID("granted_to", uuid.UUID{}),
field.Text("reason").NotEmpty(),
field.Time("expires_at"),
field.Time("revoked_at").Optional().Nillable(),
field.Time("created_at").Default(time.Now).Immutable(),
}
}

func (SupportAccessGrant) Edges() []ent.Edge {
return []ent.Edge{
edge.From("tenant", Tenant.Type).Ref("support_access_grants").Field("tenant_id").Unique().Required(),
}
}

func (SupportAccessGrant) Indexes() []ent.Index {
return []ent.Index{
index.Fields("tenant_id", "granted_to", "expires_at"),
}
}
