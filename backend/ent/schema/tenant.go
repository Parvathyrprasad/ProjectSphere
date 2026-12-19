package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type Tenant struct {
	ent.Schema
}

// BaseMixin provides id and created_at.
// UpdatedMixin provides updated_at.
func (Tenant) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
		UpdatedMixin{},
	}
}

func (Tenant) Fields() []ent.Field {
	return []ent.Field{
		// Organization name.
		field.String("name").
			NotEmpty(),

		// Unique organization identifier.
		field.String("slug").
			NotEmpty().
			Unique(),

		// Organization contact email.
		field.String("contact_email").
			NotEmpty(),

		// Organization account status.
		field.Enum("status").
			Values("ACTIVE", "INACTIVE").
			Default("ACTIVE"),
	}
}

func (Tenant) Edges() []ent.Edge {
	return []ent.Edge{
		// Users belonging to this organization.
		edge.To("users", User.Type),

		// Projects owned by this organization.
		edge.To("projects", Project.Type),

		// Project memberships belonging to this organization.
		edge.To("project_members", ProjectMember.Type),

		// Tasks belonging to this organization.
		edge.To("tasks", Task.Type),

		// Task comments belonging to this organization.
		edge.To("task_comments", TaskComment.Type),

		// Task attachments belonging to this organization.
		edge.To("task_attachments", TaskAttachment.Type),

		// Notifications belonging to this organization.
		edge.To("notifications", Notification.Type),

		// Audit history belonging to this organization.
		edge.To("audit_logs", AuditLog.Type),

		// Explicitly authorized support access.
		edge.To("support_access_grants", SupportAccessGrant.Type),
	}
}

func (Tenant) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("status"),
	}
}
