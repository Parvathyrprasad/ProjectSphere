package schema

import (
"time"

"entgo.io/ent"
"entgo.io/ent/schema/edge"
"entgo.io/ent/schema/field"
"entgo.io/ent/schema/index"
"github.com/google/uuid"
)

type Attachment struct {
ent.Schema
}

func (Attachment) Fields() []ent.Field {
return []ent.Field{
field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable().Unique(),
field.UUID("tenant_id", uuid.UUID{}),
field.UUID("task_id", uuid.UUID{}),
field.UUID("uploaded_by", uuid.UUID{}),
field.String("file_name").NotEmpty(),
field.String("storage_path").NotEmpty(),
field.String("content_type").Default("application/octet-stream"),
field.Int64("size_bytes").Default(0),
field.Time("created_at").Default(time.Now).Immutable(),
}
}

func (Attachment) Edges() []ent.Edge {
return []ent.Edge{
edge.From("tenant", Tenant.Type).Ref("attachments").Field("tenant_id").Unique().Required(),
edge.From("task", Task.Type).Ref("attachments").Field("task_id").Unique().Required(),
edge.From("uploader", User.Type).Ref("attachments").Field("uploaded_by").Unique().Required(),
}
}

func (Attachment) Indexes() []ent.Index {
return []ent.Index{
index.Fields("tenant_id", "task_id"),
}
}
