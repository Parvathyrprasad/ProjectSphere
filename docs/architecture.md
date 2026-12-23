
# ProjectSphere - System Architecture

## 1. System Overview

ProjectSphere is a multi-tenant SaaS application designed to manage
organizations, users, projects, tasks, and team activities through a
centralized platform.

The application uses an Angular frontend, a Go backend built with Gin,
and PostgreSQL as its relational database.

A single Angular application provides two main workspaces:

- Super Admin workspace for platform administration.
- Tenant workspace for organization-level project and team management.

The backend provides REST APIs and enforces authentication, role-based
authorization, and tenant-level data isolation.

## 2. Technology Stack

| Layer | Technology |
|---|---|
| Frontend | Angular, TypeScript, SCSS |
| Frontend Architecture | Standalone Components, Angular Router, lazy loading |
| State and UI | Angular Signals, RxJS |
| Backend | Go, Gin |
| ORM | Ent |
| Database | PostgreSQL 16 |
| Authentication | JWT |
| Password Security | bcrypt |
| API Documentation | Swagger |
| Containerization | Docker and Docker Compose |
| Frontend Web Server | Nginx |
| Backend Testing | Go testing, httptest |
| Frontend Testing | Angular unit tests, Playwright E2E |
| CI/CD | GitHub Actions |

## 3. Application Architecture

```mermaid
flowchart TB
    Browser["User Browser"]

    subgraph Frontend["Angular Frontend"]
        SPA["Angular SPA"]
        Router["Angular Router"]
        Guard["Authentication Guard"]
        Interceptor["HTTP Interceptor"]

        subgraph Features["Feature Modules"]
            Login["Authentication"]
            Admin["Super Admin Workspace"]
            Tenant["Tenant Workspace"]
        end

        Shared["Shared Components"]
        Core["Core Services and Models"]
    end

    subgraph Backend["Go + Gin REST API"]
        Global["Recovery - Request Logger - CORS"]
        RouterAPI["API Router /api/v1"]

        Auth["JWT Authentication"]
        Support["Support Access Validation"]
        RBAC["Role-Based Authorization"]

        Handlers["HTTP Handlers"]
        Services["Business Services"]
        Repositories["Repositories"]
        DTO["Request and Response DTOs"]
    end

    subgraph Persistence["Data Layer"]
        Ent["Ent ORM"]
        SQL["SQL Database Connection"]
        DB[("PostgreSQL")]
    end

    Migrations["Migration Runner"]
    Seed["Seed Command"]
    Swagger["Swagger API Documentation"]

    Browser --> SPA
    SPA --> Router
    Router --> Guard
    Guard --> Login
    Guard --> Admin
    Guard --> Tenant
    SPA --> Shared
    SPA --> Core
    Core --> Interceptor

    Interceptor -->|"REST API requests"| Global
    Global --> RouterAPI
    RouterAPI --> Auth
    Auth --> Support
    Support --> RBAC
    RBAC --> Handlers

    Handlers --> DTO
    Handlers --> Services
    Services --> Repositories
    Repositories --> Ent
    Ent --> DB

    Handlers --> SQL
    SQL --> DB

    Migrations --> DB
    Seed --> DB
    Swagger --> RouterAPI
```

## 4. Frontend Architecture

The frontend is developed using Angular and follows a feature-based
organization.

### Core

The core directory contains application-wide functionality:

- Authentication guards.
- HTTP interceptors.
- Application models.
- Authentication and other shared services.

### Features

The application is organized into three major feature areas.

**Authentication**

- Login page.
- Authentication flow.

**Super Admin Workspace**

- Tenant management.
- Platform settings.
- Platform activity and audit logs.

**Tenant Workspace**

- Dashboard.
- Project management.
- Task management.
- User management.
- Notifications.
- Tenant audit logs.

### Shared Components

Common UI components are maintained separately and reused throughout
the application.

Examples include:

- Data table.
- Confirmation dialog.
- Empty state.
- Loading skeleton.
- Status badge.
- Toast notification.

### Frontend Routing and Access Control

The main routes are:

| Route | Access |
|---|---|
| `/login` | Public |
| `/admin` | SUPER_ADMIN |
| `/app` | ORG_ADMIN, PROJECT_MANAGER, TEAM_MEMBER |

The application uses:

- Angular Router for navigation.
- Lazy-loaded routes for feature areas.
- `authGuard` to protect authenticated workspaces.
- HTTP interceptors for API request handling.

The Super Admin and tenant workspaces use role-based route protection.

## 5. Backend Architecture

The backend is developed using Go and the Gin framework.

The backend follows a layered structure to separate HTTP handling,
business logic, data access, and request/response definitions.

### Main Backend Layers

**Handlers**

The handler layer receives HTTP requests, validates input,
calls the appropriate application logic, and returns HTTP responses.

Examples:

- Authentication handler.
- Tenant handler.
- Project handler.
- Task handler.
- User handler.
- Notification handler.
- Audit handler.
- Dashboard handler.
- Platform settings handler.

**Services**

The service layer contains application business logic and coordinates
operations between handlers and repositories.

**Repositories**

The repository layer performs database operations using Ent ORM.

It provides data access for entities such as tenants, users, projects,
tasks, comments, attachments, notifications, and audit logs.

**DTOs**

Data Transfer Objects define request and response structures used
by the API.

**Middleware**

The middleware layer contains:

- Authentication middleware.
- CORS middleware.
- Request logging middleware.
- Support access middleware.

**Response Helpers**

Centralized response helpers are used for consistent API responses.

### Backend Entry Points

| Command | Responsibility |
|---|---|
| `cmd/server/main.go` | Starts the Gin API server. |
| `cmd/migrate/main.go` | Runs database migrations. |
| `cmd/seed/main.go` | Initializes development/demo data. |

## 6. API Request Lifecycle

The backend applies middleware at two levels.

### Global Middleware

The Gin router is initialized with:

1. Gin Recovery - handles panics in request processing.
2. RequestLogger - records incoming requests.
3. CORS - handles configured cross-origin requests.

### Protected Route Middleware

Protected route groups apply the relevant security middleware.

The common authorization flow is:

1. Authentication middleware validates the JWT.
2. Support Access middleware validates explicitly granted Super Admin
   access where required.
3. Role middleware verifies the user's permitted role.
4. The request reaches the relevant handler.
5. The handler invokes the service and repository layers where applicable.
6. Data is retrieved or updated in PostgreSQL.
7. A structured API response is returned.

Not all routes use the same middleware combination.
Public login, health, and Swagger routes have their own access rules.

## 7. Authentication and Authorization

ProjectSphere uses JWT-based authentication.

### Authentication

- Users authenticate through the login endpoint.
- The backend validates credentials.
- Passwords are stored as bcrypt hashes.
- Successful authentication provides a JWT.
- Protected API requests require a valid bearer token.

### User Roles

The application supports four primary roles:

| Role | Responsibility |
|---|---|
| SUPER_ADMIN | Platform administration and tenant management. |
| ORG_ADMIN | Organization and user administration. |
| PROJECT_MANAGER | Project and task management. |
| TEAM_MEMBER | Access to assigned and permitted project/task functionality. |

### Role-Based Authorization

The backend checks the user's role before granting access to
protected operations.

The frontend also uses route guards to restrict access to the
appropriate workspace.

Backend authorization remains responsible for enforcing access
to API operations.

## 8. Multi-Tenant Data Isolation

ProjectSphere supports multiple organizations using a shared application
and database.

Each tenant-owned record is associated with its organization through
`tenant_id`.

The backend uses the authenticated user's tenant context when performing
tenant-specific operations.

Important isolation rules:

- Users cannot access another tenant's protected records.
- Project, task, comment, attachment, and notification operations are
  restricted to the authorized tenant.
- Database constraints enforce tenant-aware relationships.
- Composite foreign keys protect relationships between records belonging
  to different entities.
- Cross-tenant object access is restricted.

### Super Admin Support Access

Super Admin support access is explicitly controlled.

The application uses support access grants that contain:

- Tenant identifier.
- Granting user.
- Receiving user.
- Reason for access.
- Expiration date.
- Revocation information.

The Support Access middleware validates the relevant grant before
allowing authorized tenant access.

Support access activity is recorded through audit logging.

## 9. Database Architecture

ProjectSphere uses PostgreSQL as its persistent relational database.

Ent ORM is used for the application's primary entity schemas and
database operations.

The main database entities include:

- Tenants.
- Users.
- Projects.
- Project Members.
- Tasks.
- Task Comments.
- Task Attachments.
- Notifications.
- Audit Logs.
- Support Access Grants.

The `platform_settings` table stores global platform configuration
and is accessed through the platform settings handler.

### Database Migrations

Database schema changes are managed separately through
`backend/cmd/migrate`.

The migration sequence is:

| Migration | Purpose |
|---|---|
| `000000_initial_schema.sql` | Initial database schema for fresh installations. |
| `000001_align_existing_schema.sql` | Aligns existing database structures with application schemas. |
| `000002_enforce_tenant_integrity.sql` | Enforces tenant-aware relationships and constraints. |
| `000003_add_tenant_indexes.sql` | Adds indexes for tenant-scoped queries. |
| `000004_create_platform_settings.sql` | Creates platform-wide configuration storage. |

The application server does not automatically execute schema migrations
during startup.

### Seed Data

The seed command is maintained separately under:

`backend/cmd/seed`

It initializes development/demo organizations and associated records.

## 10. API Documentation

The backend provides Swagger documentation.

When the backend server is running, the documentation is available at:

- Swagger UI: `http://localhost:8080/swagger/index.html`
- OpenAPI JSON: `http://localhost:8080/swagger/doc.json`

The REST API uses the `/api/v1` base path.

Important API groups include:

- Authentication.
- Platform administration.
- Tenant management.
- Projects.
- Users.
- Tasks.
- Task comments.
- Task attachments.
- Notifications.
- Audit logs.
- Dashboard.

## 11. Docker Architecture

Docker Compose manages the three main application services.

```mermaid
flowchart TB
    User["Browser"]
    Frontend["Frontend Container<br/>Angular + Nginx<br/>Port 4200"]
    Backend["Backend Container<br/>Go + Gin<br/>Port 8080"]
    Database[("PostgreSQL Container<br/>Port 5432")]

    User --> Frontend
    Frontend -->|"API Requests"| Backend
    Backend --> Database
```

### Docker Services

| Service | Technology | Purpose |
|---|---|---|
| `frontend` | Nginx | Serves the Angular production build. |
| `backend` | Go + Gin | Runs the REST API. |
| `postgres` | PostgreSQL 16 | Stores application data. |

Docker Compose provides:

- Service orchestration.
- Environment variable configuration.
- Persistent PostgreSQL volume.
- Service health checks.
- Container networking.
- Dependency ordering.

The backend Dockerfile uses a multi-stage build.
The final runtime image runs the application using a non-root user.

The frontend Dockerfile builds the Angular application and serves
the production output using Nginx.

## 12. Continuous Integration

GitHub Actions runs the CI workflow when changes are pushed to `main`
or when a pull request targets `main`.

The workflow contains three jobs.

### Backend Job

- Starts a PostgreSQL test service.
- Sets up the Go environment.
- Builds the backend.
- Runs backend unit and integration tests.

### Frontend Job

- Sets up Node.js.
- Installs dependencies using `npm ci`.
- Builds the Angular application.
- Runs Angular unit tests.
- Installs Playwright Chromium.
- Runs browser-based E2E tests.

### Docker Job

- Prepares the environment using `.env.example`.
- Validates Docker Compose configuration.
- Builds backend and frontend Docker images.

The CI workflow helps verify code changes before merging them into
the main branch.

## 13. Repository Structure

```text
ProjectSphere/
|
|-- backend/
|   |-- cmd/
|   |   |-- server/
|   |   |-- migrate/
|   |   |-- seed/
|   |
|   |-- ent/
|   |   |-- schema/
|   |   |-- generated Ent client files
|   |
|   |-- internal/
|   |   |-- config/
|   |   |-- dto/
|   |   |-- handler/
|   |   |-- middleware/
|   |   |-- repository/
|   |   |-- response/
|   |   |-- service/
|   |
|   |-- migrations/
|   |-- Dockerfile
|   |-- go.mod
|   |-- go.sum
|
|-- frontend/
|   |-- src/
|   |   |-- app/
|   |   |   |-- core/
|   |   |   |-- features/
|   |   |   |   |-- auth/
|   |   |   |   |-- super-admin/
|   |   |   |   |-- tenant/
|   |   |   |-- shared/
|   |
|   |-- Dockerfile
|   |-- nginx.conf
|   |-- package.json
|
|-- docs/
|   |-- architecture.md
|   |-- erd.md
|   |-- api-contract.md
|   |-- screenshots/
|
|-- .github/
|   |-- workflows/
|       |-- ci.yml
|
|-- docker-compose.yml
|-- .env.example
|-- README.md
```

## 14. Design Principles

The ProjectSphere architecture follows these principles:

- Separation of frontend and backend responsibilities.
- Layered backend organization.
- Reusable frontend components.
- JWT-based authentication.
- Role-based access control.
- Tenant-level data isolation.
- Explicit Super Admin support authorization.
- Centralized database migration management.
- Automated testing and CI validation.
- Containerized application deployment.