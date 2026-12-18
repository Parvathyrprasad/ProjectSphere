package schema

import (
"time"

"entgo.io/ent"
"entgo.io/ent/schema/edge"
"entgo.io/ent/schema/field"
"entgo.io/ent/schema/index"
"github.com/google/uuid"
)

type User struct {
ent.Schema
}

func (User) Fields() []ent.Field {
return []ent.Field{
field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable().Unique(),
field.UUID("tenant_id", uuid.UUID{}).Optional().Nillable(),
field.String("email").Unique().NotEmpty(),
field.String("password_hash").NotEmpty(),
field.String("full_name").NotEmpty(),
field.Enum("role").Values("SUPER_ADMIN", "ORG_ADMIN", "PROJECT_MANAGER", "TEAM_MEMBER"),
field.Bool("is_active").Default(true),
field.Time("created_at").Default(time.Now).Immutable(),
field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
}
}

func (User) Edges() []ent.Edge {
return []ent.Edge{
edge.From("tenant", Tenant.Type).Ref("users").Field("tenant_id").Unique(),
edge.To("project_members", ProjectMember.Type),
edge.To("comments", Comment.Type),
edge.To("attachments", Attachment.Type),
edge.To("notifications", Notification.Type),
edge.To("audit_logs", AuditLog.Type),
}
}

func (User) Indexes() []ent.Index {
return []ent.Index{
index.Fields("tenant_id", "email").Unique(),
index.Fields("tenant_id", "role"),
}
}
