# ProjectSphere - Entity Relationship Diagram

```mermaid
erDiagram
    TENANTS ||--o{ USERS : "has"
    TENANTS ||--o{ PROJECTS : "owns"
    TENANTS ||--o{ TASKS : "owns"
    TENANTS ||--o{ COMMENTS : "owns"
    TENANTS ||--o{ ATTACHMENTS : "owns"
    TENANTS ||--o{ NOTIFICATIONS : "owns"
    TENANTS ||--o{ AUDIT_LOGS : "records"
    TENANTS ||--o{ SUPPORT_ACCESS_GRANTS : "authorizes"
    USERS ||--o{ PROJECT_MEMBERS : "member"
    PROJECTS ||--o{ PROJECT_MEMBERS : "has"
    PROJECTS ||--o{ TASKS : "contains"
    USERS ||--o{ TASKS : "assigned"
    TASKS ||--o{ COMMENTS : "has"
    TASKS ||--o{ ATTACHMENTS : "has"
    USERS ||--o{ COMMENTS : "writes"
    USERS ||--o{ ATTACHMENTS : "uploads"
    USERS ||--o{ NOTIFICATIONS : "receives"
    USERS ||--o{ AUDIT_LOGS : "acts"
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
        uuid tenant_id FK "nullable only for SUPER_ADMIN"
        string email UK
        string password_hash
        string full_name
        string role
        boolean is_active
        timestamp created_at
        timestamp updated_at
    }

    PROJECTS {
        uuid id PK
        uuid tenant_id FK
        string name
        string description
        string status
        string priority
        date start_date
        date due_date
        uuid manager_id FK
        uuid created_by FK
        timestamp created_at
        timestamp updated_at
    }

    PROJECT_MEMBERS {
        uuid id PK
        uuid tenant_id FK
        uuid project_id FK
        uuid user_id FK
        string role_in_project
        timestamp created_at
    }

    TASKS {
        uuid id PK
        uuid tenant_id FK
        uuid project_id FK
        string title
        string description
        string status
        string priority
        uuid assignee_id FK "nullable"
        uuid created_by FK
        date due_date
        timestamp created_at
        timestamp updated_at
    }

    COMMENTS {
        uuid id PK
        uuid tenant_id FK
        uuid task_id FK
        uuid author_id FK
        text body
        timestamp created_at
        timestamp updated_at
    }

    ATTACHMENTS {
        uuid id PK
        uuid tenant_id FK
        uuid task_id FK
        uuid uploaded_by FK
        string file_name
        string storage_path
        string content_type
        int size_bytes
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
        uuid tenant_id FK
        uuid actor_id FK
        string action
        string entity_type
        uuid entity_id
        json metadata
        timestamp created_at
    }

    SUPPORT_ACCESS_GRANTS {
        uuid id PK
        uuid tenant_id FK
        uuid granted_by FK "SUPER_ADMIN approver"
        uuid granted_to FK "SUPER_ADMIN recipient"
        text reason
        timestamp expires_at
        timestamp revoked_at "nullable"
        timestamp created_at
    }
```

## Index Notes

| Table | Index |
|---|---|
| projects | (tenant_id, status), (tenant_id, due_date) |
| tasks | (tenant_id, project_id), (tenant_id, assignee_id), (tenant_id, status), (tenant_id, due_date) |
| project_members | (tenant_id, project_id, user_id) UNIQUE |
| comments | (tenant_id, task_id), (tenant_id, created_at) |
| attachments | (tenant_id, task_id) |
| notifications | (tenant_id, user_id, is_read), (tenant_id, created_at) |
| audit_logs | (tenant_id, created_at), (tenant_id, entity_type, entity_id) |
| users | (tenant_id, email) UNIQUE |
| support_access_grants | (tenant_id, granted_to, expires_at) |

## Tenancy Rules

- Every table except tenants has a tenant_id FK.
- SUPER_ADMIN users have tenant_id = NULL; all other roles must have a tenant_id.
- All repository queries filter by tenant_id from the JWT context, except reads
  authorized by an active support_access_grants row (those write audit_logs).
- Cross-tenant object references return 404 (not 403) to avoid existence disclosure.
