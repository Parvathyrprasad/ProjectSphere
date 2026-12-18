package schema

import (
"time"

"entgo.io/ent"
"entgo.io/ent/schema/edge"
"entgo.io/ent/schema/field"
"entgo.io/ent/schema/index"
"github.com/google/uuid"
)

type Notification struct {
ent.Schema
}

func (Notification) Fields() []ent.Field {
return []ent.Field{
field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable().Unique(),
field.UUID("tenant_id", uuid.UUID{}),
field.UUID("user_id", uuid.UUID{}),
field.String("type").NotEmpty(),
field.String("title").NotEmpty(),
field.String("message").Default(""),
field.Bool("is_read").Default(false),
field.Time("created_at").Default(time.Now).Immutable(),
}
}

func (Notification) Edges() []ent.Edge {
return []ent.Edge{
edge.From("tenant", Tenant.Type).Ref("notifications").Field("tenant_id").Unique().Required(),
edge.From("user", User.Type).Ref("notifications").Field("user_id").Unique().Required(),
}
}

func (Notification) Indexes() []ent.Index {
return []ent.Index{
index.Fields("tenant_id", "user_id", "is_read"),
index.Fields("tenant_id", "created_at"),
}
}
