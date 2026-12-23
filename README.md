# ProjectSphere

A multi-tenant SaaS platform for managing organizations, users, projects, tasks, comments, attachments, notifications, and audit logs with tenant-level data isolation.

## Project Overview

ProjectSphere allows multiple organizations to use one application while keeping their business data isolated.

The platform supports four roles:

- `SUPER_ADMIN` — platform-level administration and controlled support access.
- `ORG_ADMIN` — organization and user administration.
- `PROJECT_MANAGER` — project and task management.
- `TEAM_MEMBER` — access to permitted project and task information.

Authentication uses JWTs, and passwords are stored using bcrypt hashing.

## Tech Stack

| Layer | Technology |
|---|---|
| Frontend | Angular, TypeScript, standalone components, Signals, SCSS |
| Backend | Go 1.27, Gin |
| ORM | Ent |
| Database | PostgreSQL 16 |
| Authentication | JWT and bcrypt |
| Containerization | Docker and Docker Compose |
| Reverse proxy | Nginx |
| CI/CD | GitHub Actions |
| Frontend tests | Angular test runner and Vitest |
| Backend tests | Go testing and httptest |

## Repository Structure

```text
ProjectSphere/
├── .github/
│   └── workflows/
│       └── ci.yml
├── backend/
│   ├── cmd/
│   │   ├── migrate/
│   │   ├── seed/
│   │   └── server/
│   ├── docs/
│   ├── ent/
│   │   └── schema/
│   ├── internal/
│   │   ├── config/
│   │   ├── dto/
│   │   ├── handler/
│   │   ├── middleware/
│   │   ├── repository/
│   │   ├── response/
│   │   └── service/
│   ├── migrations/
│   ├── Dockerfile
│   └── go.mod
├── docs/
│   ├── api-contract.md
│   ├── architecture.md
│   └── erd.md
├── frontend/
│   ├── src/
│   │   └── app/
│   │       ├── core/
│   │       ├── features/
│   │       └── shared/
│   ├── Dockerfile
│   ├── nginx.conf
│   ├── package.json
│   └── angular.json
├── docker-compose.yml
├── .env.example
├── .gitignore
└── README.md
```

## Prerequisites

- Git
- Docker Desktop with Docker Compose v2
- Go 1.27.2
- Node.js 24 and npm
- PowerShell on Windows, or an equivalent terminal

## Environment Configuration

Create the local environment file only when it does not already exist:

```powershell
if (-not (Test-Path .\.env)) {
    Copy-Item .\.env.example .\.env
}
```

Update `.env` with appropriate local values.

| Variable | Example default | Purpose |
|---|---|---|
| `POSTGRES_USER` | `postgres` | PostgreSQL username |
| `POSTGRES_PASSWORD` | `postgres` | PostgreSQL password |
| `POSTGRES_DB` | `projectsphere` | Application database |
| `DATABASE_URL` | `postgres://postgres:postgres@localhost:5432/projectsphere?sslmode=disable` | Backend database connection |
| `JWT_SECRET` | `change-me-in-production` | JWT signing secret |
| `PORT` | `8080` | Backend HTTP port |
| `UPLOAD_DIR` | `./uploads` | Attachment upload directory |
| `CORS_ORIGINS` | `http://localhost:4200` | Allowed frontend origins |

Change the example JWT secret and database password before using the application outside a local development environment.

The backend uses `localhost` in the host-based development configuration. Inside Docker Compose, the backend connects to PostgreSQL using the Compose service name `postgres`.

## Database Setup and Migrations

ProjectSphere uses SQL migrations to create and maintain its PostgreSQL database schema.

All migration files are maintained under `backend/migrations/`.

### Migration Files

| Migration | Purpose |
|---|---|
| `000000_initial_schema.sql` | Initial database schema for fresh installations. |
| `000001_align_existing_schema.sql` | Aligns existing tables and columns with application schemas. |
| `000002_enforce_tenant_integrity.sql` | Enforces tenant-aware relationships and constraints. |
| `000003_add_tenant_indexes.sql` | Adds indexes for tenant-scoped queries. |
| `000004_create_platform_settings.sql` | Creates and initializes global platform settings. |

### Fresh Database Setup

For a new, empty PostgreSQL database:

1. Create a database named `projectsphere`.
2. Ensure PostgreSQL is running.
3. Configure the `DATABASE_URL` environment variable.
4. Run the migration command.

The initial baseline migration creates the starting database schema.
The subsequent migrations apply the required schema changes.

### Existing Database Compatibility

The migration runner includes safety checks for existing databases.

- It verifies that the target database is named `projectsphere`.
- It checks existing application tables and migration history.
- It refuses to initialize an existing database that contains application tables without migration history.
- It can adopt the initial baseline for a compatible legacy database when the four legacy migrations are recorded and all required final tables are present.
- Baseline adoption records the migration without executing its SQL against the existing database.

Always back up an existing database before running migrations.

### Run Database Migrations

The migration runner is located at:

`backend/cmd/migrate/main.go`

From the repository root, run:

```powershell
$env:DATABASE_URL = "postgres://postgres:postgres@localhost:5432/projectsphere?sslmode=disable"

Push-Location .\backend
try {
    go run ./cmd/migrate
}
finally {
    Pop-Location
}
```

Replace the connection string with the credentials and connection details for your database.

The migration runner:

- Loads SQL migration files in alphabetical order.
- Verifies the target database.
- Uses a PostgreSQL advisory lock.
- Tracks successful migrations in `schema_migrations`.
- Executes each migration transactionally.
- Skips migrations that have already been applied.

Set `DATABASE_URL` explicitly as shown above. The migration runner loads `.env` relative to its working directory, which is `backend` when using the command above.

The API server does not automatically execute database migrations during startup. Run migrations separately before starting the application.

### Seed Demo Data

After database migrations have completed successfully:

```powershell
Push-Location .\backend
try {
    go run ./cmd/seed
}
finally {
    Pop-Location
}
```

The seed command creates or reuses development/demo organizations,
users, projects, memberships, tasks, and related sample records.

## Quick Start

### Option A: Run all services using Docker Compose

From the repository root:

```powershell
docker compose up -d --build
docker compose ps
```

Application URLs:

| Service | URL |
|---|---|
| Angular frontend | http://localhost:4200 |
| Go backend | http://localhost:8080 |
| Backend health | http://localhost:8080/api/v1/health |
| Swagger UI | http://localhost:8080/swagger/index.html |
| PostgreSQL | localhost:5432 |

The PostgreSQL health check runs before the backend starts. The frontend waits for the backend health check.

The frontend is built using a multi-stage Node.js Docker build and served through Nginx. Nginx is configured with an Angular SPA fallback so application routes can be opened directly.

The backend image uses a multi-stage Go build and runs as a non-root application user.

### Option B: Run frontend and backend on the host

Start PostgreSQL:

```powershell
docker compose up -d postgres
```

In a backend terminal:

```powershell
cd backend
go run ./cmd/server
```

In a separate frontend terminal:

```powershell
cd frontend
npm ci
npm start
```

The frontend development server uses port `4200`, and the backend uses port `8080`.

This option assumes the database already has the compatible ProjectSphere schema and required migrations applied.

## Demo Credentials

Run the seed command before using these accounts.

| Role | Organization | Email | Password |
|---|---|---|---|
| SUPER_ADMIN | Platform | `super@projectsphere.local` | `Admin@123` |
| ORG_ADMIN | Acme | `admin@acme.local` | `Password@123` |
| PROJECT_MANAGER | Acme | `pm@acme.local` | `Password@123` |
| TEAM_MEMBER | Acme | `member@acme.local` | `Password@123` |
| ORG_ADMIN | Globex | `admin@globex.local` | `Password@123` |
| PROJECT_MANAGER | Globex | `pm@globex.local` | `Password@123` |
| TEAM_MEMBER | Globex | `member@globex.local` | `Password@123` |

These are development demo credentials. Do not reuse them in production.

## API

Base URL:

```text
http://localhost:8080/api/v1
```

Important endpoints include:

| Method | Endpoint | Purpose |
|---|---|---|
| `POST` | `/auth/login` | Authenticate and receive a JWT |
| `GET` | `/auth/me` | Retrieve the authenticated user |
| `GET` | `/health` | Check backend and database health |
| `GET` | `/projects` | List tenant projects |
| `POST` | `/projects` | Create a project |
| `GET` | `/tasks` | List tenant tasks |
| `POST` | `/tasks` | Create a task |
| `PUT` | `/tasks/:id` | Update a task |
| `DELETE` | `/tasks/:id` | Delete a task |

The API uses authenticated user and tenant information from verified JWT-backed middleware context. Tenant identifiers supplied by clients are not trusted as a substitute for authenticated tenant identity.

Super Admin tenant support access requires an explicit tenant header and a valid support access grant.

Additional API details:

- API contract: [docs/api-contract.md](docs/api-contract.md)
- Swagger UI: [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

## Testing

### Backend tests

From the backend directory:

```powershell
cd backend
go build ./...
go test ./... -count=1
```

The PostgreSQL integration tests use an isolated database named `projectsphere_test`.

Set `PROJECTSPHERE_TEST_DATABASE_URL` before running the integration tests. The test helper verifies the connected database name before creating its schema or truncating test tables.

Example for a local PostgreSQL test database:

```powershell
$env:PROJECTSPHERE_TEST_DATABASE_URL = "postgres://postgres:postgres@localhost:5432/projectsphere_test?sslmode=disable"

go test ./... -count=1 -v
```

Create the `projectsphere_test` database separately if it does not already exist. Never point this variable at the development or production database.

Backend coverage includes:

- Project and task CRUD integration tests.
- Cross-tenant project and task read, update, and delete restrictions.
- Role-based access control checks.
- Super Admin support-access restrictions.
- Login and request validation.
- Project and task service validation.
- JWT and authentication middleware tests.
- End-to-end API workflow testing.

The workflow integration test covers:

```text
Login
  → Create Project
  → Add Project Member
  → Create Task
  → Assign Member
  → Update Task Status
```

It uses the real authentication, project, and task handlers with PostgreSQL. It is an API-level integration workflow, not browser automation.

### Frontend tests

From the frontend directory:

```powershell
cd frontend
npm ci
npx ng test --watch=false
npm run build
```

Frontend test coverage includes:

- Login form validation and submission.
- Authentication guard redirects and token verification.
- Reusable data-table rendering.
- Search and sorting.
- Empty-state handling.
- Row actions and disabled actions.
- Existing application and tenant-home tests.

The current frontend test suite contains 22 tests across 5 test files.

## Docker Commands

Build the images:

```powershell
docker compose build
```

Start all services:

```powershell
docker compose up -d
```

Check service status:

```powershell
docker compose ps
```

View logs:

```powershell
docker compose logs --tail 100 backend frontend
```

Check backend health:

```powershell
curl.exe http://localhost:8080/api/v1/health
```

Check frontend:

```powershell
curl.exe -I http://localhost:4200
```

Stop services without deleting the PostgreSQL data volume:

```powershell
docker compose down
```

Do not use `docker compose down -v` unless intentionally deleting the database volume.

## GitHub Actions CI

The workflow is located at:

[.github/workflows/ci.yml](.github/workflows/ci.yml)

It runs on pushes and pull requests targeting `main`.

The workflow contains three jobs:

### Backend

- Sets up Go.
- Starts a PostgreSQL 16 service for integration tests.
- Builds the Go backend.
- Runs unit and PostgreSQL-backed integration tests against `projectsphere_test`.

### Frontend

- Sets up Node.js 24.
- Installs dependencies using `npm ci`.
- Builds the Angular production application.
- Runs the Angular unit tests.

### Docker

- Prepares a Compose environment from `.env.example`.
- Validates the Docker Compose configuration.
- Builds the backend and frontend images.

No production database or application credentials are required by the CI workflow.

## Architecture and Design

See the project documentation:

- [Architecture](docs/architecture.md)
- [Entity Relationship Diagram](docs/erd.md)
- [API Contract](docs/api-contract.md)

The backend is organized into handlers, services, repositories, middleware, DTOs, and Ent-generated database models.

The frontend is organized into core services, guards, interceptors, feature modules, shared components, and application layouts.

Tenant isolation is enforced through authenticated tenant context, tenant-scoped repository operations, authorization middleware, and database integrity constraints.

## License

MIT License. See [LICENSE](LICENSE).


## Screenshots

View the application screenshots here:

[ProjectSphere Application Screenshots](docs/screenshots/)

## Demo Video

Watch the complete application demonstration:

[ProjectSphere Demo Video](docs/demo-video/Demo.mp4)