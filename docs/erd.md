# ProjectSphere - Entity Relationship Diagram

## Overview

ProjectSphere uses PostgreSQL as its relational database.

The database supports multiple organizations (tenants), users, projects,
project memberships, tasks, comments, attachments, notifications,
audit history, support access grants, and platform-wide configuration.

This diagram represents the database structure after applying migrations
`000000` through `000004`.

## Entity Relationship Diagram

```mermaid
erDiagram
    TENANTS o|--o{ USERS : "has"
    TENANTS ||--o{ PROJECTS : "owns"
    TENANTS ||--o{ PROJECT_MEMBERS : "contains"
    TENANTS ||--o{ TASKS : "owns"
    TENANTS ||--o{ TASK_COMMENTS : "owns"
    TENANTS ||--o{ TASK_ATTACHMENTS : "owns"
    TENANTS ||--o{ NOTIFICATIONS : "owns"
    TENANTS o|--o{ AUDIT_LOGS : "records"
    TENANTS ||--o{ SUPPORT_ACCESS_GRANTS : "authorizes"

    USERS ||--o{ PROJECTS : "manages"
    USERS ||--o{ PROJECT_MEMBERS : "joins"
    USERS ||--o{ TASKS : "creates"
    USERS o|--o{ TASKS : "assigned"
    USERS ||--o{ TASK_COMMENTS : "writes"
    USERS ||--o{ TASK_ATTACHMENTS : "uploads"
    USERS ||--o{ NOTIFICATIONS : "receives"
    USERS ||--o{ AUDIT_LOGS : "performs"
    USERS ||--o{ SUPPORT_ACCESS_GRANTS : "grants"
    USERS ||--o{ SUPPORT_ACCESS_GRANTS : "receives"
    USERS o|--o| PLATFORM_SETTINGS : "updates"

    PROJECTS ||--o{ PROJECT_MEMBERS : "has"
    PROJECTS ||--o{ TASKS : "contains"

    TASKS ||--o{ TASK_COMMENTS : "has"
    TASKS ||--o{ TASK_ATTACHMENTS : "has"

    TENANTS {
        uuid id PK
        string name
        string slug UK
        string contact_email
        string status
        timestamp created_at
        timestamp updated_at
    }

    USERS {
        uuid id PK
        uuid tenant_id FK "nullable for SUPER_ADMIN"
        string full_name
        string email UK
        string password_hash
        string role
        boolean is_active
        timestamp created_at
        timestamp updated_at
    }

    PROJECTS {
        uuid id PK
        uuid tenant_id FK
        uuid manager_id FK
        string name
        text description
        string status
        string priority
        timestamp start_date
        timestamp end_date
        timestamp created_at
        timestamp updated_at
    }

    PROJECT_MEMBERS {
        uuid id PK
        uuid tenant_id FK
        uuid project_id FK
        uuid user_id FK
        string role_in_project
        timestamp joined_at
        timestamp created_at
    }

    TASKS {
        uuid id PK
        uuid tenant_id FK
        uuid project_id FK
        uuid assignee_id FK "nullable"
        uuid created_by_id FK
        string title
        text description
        string status
        string priority
        timestamp due_date
        timestamp created_at
        timestamp updated_at
    }

    TASK_COMMENTS {
        uuid id PK
        uuid tenant_id FK
        uuid task_id FK
        uuid author_id FK
        string body
        timestamp created_at
        timestamp updated_at "retained legacy column"
    }

    TASK_ATTACHMENTS {
        uuid id PK
        uuid tenant_id FK
        uuid task_id FK
        uuid uploaded_by_id FK
        string file_name
        string storage_path
        string mime_type
        bigint size_bytes
        timestamp created_at
    }

    NOTIFICATIONS {
        uuid id PK
        uuid tenant_id FK
        uuid user_id FK
        string type
        string title
        string message
        boolean is_read
        timestamp created_at
    }

    AUDIT_LOGS {
        uuid id PK
        uuid tenant_id FK "nullable for platform actions"
        uuid actor_id FK
        string action
        string entity_type
        string entity_id
        json metadata
        timestamp created_at
    }

    SUPPORT_ACCESS_GRANTS {
        uuid id PK
        uuid tenant_id FK
        uuid granted_by FK
        uuid granted_to FK
        string reason
        timestamp expires_at
        timestamp revoked_at "nullable"
        timestamp created_at
    }

    PLATFORM_SETTINGS {
        smallint id PK
        string platform_name
        string support_email
        string default_timezone
        boolean maintenance_mode
        boolean allow_new_organizations
        uuid updated_by FK "nullable"
        timestamp updated_at
    }
```

## Entity Descriptions

| Entity | Purpose |
|---|---|
| TENANTS | Stores organization information and account status. |
| USERS | Stores user accounts, authentication information, and roles. |
| PROJECTS | Stores projects belonging to organizations. |
| PROJECT_MEMBERS | Associates users with projects and their project roles. |
| TASKS | Stores tasks, task progress, priority, and assignments. |
| TASK_COMMENTS | Stores comments written on tasks. |
| TASK_ATTACHMENTS | Stores file metadata associated with tasks. |
| NOTIFICATIONS | Stores notifications delivered to users. |
| AUDIT_LOGS | Records platform and organization activities. |
| SUPPORT_ACCESS_GRANTS | Stores explicitly authorized Super Admin support access. |
| PLATFORM_SETTINGS | Stores global platform configuration. |

## Important Relationships

- One tenant can have multiple users, projects, tasks, and other tenant-owned records.
- A SUPER_ADMIN user can have a NULL tenant_id because the account belongs to the platform rather than an organization.
- A project belongs to one tenant and has one project manager.
- A project can have multiple project members and tasks.
- A task belongs to one project and can have an optional assignee.
- A task can have multiple comments and attachments.
- Each notification belongs to one tenant and one recipient.
- Audit records can have a NULL tenant_id for platform-level activities.
- Support access grants identify the tenant, granting user, receiving user, reason, expiry, and revocation status.
- Platform settings are global and are not associated with an individual tenant.

## Indexes and Constraints

The database uses indexes and constraints to support tenant-scoped queries
and maintain data integrity.

| Table | Important Indexes and Constraints |
|---|---|
| tenants | Unique slug; status index |
| users | Unique email; tenant and role; tenant and active status |
| projects | Tenant and status; tenant and priority; tenant and manager |
| project_members | Unique tenant, project and user; unique project and user |
| tasks | Tenant and project; tenant and status; tenant and assignee; tenant and due date |
| task_comments | Tenant and task; tenant and author; tenant and creation date |
| task_attachments | Tenant and task; tenant and uploader |
| notifications | Tenant and user and read status; tenant and read status |
| audit_logs | Tenant and creation date; tenant and entity; actor |
| support_access_grants | Tenant and recipient and expiry; tenant and granting user |

Additional indexes are defined in the initial schema and subsequent migrations.

## Tenant Isolation and Integrity

The database enforces tenant isolation through tenant-aware relationships.

Migration `000002_enforce_tenant_integrity.sql` introduces composite foreign keys
to ensure that related projects, users, tasks, comments, attachments, and
notifications belong to the same tenant.

Important rules:

- Tenant-owned records reference their owning tenant.
- Project managers must belong to the same tenant as their projects.
- Project members must belong to the same tenant as their projects and users.
- Task creators and assignees must belong to the task's tenant.
- Task comments and attachments must belong to the same tenant as their task
  and associated user.
- Notification recipients must belong to the notification's tenant.
- Support access grants reference their granting and receiving users.

Platform-level exceptions:

- SUPER_ADMIN users can have a NULL tenant_id.
- Platform-level audit records can have a NULL tenant_id.
- PLATFORM_SETTINGS is a global configuration table and does not have a tenant_id.

Cross-tenant relationships are restricted through database constraints.
The application also uses tenant context and authorization checks to prevent
unauthorized cross-tenant access.

## Migration History

| Migration | Description |
|---|---|
| `000000_initial_schema.sql` | Creates the initial database schema for fresh installations. |
| `000001_align_existing_schema.sql` | Aligns existing database tables and columns with the application schemas. |
| `000002_enforce_tenant_integrity.sql` | Adds tenant-aware composite foreign keys and integrity constraints. |
| `000003_add_tenant_indexes.sql` | Adds indexes for tenant-scoped queries. |
| `000004_create_platform_settings.sql` | Creates and initializes global platform settings. |

## Implementation Notes

- The application uses Ent ORM for its primary entity schemas.
- `TaskComment` maps to the `task_comments` database table.
- `TaskAttachment` maps to the `task_attachments` database table.
- Migration `000001` renames the original `comments` and `attachments` tables.
- The attachment columns are aligned to `uploaded_by_id` and `mime_type`.
- The `updated_at` column in `task_comments` is retained from the existing database schema.
- The `type` column in notifications is retained from the existing database schema.
- `platform_settings` is created through SQL migration `000004` and accessed by the platform settings handler.
- Passwords are stored as bcrypt hashes, never as plain-text values.