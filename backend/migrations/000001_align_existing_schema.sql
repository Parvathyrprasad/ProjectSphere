
-- Migration: 000001_align_existing_schema
-- Purpose: Align the existing database with ProjectSphere Ent schemas.
-- The Go migration runner manages transactions.

-- 1. Rename existing tables.
ALTER TABLE comments RENAME TO task_comments;
ALTER TABLE attachments RENAME TO task_attachments;

-- Preserve compatibility with the old comments.updated_at column.
ALTER TABLE task_comments
ALTER COLUMN updated_at SET DEFAULT NOW();


-- 2. Align Project fields.
ALTER TABLE projects
RENAME COLUMN due_date TO end_date;

ALTER TABLE projects
ALTER COLUMN manager_id SET NOT NULL;


-- 3. Align ProjectMember fields.
ALTER TABLE project_members
ADD COLUMN joined_at TIMESTAMPTZ;

UPDATE project_members
SET joined_at = created_at
WHERE joined_at IS NULL;

ALTER TABLE project_members
ALTER COLUMN joined_at SET DEFAULT NOW();

ALTER TABLE project_members
ALTER COLUMN joined_at SET NOT NULL;

-- Preserve the existing project membership role column.
ALTER TABLE project_members
ALTER COLUMN role_in_project SET DEFAULT 'MEMBER';


-- 4. Align Task fields.
ALTER TABLE tasks
RENAME COLUMN created_by TO created_by_id;

ALTER TABLE tasks
ALTER COLUMN created_by_id SET NOT NULL;

-- Convert existing status values.
UPDATE tasks
SET status = 'REVIEW'
WHERE status = 'IN_REVIEW';

-- Convert unsupported priority values.
UPDATE tasks
SET priority = 'HIGH'
WHERE priority = 'CRITICAL';


-- 5. Align TaskAttachment fields.
ALTER TABLE task_attachments
RENAME COLUMN uploaded_by TO uploaded_by_id;

ALTER TABLE task_attachments
RENAME COLUMN content_type TO mime_type;


-- 6. Preserve the legacy notification type column.
ALTER TABLE notifications
ALTER COLUMN type SET DEFAULT 'GENERAL';


-- 7. Align AuditLog fields.
ALTER TABLE audit_logs
ALTER COLUMN tenant_id DROP NOT NULL;

ALTER TABLE audit_logs
ALTER COLUMN actor_id SET NOT NULL;

ALTER TABLE audit_logs
ALTER COLUMN entity_id TYPE VARCHAR(255)
USING entity_id::TEXT;

ALTER TABLE audit_logs
ALTER COLUMN entity_id SET NOT NULL;


-- 8. Ensure tenant contact email is required.
ALTER TABLE tenants
ALTER COLUMN contact_email SET NOT NULL;
