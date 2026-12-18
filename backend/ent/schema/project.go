package schema

import (
"time"

"entgo.io/ent"
"entgo.io/ent/schema/edge"
"entgo.io/ent/schema/field"
"entgo.io/ent/schema/index"
"github.com/google/uuid"
)

type Project struct {
ent.Schema
}

func (Project) Fields() []ent.Field {
return []ent.Field{
field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable().Unique(),
field.UUID("tenant_id", uuid.UUID{}),
field.String("name").NotEmpty(),
field.Text("description").Optional().Default(""),
field.Enum("status").Values("PLANNING", "ACTIVE", "ON_HOLD", "COMPLETED", "ARCHIVED").Default("PLANNING"),
field.Enum("priority").Values("LOW", "MEDIUM", "HIGH", "CRITICAL").Default("MEDIUM"),
field.Time("start_date").Optional().Nillable(),
field.Time("due_date").Optional().Nillable(),
field.UUID("manager_id", uuid.UUID{}).Optional().Nillable(),
field.UUID("created_by", uuid.UUID{}).Optional().Nillable(),
field.Time("created_at").Default(time.Now).Immutable(),
field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
}
}

func (Project) Edges() []ent.Edge {
return []ent.Edge{
edge.From("tenant", Tenant.Type).Ref("projects").Field("tenant_id").Unique().Required(),
edge.To("members", ProjectMember.Type),
edge.To("tasks", Task.Type),
}
}

func (Project) Indexes() []ent.Index {
return []ent.Index{
index.Fields("tenant_id", "status"),
index.Fields("tenant_id", "due_date"),
}
}
