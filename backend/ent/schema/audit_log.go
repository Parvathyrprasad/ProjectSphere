package schema

import (
"time"

"entgo.io/ent"
"entgo.io/ent/schema/edge"
"entgo.io/ent/schema/field"
"entgo.io/ent/schema/index"
"github.com/google/uuid"
)

type AuditLog struct {
ent.Schema
}

func (AuditLog) Fields() []ent.Field {
return []ent.Field{
field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable().Unique(),
field.UUID("tenant_id", uuid.UUID{}),
field.UUID("actor_id", uuid.UUID{}).Optional().Nillable(),
field.String("action").NotEmpty(),
field.String("entity_type").NotEmpty(),
field.UUID("entity_id", uuid.UUID{}).Optional().Nillable(),
field.JSON("metadata", map[string]interface{}{}).Optional(),
field.Time("created_at").Default(time.Now).Immutable(),
}
}

func (AuditLog) Edges() []ent.Edge {
return []ent.Edge{
edge.From("tenant", Tenant.Type).Ref("audit_logs").Field("tenant_id").Unique().Required(),
edge.From("actor", User.Type).Ref("audit_logs").Field("actor_id").Unique(),
}
}

func (AuditLog) Indexes() []ent.Index {
return []ent.Index{
index.Fields("tenant_id", "created_at"),
index.Fields("tenant_id", "entity_type", "entity_id"),
}
}
