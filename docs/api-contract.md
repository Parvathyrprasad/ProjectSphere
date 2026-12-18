# ProjectSphere - API Contract

Base path: `/api/v1`

> **Swagger UI:** http://localhost:8080/swagger/index.html
> **OpenAPI spec (JSON):** http://localhost:8080/swagger/doc.json

## Auth

| Method | Path | Roles | Notes |
|---|---|---|---|
| POST | /auth/login | public | **Implemented.** Body: `{email, password}` -> `{token, user}`. JWT HS256, 24h. 200 OK, or 401 invalid credentials, or 403 deactivated. |
| POST | /auth/logout | authenticated | TODO Phase 2 |
| GET | /auth/me | authenticated | Current user profile. TODO Phase 2 |

## Platform Admin (Super Admin)

| Method | Path | Roles | Notes |
|---|---|---|---|
| GET | /admin/tenants | SUPER_ADMIN | List tenants (search/filter/pagination). TODO |
| POST | /admin/tenants | SUPER_ADMIN | Register tenant. TODO |
| PATCH | /admin/tenants/:id/activate | SUPER_ADMIN | TODO |
| PATCH | /admin/tenants/:id/deactivate | SUPER_ADMIN | TODO |
| POST | /admin/support-grants | SUPER_ADMIN | **Implemented.** Body: `{tenant_id, granted_to, reason, expires_at (RFC3339)}` -> `{id}` 201. |
| GET | /admin/support-grants | SUPER_ADMIN | **Implemented.** Returns all grants. |
| POST | /admin/support-grants/:id/revoke | SUPER_ADMIN | **Implemented.** Sets `revoked_at`; returns `{status: "revoked"}`. |

## Tenant (Org Admin / Project Manager / Team Member)

| Method | Path | Roles | Notes |
|---|---|---|---|
| GET | /tenant/organization | ORG_ADMIN | Org profile. TODO |
| PATCH | /tenant/organization | ORG_ADMIN | TODO |
| GET | /tenant/users | ORG_ADMIN | List users. TODO |
| POST | /tenant/users | ORG_ADMIN | Create user. TODO |
| PATCH | /tenant/users/:id | ORG_ADMIN | Update role/status. TODO |
| GET | /tenant/projects | any tenant role | **Implemented (stub).** Returns `{tenant_id, projects: []}`. SUPER_ADMIN requires active support grant + `X-Tenant-Id` header; tenant roles use tenant_id from JWT. |
| POST | /tenant/projects | ORG_ADMIN, PROJECT_MANAGER | TODO |
| GET | /tenant/projects/:id | any tenant role | TODO |
| PATCH | /tenant/projects/:id | PROJECT_MANAGER, ORG_ADMIN | TODO |
| DELETE | /tenant/projects/:id | PROJECT_MANAGER, ORG_ADMIN | TODO |
| POST | /tenant/projects/:id/members | PROJECT_MANAGER | TODO |
| DELETE | /tenant/projects/:id/members/:userId | PROJECT_MANAGER | TODO |
| GET | /tenant/tasks | any tenant role | My tasks / all tasks. TODO |
| POST | /tenant/tasks | PROJECT_MANAGER | TODO |
| GET | /tenant/tasks/:id | any tenant role | TODO |
| PATCH | /tenant/tasks/:id | PROJECT_MANAGER, assignee | TODO |
| DELETE | /tenant/tasks/:id | PROJECT_MANAGER | TODO |
| GET | /tenant/tasks/:id/comments | any tenant role | TODO |
| POST | /tenant/tasks/:id/comments | any tenant role | TODO |
| POST | /tenant/tasks/:id/attachments | any tenant role | Multipart. TODO |
| GET | /tenant/attachments/:id/download | any tenant role | Authz check. TODO |
| GET | /tenant/notifications | any tenant role | TODO |
| PATCH | /tenant/notifications/:id/read | any tenant role | TODO |
| GET | /tenant/audit-logs | ORG_ADMIN | TODO |

## Health

| Method | Path | Roles | Notes |
|---|---|---|---|
| GET | /health | none | **Implemented.** Returns `{"db":"ok","status":"up"}` 200, or `{"db":"down","status":"degraded"}` 503. |

## Support Access

`SUPER_ADMIN` accessing `/tenant/*` must send `X-Tenant-Id: <tenant-uuid>` and hold an active
`support_access_grants` row where:

- `tenant_id == X-Tenant-Id`
- `granted_to == sub` (the SUPER_ADMIN user id)
- `revoked_at IS NULL`
- `expires_at > now()`

If no active grant -> **403**. Every granted access writes an `audit_logs` row
(`action: "support_access"`, `entity_type: "tenant"`).

Tenant roles (`ORG_ADMIN`, `PROJECT_MANAGER`, `TEAM_MEMBER`) pass through with
`tenant_id` taken from the JWT — no grant required.

## Common Responses

- 200/201/204 success
- 400 validation error (`{error: "..."}`)
- 401 missing/invalid token or invalid credentials
- 403 role mismatch, deactivated user, or missing support access grant (SUPER_ADMIN)
- 404 not found OR cross-tenant access (no existence disclosure)
- 409 conflict (duplicate email)
- 500 unexpected (logged with request id)

## TODO (Phase 2+)

- Exact request/response DTOs and validation rules for remaining endpoints
- Pagination query params (?page=&pageSize=&sort=&order=&q=)
- Rate limits and idempotency notes
- Refresh token rotation
- File upload size/type enforcement