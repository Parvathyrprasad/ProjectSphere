-- Migration: 000003_add_tenant_indexes
-- Purpose: Add missing indexes for tenant-scoped queries.
-- Existing indexes are preserved.

-- 1. Tenant indexes.
CREATE INDEX IF NOT EXISTS idx_tenants_status
ON tenants (status);


-- 2. User indexes.
CREATE INDEX IF NOT EXISTS idx_users_tenant_active
ON users (tenant_id, is_active);


-- 3. Project indexes.
CREATE INDEX IF NOT EXISTS idx_projects_tenant_priority
ON projects (tenant_id, priority);

CREATE INDEX IF NOT EXISTS idx_projects_tenant_manager
ON projects (tenant_id, manager_id);


-- 4. ProjectMember indexes.
-- Existing unique (tenant_id, project_id, user_id)
-- already supports tenant + project lookups.
CREATE INDEX IF NOT EXISTS idx_project_members_tenant_user
ON project_members (tenant_id, user_id);

CREATE UNIQUE INDEX IF NOT EXISTS uq_project_members_project_user
ON project_members (project_id, user_id);


-- 5. TaskComment indexes.
-- Existing tenant + task index is preserved.
CREATE INDEX IF NOT EXISTS idx_task_comments_tenant_author
ON task_comments (tenant_id, author_id);


-- 6. TaskAttachment indexes.
-- Existing tenant + task index is preserved.
CREATE INDEX IF NOT EXISTS idx_task_attachments_tenant_uploader
ON task_attachments (tenant_id, uploaded_by_id);


-- 7. Notification indexes.
-- Existing tenant + user index is covered by
-- the existing (tenant_id, user_id, is_read) index.
CREATE INDEX IF NOT EXISTS idx_notifications_tenant_read
ON notifications (tenant_id, is_read);


-- 8. AuditLog indexes.
-- Existing tenant + created_at and tenant + entity_type
-- indexes are preserved.
CREATE INDEX IF NOT EXISTS idx_audit_logs_actor
ON audit_logs (actor_id);


-- 9. SupportAccessGrant indexes.
CREATE INDEX IF NOT EXISTS idx_support_grants_tenant_granted_by
ON support_access_grants (tenant_id, granted_by);

CREATE INDEX IF NOT EXISTS idx_support_grants_tenant_revoked
ON support_access_grants (tenant_id, revoked_at);