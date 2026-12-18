package schema

import (
"time"

"entgo.io/ent"
"entgo.io/ent/schema/edge"
"entgo.io/ent/schema/field"
"entgo.io/ent/schema/index"
"github.com/google/uuid"
)

type Comment struct {
ent.Schema
}

func (Comment) Fields() []ent.Field {
return []ent.Field{
field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable().Unique(),
field.UUID("tenant_id", uuid.UUID{}),
field.UUID("task_id", uuid.UUID{}),
field.UUID("author_id", uuid.UUID{}),
field.Text("body").NotEmpty(),
field.Time("created_at").Default(time.Now).Immutable(),
field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
}
}

func (Comment) Edges() []ent.Edge {
return []ent.Edge{
edge.From("tenant", Tenant.Type).Ref("comments").Field("tenant_id").Unique().Required(),
edge.From("task", Task.Type).Ref("comments").Field("task_id").Unique().Required(),
edge.From("author", User.Type).Ref("comments").Field("author_id").Unique().Required(),
}
}

func (Comment) Indexes() []ent.Index {
return []ent.Index{
index.Fields("tenant_id", "task_id"),
index.Fields("tenant_id", "created_at"),
}
}
