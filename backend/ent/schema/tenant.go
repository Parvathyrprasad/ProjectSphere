package schema

import (
"time"

"entgo.io/ent"
"entgo.io/ent/schema/edge"
"entgo.io/ent/schema/field"
"github.com/google/uuid"
)

type Tenant struct {
ent.Schema
}

func (Tenant) Fields() []ent.Field {
return []ent.Field{
field.UUID("id", uuid.UUID{}).Default(uuid.New).Immutable().Unique(),
field.String("name").NotEmpty(),
field.String("slug").Unique().NotEmpty(),
field.String("contact_email").Optional().Nillable(),
field.String("contact_phone").Optional().Nillable(),
field.Enum("status").Values("ACTIVE", "INACTIVE").Default("ACTIVE"),
field.Time("created_at").Default(time.Now).Immutable(),
field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
}
}

func (Tenant) Edges() []ent.Edge {
return []ent.Edge{
edge.To("users", User.Type),
edge.To("projects", Project.Type),
edge.To("tasks", Task.Type),
edge.To("comments", Comment.Type),
edge.To("attachments", Attachment.Type),
edge.To("notifications", Notification.Type),
edge.To("audit_logs", AuditLog.Type),
edge.To("support_access_grants", SupportAccessGrant.Type),
}
}
