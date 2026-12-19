package schema

import (
	"github.com/google/uuid"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type User struct {
	ent.Schema
}

func (User) Mixin() []ent.Mixin {
	return []ent.Mixin{
		BaseMixin{},
		UpdatedMixin{},
	}
}

func (User) Fields() []ent.Field {
	return []ent.Field{
		// Nullable because Super Admin belongs to the platform.
		field.UUID("tenant_id", uuid.UUID{}).
			Optional().
			Nillable(),

		field.String("full_name").
			NotEmpty(),

		field.String("email").
			NotEmpty().
			Unique(),

		// Store bcrypt hash, never plain-text passwords.
		field.String("password_hash").
			NotEmpty().
			Sensitive(),

		field.Enum("role").
			Values(
				"SUPER_ADMIN",
				"ORG_ADMIN",
				"PROJECT_MANAGER",
				"TEAM_MEMBER",
			),

		field.Bool("is_active").
			Default(true),
	}
}

func (User) Edges() []ent.Edge {
	return []ent.Edge{
		// Organization to which this user belongs.
		edge.From("tenant", Tenant.Type).
			Ref("users").
			Field("tenant_id").
			Unique(),

		// Projects managed by this user.
		edge.To("managed_projects", Project.Type),

		// Tasks assigned to this user.
		edge.To("assigned_tasks", Task.Type),

		// Tasks created by this user.
		edge.To("created_tasks", Task.Type),

		// Projects this user belongs to.
		edge.To("memberships", ProjectMember.Type),

		// Comments written by this user.
		edge.To("comments", TaskComment.Type),

		// Attachments uploaded by this user.
		edge.To("attachments", TaskAttachment.Type),

		// Notifications received by this user.
		edge.To("notifications", Notification.Type),

		// Audit records created by this user.
		edge.To("audit_logs", AuditLog.Type),

		// Support access grants created by this user.
		edge.To(
			"granted_support_access_grants",
			SupportAccessGrant.Type,
		),

		// Support access grants received by this user.
		edge.To(
			"received_support_access_grants",
			SupportAccessGrant.Type,
		),
	}
}

func (User) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "role"),
		index.Fields("tenant_id", "is_active"),
	}
}
