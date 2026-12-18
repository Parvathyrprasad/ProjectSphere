# ProjectSphere - Architecture

## System Overview

ProjectSphere is a multi-tenant SaaS platform. One Angular SPA serves both the
platform administration (Super Admin) and tenant workspaces (Org Admin, Project
Manager, Team Member). A single Go/Gin REST API serves all clients and enforces
authentication, RBAC and tenant isolation on every request.

## Component Flow
```mermaid
flowchart TD
    SPA["Angular SPA<br/>(standalone, signals, SCSS)"]
    subgraph Gin["Go + Gin HTTP API"]
        M1["Recovery"]
        M2["Logger"]
        M3["CORS"]
        M4["Auth (JWT verify)"]
        M5["RBAC (role check)"]
        M6["TenantContext (tenant_id from JWT)"]
        H["Handlers (validate, HTTP status)"]
        S["Services (rules, transactions)"]
        R["Repositories (Ent, tenant filter)"]
        D["DTOs / Response mapping"]
    end
    ENT["Ent ORM (generated)"]
    DB[("PostgreSQL 16")]
    SPA -->|"HTTPS JSON /api/v1"| M1
    M1 --> M2 --> M3 --> M4 --> M5 --> M6 --> H
    H --> D --> S --> R --> ENT --> DB
```

## Request Lifecycle

1. Recovery - recovers from panics, returns 500.
2. Logger - structured request log.
3. CORS - allow-list from CORS_ORIGINS.
4. Auth - parses Authorization: Bearer <jwt>; 401 on missing/invalid.
5. RBAC - checks route-required roles; 403 on mismatch.
6. TenantContext - copies tenant_id/sub/role from verified JWT into context.
   tenant_id is NEVER read from params/body.
7. Handlers - validate DTOs; map errors to 400/401/403/404/409/500.
8. Services - business rules; transactions for multi-entity writes.
9. Repositories - Ent queries scoped by tenant_id.
10. Ent -> PostgreSQL - parameterized queries.

## Security Model

- Single login endpoint serves all roles; frontend never chooses/changes tenant.
- JWT claims: sub (UUID), role (SUPER_ADMIN|ORG_ADMIN|PROJECT_MANAGER|TEAM_MEMBER),
  tenant_id (null only for SUPER_ADMIN), exp, iat.
- Tenant isolation: every tenant-owned table has tenant_id; queries filter by it.
  - Cross-tenant access -> 404
  - Wrong role -> 403
  - Missing/invalid token -> 401
  - Deactivated tenant/user -> 403
- SUPER_ADMIN does NOT get unrestricted tenant access. Requires an explicit
  support_access_grants row (granted_by, granted_to, tenant_id, reason,
  expires_at, revoked_at). Every such access goes to audit_logs.
- Passwords: bcrypt. File uploads: size/type allow-list, per-tenant storage,
  authz on download.

## Folder Structure

projectsphere/
  backend/  (cmd/server, cmd/seed, ent/schema, internal/{config,database,
             middleware,handler,service,repository,dto,response}, docs, uploads)
  frontend/ (src/app/{app.ts,app.html,app.scss,app.routes.ts,app.config.ts,
             features/{auth/login,super-admin,tenant}}, src/environments,
             src/styles/{_tokens,_mixins,_base}.scss)
  docs/     (architecture.md, erd.md, api-contract.md, screenshots/)
  docker-compose.yml
  .env.example
  .gitattributes
  .gitignore
  README.md
  LICENSE
