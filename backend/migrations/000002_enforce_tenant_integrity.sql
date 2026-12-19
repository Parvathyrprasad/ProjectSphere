
-- Migration: 000002_enforce_tenant_integrity
-- Purpose: Enforce tenant isolation through composite foreign keys.
-- Transaction management is handled by the migration runner.

-- 1. Create unique referenced keys.

ALTER TABLE users
ADD CONSTRAINT uq_users_tenant_id_id
UNIQUE (tenant_id, id);

ALTER TABLE projects
ADD CONSTRAINT uq_projects_tenant_id_id
UNIQUE (tenant_id, id);

ALTER TABLE tasks
ADD CONSTRAINT uq_tasks_tenant_id_id
UNIQUE (tenant_id, id);


-- 2. Project must have a manager belonging to the same tenant.

ALTER TABLE projects
ADD CONSTRAINT fk_projects_tenant_manager
FOREIGN KEY (tenant_id, manager_id)
REFERENCES users (tenant_id, id)
ON DELETE RESTRICT;


-- 3. ProjectMember must reference a project and user
-- belonging to the same tenant.

ALTER TABLE project_members
ADD CONSTRAINT fk_project_members_tenant
FOREIGN KEY (tenant_id)
REFERENCES tenants (id)
ON DELETE RESTRICT;

ALTER TABLE project_members
ADD CONSTRAINT fk_project_members_project_tenant
FOREIGN KEY (tenant_id, project_id)
REFERENCES projects (tenant_id, id)
ON DELETE RESTRICT;

ALTER TABLE project_members
ADD CONSTRAINT fk_project_members_user_tenant
FOREIGN KEY (tenant_id, user_id)
REFERENCES users (tenant_id, id)
ON DELETE RESTRICT;


-- 4. Task must belong to a project in the same tenant.

ALTER TABLE tasks
ADD CONSTRAINT fk_tasks_project_tenant
FOREIGN KEY (tenant_id, project_id)
REFERENCES projects (tenant_id, id)
ON DELETE RESTRICT;


-- Task creator must belong to the same tenant.

ALTER TABLE tasks
ADD CONSTRAINT fk_tasks_creator_tenant
FOREIGN KEY (tenant_id, created_by_id)
REFERENCES users (tenant_id, id)
ON DELETE RESTRICT;


-- Task assignee must belong to the same tenant.
-- NULL assignee_id is permitted.

ALTER TABLE tasks
ADD CONSTRAINT fk_tasks_assignee_tenant
FOREIGN KEY (tenant_id, assignee_id)
REFERENCES users (tenant_id, id)
ON DELETE RESTRICT;


-- 5. Task comments must belong to the same tenant as
-- their task and author.

ALTER TABLE task_comments
ADD CONSTRAINT fk_task_comments_task_tenant
FOREIGN KEY (tenant_id, task_id)
REFERENCES tasks (tenant_id, id)
ON DELETE RESTRICT;

ALTER TABLE task_comments
ADD CONSTRAINT fk_task_comments_author_tenant
FOREIGN KEY (tenant_id, author_id)
REFERENCES users (tenant_id, id)
ON DELETE RESTRICT;


-- 6. Task attachments must belong to the same tenant as
-- their task and uploader.

ALTER TABLE task_attachments
ADD CONSTRAINT fk_task_attachments_task_tenant
FOREIGN KEY (tenant_id, task_id)
REFERENCES tasks (tenant_id, id)
ON DELETE RESTRICT;

ALTER TABLE task_attachments
ADD CONSTRAINT fk_task_attachments_uploader_tenant
FOREIGN KEY (tenant_id, uploaded_by_id)
REFERENCES users (tenant_id, id)
ON DELETE RESTRICT;


-- 7. Notification recipient must belong to the same tenant.

ALTER TABLE notifications
ADD CONSTRAINT fk_notifications_user_tenant
FOREIGN KEY (tenant_id, user_id)
REFERENCES users (tenant_id, id)
ON DELETE RESTRICT;


-- 8. Support access is an explicit exception:
-- Super Admin users can belong to no tenant.
-- Keep normal user foreign keys without tenant matching.

ALTER TABLE support_access_grants
ADD CONSTRAINT fk_support_grants_granted_by
FOREIGN KEY (granted_by)
REFERENCES users (id)
ON DELETE RESTRICT;

ALTER TABLE support_access_grants
ADD CONSTRAINT fk_support_grants_granted_to
FOREIGN KEY (granted_to)
REFERENCES users (id)
ON DELETE RESTRICT;


-- 9. Audit logs must preserve their history.
-- Do not cascade-delete audit logs when users or tenants are deleted.

ALTER TABLE audit_logs
DROP CONSTRAINT IF EXISTS audit_logs_users_audit_logs;

ALTER TABLE audit_logs
DROP CONSTRAINT IF EXISTS audit_logs_tenants_audit_logs;

ALTER TABLE audit_logs
ADD CONSTRAINT fk_audit_logs_actor
FOREIGN KEY (actor_id)
REFERENCES users (id)
ON DELETE RESTRICT;

ALTER TABLE audit_logs
ADD CONSTRAINT fk_audit_logs_tenant
FOREIGN KEY (tenant_id)
REFERENCES tenants (id)
ON DELETE RESTRICT;
