# ProjectSphere - API Contract (skeleton)

Base path: /api/v1

## Auth

| Method | Path | Roles | Notes |
|---|---|---|---|
| POST | /auth/login | public | Single login endpoint for all roles; returns JWT + user. TODO Phase 2 |
| POST | /auth/logout | authenticated | TODO Phase 2 |
| GET | /auth/me | authenticated | Current user profile. TODO Phase 2 |

## Platform Admin (Super Admin)

| Method | Path | Roles | Notes |
|---|---|---|---|
| GET | /admin/tenants | SUPER_ADMIN | List tenants (search/filter/pagination). TODO |
| POST | /admin/tenants | SUPER_ADMIN | Register tenant. TODO |
| PATCH | /admin/tenants/:id/activate | SUPER_ADMIN | TODO |
| PATCH | /admin/tenants/:id/deactivate | SUPER_ADMIN | TODO |
| POST | /admin/support-grants | SUPER_ADMIN | Grant support access. TODO |
| GET | /admin/support-grants | SUPER_ADMIN | List grants. TODO |

## Tenant (Org Admin / Project Manager / Team Member)

| Method | Path | Roles | Notes |
|---|---|---|---|
| GET | /tenant/organization | ORG_ADMIN | Org profile. TODO |
| PATCH | /tenant/organization | ORG_ADMIN | TODO |
| GET | /tenant/users | ORG_ADMIN | List users. TODO |
| POST | /tenant/users | ORG_ADMIN | Create user. TODO |
| PATCH | /tenant/users/:id | ORG_ADMIN | Update role/status. TODO |
| GET | /tenant/projects | any tenant role | TODO |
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

## Common Responses

- 200/201/204 success
- 400 validation error
- 401 missing/invalid token
- 403 role mismatch or deactivated tenant/user
- 404 not found OR cross-tenant access (no existence disclosure)
- 409 conflict (duplicate email)
- 500 unexpected (logged with request id)

## TODO (Phase 2+)

- Exact request/response DTOs and validation rules
- Pagination query params (?page=&pageSize=&sort=&order=&q=)
- OpenAPI/Swagger annotations (swag init into backend/docs/)
- Rate limits and idempotency notes
