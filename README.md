# ProjectSphere

Multi-tenant SaaS platform for managing projects, teams, tasks, comments,
attachments, notifications and audit logs across isolated organizations.

Status: Phase 0 scaffolding in progress. Sections marked TODO are filled in
as later tasks complete (T0.4-T0.9, then Phases 1+).

## Project Overview

ProjectSphere lets multiple organizations share one application while keeping
each tenant's users and business data strictly isolated. Roles: SUPER_ADMIN,
ORG_ADMIN, PROJECT_MANAGER, TEAM_MEMBER.

## Tech Stack

| Layer | Technology |
|---|---|
| Frontend | Angular (standalone components, signals, SCSS, TypeScript) |
| Backend | Go, Gin, Ent ORM |
| Database | PostgreSQL 16 |
| Auth | JWT (claims: sub, role, tenant_id, exp), bcrypt |
| Infra | Docker, Docker Compose, GitHub Actions / GitLab CI |

## Repository Structure

projectsphere/
  backend/          Go + Gin + Ent API
  frontend/         Angular SPA
  docs/             architecture.md, erd.md, api-contract.md, screenshots/
  docker-compose.yml
  .env.example
  .gitattributes
  .gitignore
  README.md

## Prerequisites

- Git
- Docker Desktop (with Compose v2)
- Go >= 1.22
- Node >= 20, npm
- Angular CLI via npx @angular/cli (no global install needed)

## Environment Configuration

Copy .env.example to .env and adjust as needed. .env is gitignored.

| Variable | Default | Purpose |
|---|---|---|
| POSTGRES_USER | postgres | Postgres superuser for the container |
| POSTGRES_PASSWORD | postgres | Postgres password |
| POSTGRES_DB | projectsphere | Database name |
| DATABASE_URL | postgres://postgres:postgres@localhost:5432/projectsphere?sslmode=disable | Connection string used by the Go backend |
| JWT_SECRET | change-me-in-production | HMAC signing key for JWTs (change in real deployments) |
| PORT | 8080 | Backend HTTP listen port |
| UPLOAD_DIR | ./uploads | Directory for uploaded attachments |
| CORS_ORIGINS | http://localhost:4200 | Allowed origins (comma-separated) |
| FRONTEND_API_URL | http://localhost:8080/api/v1 | API base URL used by the Angular app |

## Quick Start

1. Start PostgreSQL:
   docker compose up -d postgres
   docker exec projectsphere-db psql -U postgres -d projectsphere -c "SELECT version();"   # TODO T0.4

2. Run the backend:
   cd backend; go run ./cmd/server                                                        # TODO T0.6
   curl http://localhost:8080/api/v1/health                                               # TODO T0.6

3. Run the frontend:
   cd frontend; npm install; ng serve                                                     # TODO T0.7

## Testing

TODO - backend unit/integration tests, RBAC/tenant-isolation security tests,
Angular component/form tests, E2E workflow. (See Phase 2+.)

## Docker

TODO - full docker-compose.yml with postgres + backend + frontend. (See T0.4/T0.6.)

## CI

TODO - GitHub Actions or GitLab CI pipeline (build, test, lint). (See Phase 2+.)

## Seed Credentials

TODO - Super Admin + per-tenant Org Admin / Project Manager / Team Member.
(See Phase 1 seed task.)

