# ProjectSphere

Multi-tenant SaaS platform for managing projects, teams, tasks, comments,
attachments, notifications and audit logs across isolated organizations.

## Project Overview

ProjectSphere lets multiple organizations share one application while keeping
each tenant's users and business data strictly isolated. Roles: `SUPER_ADMIN`,
`ORG_ADMIN`, `PROJECT_MANAGER`, `TEAM_MEMBER`.

## Tech Stack

| Layer | Technology |
|---|---|
| Frontend | Angular (standalone components, signals, SCSS, TypeScript) |
| Backend | Go 1.27, Gin, Ent ORM |
| Database | PostgreSQL 16 |
| Auth | JWT (claims: `sub`, `role`, `tenant_id`, `exp`), bcrypt |
| Infra | Docker, Docker Compose, GitHub Actions |

## Repository Structure

## Prerequisites

- Git
- Docker Desktop (with Compose v2)
- Go >= 1.22 (tested with 1.27.2)
- Node >= 20 (tested with 24.18.0), npm
- Angular CLI via `npx @angular/cli` (no global install needed)

## Environment Configuration

Copy `.env.example` to `.env` and adjust as needed. `.env` is gitignored.

| Variable | Default | Purpose |
|---|---|---|
| `POSTGRES_USER` | `postgres` | Postgres superuser for the container |
| `POSTGRES_PASSWORD` | `postgres` | Postgres password |
| `POSTGRES_DB` | `projectsphere` | Database name |
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5432/projectsphere?sslmode=disable` | Connection string used by the Go backend |
| `JWT_SECRET` | `change-me-in-production` | HMAC signing key for JWTs (change in real deployments) |
| `PORT` | `8080` | Backend HTTP listen port |
| `UPLOAD_DIR` | `./uploads` | Directory for uploaded attachments |
| `CORS_ORIGINS` | `http://localhost:4200` | Allowed origins (comma-separated) |

> Note: inside Docker Compose, the backend overrides `DATABASE_URL` to
> `postgres://postgres:postgres@postgres:5432/projectsphere?sslmode=disable`
> (service name `postgres`, not `localhost`). Host `go run ./cmd/server` uses
> the `.env` value with `localhost`.

## Quick Start

### 1. Start PostgreSQL

```powershell
docker compose up -d postgres
docker exec projectsphere-db psql -U postgres -d projectsphere -c "SELECT version();"

cd backend
go run ./cmd/server
```

In another terminal:

```powershell
curl.exe http://localhost:8080/api/v1/health
```

### 3. Frontend (host)

```powershell
cd frontend
npm install
npx.cmd ng serve
```

### 4. Or run the backend in Docker (recommended)

docker compose up -d --build
docker compose ps
curl.exe http://localhost:8080/api/v1/health
```

### 5. Seed demo data (idempotent)

```powershell
cd backend
go run ./cmd/seed
```

## Testing

### Backend
```powershell
cd backend
go build ./...
go test ./...
```

### Frontend

```powershell
cd frontend
npx.cmd ng build
npx.cmd ng test --watch=false
```

## Docker

```powershell
docker compose up -d --build
docker compose ps
curl.exe http://localhost:8080/api/v1/health
```

- Backend container: `projectsphere-backend`, non-root `uid=10001(app)`, host 8080 -> container 8080.
- Postgres container: `projectsphere-db`, `postgres:16-alpine`, host 5432.

## CI

GitHub Actions workflow at [`.github/workflows/ci.yml`](.github/workflows/ci.yml):

- backend: `go build ./...`, `go test ./...`
- frontend: `npm ci`, `npx ng build`, `npx ng test --watch=false`
- frontend: `npm ci`, `npx ng build`, `npx ng test --watch=false`
- compose: `docker compose config`

## Seed Credentials

Run `cd backend && go run ./cmd/seed` (idempotent):

| Role | Email | Password |
|---|---|---|
| SUPER_ADMIN | super@projectsphere.local | Admin@123 |
| ORG_ADMIN (acme) | admin@acme.local | Password@123 |
| PROJECT_MANAGER (acme) | pm@acme.local | Password@123 |
| TEAM_MEMBER (acme) | member@acme.local | Password@123 |
| ORG_ADMIN (globex) | admin@globex.local | Password@123 |
| PROJECT_MANAGER (globex) | pm@globex.local | Password@123 |
| TEAM_MEMBER (globex) | member@globex.local | Password@123 |

## API

- Base URL: `http://localhost:8080/api/v1`
- Health: `GET /api/v1/health` -> `{"db":"ok","status":"up"}`
- Login: `POST /api/v1/auth/login` -> `{token, user}` (JWT HS256, 24h)
- Overview: [`docs/api-contract.md`](docs/api-contract.md)
- Swagger UI: `http://localhost:8080/swagger/index.html`

## Architecture & Design

- [`docs/architecture.md`](docs/architecture.md)
- [`docs/erd.md`](docs/erd.md)
- [`docs/api-contract.md`](docs/api-contract.md)
- [`docs/erd.md`](docs/erd.md)
- [`docs/api-contract.md`](docs/api-contract.md)
- [`docs/api-contract.md`](docs/api-contract.md)

## License

MIT ? see [`LICENSE`](LICENSE).
