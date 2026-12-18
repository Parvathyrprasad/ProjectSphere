package schema

import (
"time"

"entgo.io/ent"
"entgo.io/ent/schema/edge"
"entgo.io/ent/schema/field"
"entgo.io/ent/schema/index"
"github.com/google/uuid"
)

type ProjectMember struct {
ent.Schema
}

func (ProjectMember) Fields() []ent.Field {
return []ent.Field{
field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable().Unique(),
field.UUID("tenant_id", uuid.UUID{}),
field.UUID("project_id", uuid.UUID{}),
field.UUID("user_id", uuid.UUID{}),
field.String("role_in_project").Default("MEMBER"),
field.Time("created_at").Default(time.Now).Immutable(),
}
}

func (ProjectMember) Edges() []ent.Edge {
return []ent.Edge{
edge.From("project", Project.Type).Ref("members").Field("project_id").Unique().Required(),
edge.From("user", User.Type).Ref("project_members").Field("user_id").Unique().Required(),
}
}

func (ProjectMember) Indexes() []ent.Index {
return []ent.Index{
index.Fields("tenant_id", "project_id", "user_id").Unique(),
}
}
