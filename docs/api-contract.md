# ProjectSphere - API Contract

## 1. Overview

ProjectSphere provides REST APIs for authentication, platform administration,
tenant management, projects, users, tasks, comments, attachments,
notifications, dashboards, and audit logs.

The backend is implemented using Go and the Gin framework.

## 2. API Base URL

Base path:

`/api/v1`

Local development API:

`http://localhost:8080/api/v1`

### API Documentation

Swagger UI:

`http://localhost:8080/swagger/index.html`

OpenAPI JSON:

`http://localhost:8080/swagger/doc.json`

Swagger provides additional endpoint documentation and request/response
schemas where defined by the backend handlers.

## 3. Authentication

ProjectSphere uses JWT-based authentication.

For authenticated endpoints, include the access token in the request header:

```http
Authorization: Bearer <access_token>
```

### Authentication Endpoints

| Method | Endpoint | Access | Description |
|---|---|---|---|
| POST | `/api/v1/auth/login` | Public | Authenticate a user and obtain a JWT. |
| GET | `/api/v1/auth/me` | Authenticated | Retrieve the current user's profile. |

### Login

`POST /api/v1/auth/login`

The login handler authenticates the user using their credentials.

Invalid credentials and deactivated accounts are rejected by the
authentication flow.

### Current User

`GET /api/v1/auth/me`

Requires a valid JWT.

Returns information about the authenticated user.

## 4. User Roles

The application supports four primary roles.

| Role | Description |
|---|---|
| SUPER_ADMIN | Manages the platform and organizations. |
| ORG_ADMIN | Manages organization users and activities. |
| PROJECT_MANAGER | Manages projects and tasks. |
| TEAM_MEMBER | Accesses permitted projects, tasks, comments, and notifications. |

Endpoint permissions are enforced by backend middleware.

## 5. Health and Documentation Endpoints

| Method | Endpoint | Access | Description |
|---|---|---|---|
| GET | `/health` | Public | Checks API and database health. |
| GET | `/api/v1/health` | Public | Checks API and database health. |
| GET | `/swagger/*any` | Public | Serves Swagger documentation. |

The health endpoint checks PostgreSQL connectivity.

Successful response:

```json
{
  "status": "up",
  "db": "ok"
}
```

When the database is unavailable, the endpoint returns HTTP 503 with
a degraded health status.

## 6. Platform Administration - Super Admin

All endpoints in this section require:

- Valid JWT authentication.
- `SUPER_ADMIN` role.

Base path:

`/api/v1/admin`

### Tenant Management

| Method | Endpoint | Access | Description |
|---|---|---|---|
| GET | `/api/v1/admin/tenants` | SUPER_ADMIN | List organizations. |
| POST | `/api/v1/admin/tenants` | SUPER_ADMIN | Create an organization. |
| PATCH | `/api/v1/admin/tenants/:id/status` | SUPER_ADMIN | Update organization status. |

### Support Access Grants

| Method | Endpoint | Access | Description |
|---|---|---|---|
| POST | `/api/v1/admin/support-grants` | SUPER_ADMIN | Create a support access grant. |
| GET | `/api/v1/admin/support-grants` | SUPER_ADMIN | List support access grants. |
| POST | `/api/v1/admin/support-grants/:id/revoke` | SUPER_ADMIN | Revoke a support access grant. |

### Platform Dashboard and Audit Logs

| Method | Endpoint | Access | Description |
|---|---|---|---|
| GET | `/api/v1/admin/dashboard` | SUPER_ADMIN | Retrieve the platform dashboard. |
| GET | `/api/v1/admin/audit-logs` | SUPER_ADMIN | View platform-wide audit logs. |

### Platform Settings

| Method | Endpoint | Access | Description |
|---|---|---|---|
| GET | `/api/v1/admin/settings` | SUPER_ADMIN | Retrieve platform settings. |
| PUT | `/api/v1/admin/settings` | SUPER_ADMIN | Update platform settings. |

Platform settings include configuration such as:

- Platform name.
- Support email.
- Default timezone.
- Maintenance mode.
- Allowing new organizations.

## 7. Tenant Dashboard and Audit Logs

### Tenant Dashboard

| Method | Endpoint | Access | Description |
|---|---|---|---|
| GET | `/api/v1/dashboard` | ORG_ADMIN, PROJECT_MANAGER | Retrieve the tenant dashboard. |

### Tenant Audit Logs

| Method | Endpoint | Access | Description |
|---|---|---|---|
| GET | `/api/v1/audit-logs` | ORG_ADMIN | Retrieve audit logs belonging to the authenticated tenant. |

These routes use JWT authentication and support-access validation
where applicable.

## 8. Project Management

Base path:

`/api/v1/projects`

All project endpoints require authentication, support-access middleware,
and an authorized role.

| Method | Endpoint | Access | Description |
|---|---|---|---|
| GET | `/api/v1/projects` | SUPER_ADMIN, ORG_ADMIN, PROJECT_MANAGER, TEAM_MEMBER | List projects. |
| GET | `/api/v1/projects/:id` | SUPER_ADMIN, ORG_ADMIN, PROJECT_MANAGER, TEAM_MEMBER | Retrieve one project. |
| POST | `/api/v1/projects` | ORG_ADMIN, PROJECT_MANAGER | Create a project. |
| PUT | `/api/v1/projects/:id` | ORG_ADMIN, PROJECT_MANAGER | Update a project. |
| DELETE | `/api/v1/projects/:id` | ORG_ADMIN | Delete a project. |

Project listing supports search, filtering, and pagination.

Super Admin project access is subject to the support-access authorization
middleware.

## 9. User Management

Base path:

`/api/v1/users`

All endpoints require:

- Valid JWT authentication.
- Support-access validation.
- `ORG_ADMIN` role.

| Method | Endpoint | Access | Description |
|---|---|---|---|
| GET | `/api/v1/users` | ORG_ADMIN | List organization users. |
| GET | `/api/v1/users/:id` | ORG_ADMIN | Retrieve one user. |
| POST | `/api/v1/users` | ORG_ADMIN | Create an organization user. |
| PUT | `/api/v1/users/:id` | ORG_ADMIN | Update a user. |
| DELETE | `/api/v1/users/:id` | ORG_ADMIN | Deactivate a user. |

User operations are restricted to the authenticated organization.

## 10. Task Management

Base path:

`/api/v1/tasks`

All task routes require:

- Valid JWT authentication.
- Support-access validation.
- An authorized tenant role.

### Task Operations

| Method | Endpoint | Access | Description |
|---|---|---|---|
| GET | `/api/v1/tasks` | ORG_ADMIN, PROJECT_MANAGER, TEAM_MEMBER | List tasks. |
| GET | `/api/v1/tasks/:id` | ORG_ADMIN, PROJECT_MANAGER, TEAM_MEMBER | Retrieve one task. |
| POST | `/api/v1/tasks` | ORG_ADMIN, PROJECT_MANAGER | Create a task. |
| PUT | `/api/v1/tasks/:id` | ORG_ADMIN, PROJECT_MANAGER | Update a task. |
| DELETE | `/api/v1/tasks/:id` | ORG_ADMIN, PROJECT_MANAGER | Delete a task. |

### Task Comments

| Method | Endpoint | Access | Description |
|---|---|---|---|
| GET | `/api/v1/tasks/:id/comments` | ORG_ADMIN, PROJECT_MANAGER, TEAM_MEMBER | List task comments. |
| POST | `/api/v1/tasks/:id/comments` | ORG_ADMIN, PROJECT_MANAGER, TEAM_MEMBER | Add a comment to a task. |

### Task Attachments

| Method | Endpoint | Access | Description |
|---|---|---|---|
| GET | `/api/v1/tasks/:id/attachments` | ORG_ADMIN, PROJECT_MANAGER, TEAM_MEMBER | List task attachments. |
| POST | `/api/v1/tasks/:id/attachments` | ORG_ADMIN, PROJECT_MANAGER, TEAM_MEMBER | Upload an attachment. |
| GET | `/api/v1/tasks/:id/attachments/:attachment_id/download` | ORG_ADMIN, PROJECT_MANAGER, TEAM_MEMBER | Download an attachment. |
| DELETE | `/api/v1/tasks/:id/attachments/:attachment_id` | ORG_ADMIN, PROJECT_MANAGER | Delete an attachment. |

Task comments and attachments are associated with their parent task
and restricted to the authorized tenant.

## 11. Notifications

Base path:

`/api/v1/notifications`

All notification endpoints require:

- Valid JWT authentication.
- Support-access validation.
- An authorized tenant role.

| Method | Endpoint | Access | Description |
|---|---|---|---|
| GET | `/api/v1/notifications` | ORG_ADMIN, PROJECT_MANAGER, TEAM_MEMBER | List notifications for the authenticated user. |
| GET | `/api/v1/notifications/unread-count` | ORG_ADMIN, PROJECT_MANAGER, TEAM_MEMBER | Retrieve unread notification count. |
| PATCH | `/api/v1/notifications/:id/read` | ORG_ADMIN, PROJECT_MANAGER, TEAM_MEMBER | Mark one notification as read. |
| PATCH | `/api/v1/notifications/read-all` | ORG_ADMIN, PROJECT_MANAGER, TEAM_MEMBER | Mark all notifications as read. |

Notification access is scoped to the authenticated user and tenant.

## 12. Middleware and Access Control

The backend uses Gin middleware to protect API operations.

### Global Middleware

The router applies:

1. Gin Recovery.
2. Request Logger.
3. CORS.

### Authentication Middleware

The authentication middleware validates the JWT and verifies the
current user's identity and account status.

Protected endpoints require a valid bearer token.

### Support Access Middleware

The Support Access middleware validates explicitly authorized
Super Admin access where applicable.

Support access grants contain:

- Tenant identifier.
- Granting user.
- Receiving user.
- Reason.
- Expiration date.
- Revocation status.

### Role Middleware

The role middleware checks whether the authenticated user is permitted
to access the requested operation.

### Tenant Isolation

Tenant-specific operations use the authorized tenant context.

The application restricts access to records belonging to other tenants.

Database composite foreign keys provide an additional layer of
tenant-level data integrity.

## 13. Common HTTP Status Codes

The exact status code depends on the endpoint and the result of
the requested operation.

| HTTP Status | Meaning |
|---|---|
| 200 | Successful request. |
| 201 | Resource created successfully. |
| 204 | Successful request with no response body, where applicable. |
| 400 | Invalid request or validation error. |
| 401 | Missing or invalid authentication credentials. |
| 403 | Authenticated user is not authorized. |
| 404 | Resource not found or inaccessible within the authorized tenant. |
| 409 | Resource conflict, such as a duplicate record. |
| 500 | Unexpected server error. |
| 503 | Service unavailable, such as a failed database health check. |

## 14. Request and Response Schemas

The API handlers define the request validation and response structures
for individual operations.

For detailed request bodies, response fields, and endpoint-specific
examples, refer to the Swagger documentation:

`http://localhost:8080/swagger/index.html`

## 15. API Security Principles

ProjectSphere applies the following API security principles:

- JWT-based authentication.
- Role-based authorization.
- Tenant-aware data access.
- Support access through explicit grants.
- Password hashing using bcrypt.
- Validation of incoming request data.
- Tenant-aware database constraints.
- Audit logging for relevant platform and tenant activities.
- Protection against unauthorized cross-tenant access.

---

**API Base Path:** `/api/v1`

**Backend Framework:** Go + Gin

**Database:** PostgreSQL

**Authentication:** JWT Bearer Token