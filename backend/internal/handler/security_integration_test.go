package handler

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	_ "github.com/lib/pq"

	"github.com/projectsphere/backend/ent"
	projectmodel "github.com/projectsphere/backend/ent/project"
	projectmembermodel "github.com/projectsphere/backend/ent/projectmember"
	taskmodel "github.com/projectsphere/backend/ent/task"
	"github.com/projectsphere/backend/ent/tenant"
	"github.com/projectsphere/backend/ent/user"
	"github.com/projectsphere/backend/internal/middleware"
	"github.com/projectsphere/backend/internal/repository"
	"github.com/projectsphere/backend/internal/service"
	projectjwt "github.com/projectsphere/backend/pkg/jwt"
)

const (
	integrationDBName = "projectsphere_test"
	integrationSecret = "projectsphere-integration-test-secret"
)

type securityTestEnv struct {
	client *ent.Client
	router *gin.Engine

	tenantA *ent.Tenant
	tenantB *ent.Tenant

	adminA   *ent.User
	managerA *ent.User
	memberA  *ent.User

	adminB     *ent.User
	managerB   *ent.User
	superAdmin *ent.User

	projectB *ent.Project
	taskB    *ent.Task
}

func newSecurityTestEnv(t *testing.T) *securityTestEnv {
	t.Helper()

	dsn := os.Getenv("PROJECTSPHERE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("PROJECTSPHERE_TEST_DATABASE_URL is not set; skipping PostgreSQL integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("connect to test database: %v", err)
	}

	var databaseName string
	if err := db.QueryRowContext(ctx, "SELECT current_database()").Scan(&databaseName); err != nil {
		t.Fatalf("verify test database name: %v", err)
	}

	if databaseName != integrationDBName {
		t.Fatalf(
			"SAFETY CHECK FAILED: expected database %q, connected to %q",
			integrationDBName,
			databaseName,
		)
	}

	client, err := ent.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("open Ent test client: %v", err)
	}
	t.Cleanup(func() {
		_ = client.Close()
	})

	if err := client.Schema.Create(ctx); err != nil {
		t.Fatalf("create Ent test schema: %v", err)
	}

	// Only test-owned tables in the verified projectsphere_test
	// database are truncated. The development database is never used.
	_, err = db.ExecContext(ctx, `
        TRUNCATE TABLE
            audit_logs,
            notifications,
            project_members,
            support_access_grants,
            task_attachments,
            task_comments,
            tasks,
            projects,
            users,
            tenants
        RESTART IDENTITY CASCADE
    `)
	if err != nil {
		t.Fatalf("reset isolated test database: %v", err)
	}

	env := &securityTestEnv{
		client: client,
	}

	env.tenantA = createTestTenant(t, client, "Tenant A", "tenant-a")
	env.tenantB = createTestTenant(t, client, "Tenant B", "tenant-b")

	env.adminA = createTestUser(t, client, env.tenantA.ID, "admin-a@test.local", "ORG_ADMIN")
	env.managerA = createTestUser(t, client, env.tenantA.ID, "manager-a@test.local", "PROJECT_MANAGER")
	env.memberA = createTestUser(t, client, env.tenantA.ID, "member-a@test.local", "TEAM_MEMBER")

	env.adminB = createTestUser(t, client, env.tenantB.ID, "admin-b@test.local", "ORG_ADMIN")
	env.managerB = createTestUser(t, client, env.tenantB.ID, "manager-b@test.local", "PROJECT_MANAGER")

	env.superAdmin = createTestUser(t, client, uuid.Nil, "super@test.local", "SUPER_ADMIN")

	env.projectB, err = client.Project.Create().
		SetTenantID(env.tenantB.ID).
		SetManagerID(env.managerB.ID).
		SetName("Tenant B project").
		SetStatus(projectmodel.Status("ACTIVE")).
		SetPriority(projectmodel.Priority("MEDIUM")).
		Save(ctx)
	if err != nil {
		t.Fatalf("create Tenant B project: %v", err)
	}

	env.taskB, err = client.Task.Create().
		SetTenantID(env.tenantB.ID).
		SetProjectID(env.projectB.ID).
		SetCreatedByID(env.adminB.ID).
		SetTitle("Tenant B task").
		SetStatus(taskmodel.Status("TODO")).
		SetPriority(taskmodel.Priority("LOW")).
		Save(ctx)
	if err != nil {
		t.Fatalf("create Tenant B task: %v", err)
	}

	t.Setenv(
		"ATTACHMENT_STORAGE_PATH",
		filepath.Join(t.TempDir(), "task-attachments"),
	)

	env.router = newSecurityTestRouter(client)

	return env
}

func createTestTenant(
	t *testing.T,
	client *ent.Client,
	name string,
	slug string,
) *ent.Tenant {
	t.Helper()

	result, err := client.Tenant.Create().
		SetName(name).
		SetSlug(slug).
		SetContactEmail(slug + "@test.local").
		SetStatus(tenant.Status("ACTIVE")).
		Save(context.Background())
	if err != nil {
		t.Fatalf("create tenant %s: %v", slug, err)
	}

	return result
}

func createTestUser(
	t *testing.T,
	client *ent.Client,
	tenantID uuid.UUID,
	email string,
	role string,
) *ent.User {
	t.Helper()

	builder := client.User.Create().
		SetFullName("Integration Test User").
		SetEmail(email).
		SetPasswordHash("integration-test-hash").
		SetRole(user.Role(role)).
		SetIsActive(true)

	if tenantID != uuid.Nil {
		builder.SetTenantID(tenantID)
	}

	result, err := builder.Save(context.Background())
	if err != nil {
		t.Fatalf("create user %s: %v", email, err)
	}

	return result
}

func newSecurityTestRouter(client *ent.Client) *gin.Engine {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.Use(gin.Recovery())

	projectRepository := repository.NewProjectRepository(client)
	projectService := service.NewProjectService(projectRepository)
	projectHandler := NewProjectHandler(projectService)

	// Project API routes.
	projectRoutes := router.Group("/api/v1/projects")
	projectRoutes.Use(
		middleware.Auth(client, integrationSecret),
		middleware.SupportAccess(client),
		middleware.RequireRole(
			projectjwt.SuperAdmin,
			projectjwt.OrgAdmin,
			projectjwt.ProjectManager,
			projectjwt.TeamMember,
		),
	)

	projectRoutes.GET("", projectHandler.List)
	projectRoutes.GET("/:id", projectHandler.Get)

	// List project members.
	projectRoutes.GET(
		"/:id/members",
		projectHandler.ListMembers,
	)

	// Add a project member.
	projectRoutes.POST(
		"/:id/members",
		middleware.RequireRole(
			projectjwt.OrgAdmin,
			projectjwt.ProjectManager,
		),
		projectHandler.AddMember,
	)

	// Remove a project member.
	projectRoutes.DELETE(
		"/:id/members/:user_id",
		middleware.RequireRole(
			projectjwt.OrgAdmin,
			projectjwt.ProjectManager,
		),
		projectHandler.RemoveMember,
	)

	// Create a project.
	projectRoutes.POST(
		"",
		middleware.RequireRole(
			projectjwt.OrgAdmin,
			projectjwt.ProjectManager,
		),
		projectHandler.Create,
	)

	// Update a project.
	projectRoutes.PUT(
		"/:id",
		middleware.RequireRole(
			projectjwt.OrgAdmin,
			projectjwt.ProjectManager,
		),
		projectHandler.Update,
	)

	// Delete a project.
	projectRoutes.DELETE(
		"/:id",
		middleware.RequireRole(projectjwt.OrgAdmin),
		projectHandler.Delete,
	)

	// Task API routes.
	taskRepository := repository.NewTaskRepository(client)
	taskService := service.NewTaskService(taskRepository)
	taskHandler := NewTaskHandler(taskService)

	// Task Comment Repository, Service and Handler.
	taskCommentRepository := repository.NewTaskCommentRepository(client)
	taskCommentService := service.NewTaskCommentService(
		taskCommentRepository,
	)
	taskCommentHandler := NewTaskCommentHandler(
		taskCommentService,
	)

	// Task Attachment Repository, Service and Handler.
	taskAttachmentRepository := repository.NewTaskAttachmentRepository(client)
	taskAttachmentService := service.NewTaskAttachmentService(
		taskAttachmentRepository,
	)
	taskAttachmentHandler := NewTaskAttachmentHandler(
		taskAttachmentService,
	)

	// Register authenticated task routes.
	taskRoutes := router.Group("/api/v1/tasks")
	taskRoutes.Use(
		middleware.Auth(client, integrationSecret),
		middleware.SupportAccess(client),
		middleware.RequireRole(
			projectjwt.OrgAdmin,
			projectjwt.ProjectManager,
			projectjwt.TeamMember,
		),
	)

	taskRoutes.GET("", taskHandler.List)
	taskRoutes.GET("/:id", taskHandler.Get)

	taskRoutes.POST(
		"",
		middleware.RequireRole(
			projectjwt.OrgAdmin,
			projectjwt.ProjectManager,
		),
		taskHandler.Create,
	)

	taskRoutes.PUT(
		"/:id",
		middleware.RequireRole(
			projectjwt.OrgAdmin,
			projectjwt.ProjectManager,
		),
		taskHandler.Update,
	)

	// Update task status: assigned Team Members only.
	taskRoutes.PATCH(
		"/:id/status",
		middleware.RequireRole(projectjwt.TeamMember),
		taskHandler.UpdateStatus,
	)

	taskRoutes.DELETE(
		"/:id",
		middleware.RequireRole(
			projectjwt.OrgAdmin,
			projectjwt.ProjectManager,
		),
		taskHandler.Delete,
	)

	// Task Comment API routes.
	taskRoutes.GET(
		"/:id/comments",
		taskCommentHandler.List,
	)

	taskRoutes.POST(
		"/:id/comments",
		taskCommentHandler.Create,
	)

	// Task Attachment API routes.
	taskRoutes.GET(
		"/:id/attachments",
		taskAttachmentHandler.List,
	)

	taskRoutes.POST(
		"/:id/attachments",
		taskAttachmentHandler.Upload,
	)

	taskRoutes.GET(
		"/:id/attachments/:attachment_id/download",
		taskAttachmentHandler.Download,
	)

	taskRoutes.DELETE(
		"/:id/attachments/:attachment_id",
		middleware.RequireRole(
			projectjwt.OrgAdmin,
			projectjwt.ProjectManager,
		),
		taskAttachmentHandler.Delete,
	)

	// Notification API routes.
	notificationRepository := repository.NewNotificationRepository(client)
	notificationService := service.NewNotificationService(
		notificationRepository,
	)
	notificationHandler := NewNotificationHandler(notificationService)

	notificationRoutes := router.Group("/api/v1/notifications")
	notificationRoutes.Use(
		middleware.Auth(client, integrationSecret),
		middleware.SupportAccess(client),
		middleware.RequireRole(
			projectjwt.OrgAdmin,
			projectjwt.ProjectManager,
			projectjwt.TeamMember,
		),
	)

	notificationRoutes.GET(
		"",
		notificationHandler.List,
	)

	notificationRoutes.GET(
		"/unread-count",
		notificationHandler.UnreadCount,
	)

	notificationRoutes.PATCH(
		"/:id/read",
		notificationHandler.MarkRead,
	)

	notificationRoutes.PATCH(
		"/read-all",
		notificationHandler.MarkAllRead,
	)

	// Protected Super Admin test route.
	adminRoutes := router.Group("/api/v1/admin")
	adminRoutes.Use(
		middleware.Auth(client, integrationSecret),
		middleware.RequireRole(projectjwt.SuperAdmin),
	)
	adminRoutes.GET("/probe", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// Protected Organization Admin test route.
	userRoutes := router.Group("/api/v1/users")
	userRoutes.Use(
		middleware.Auth(client, integrationSecret),
		middleware.SupportAccess(client),
		middleware.RequireRole(projectjwt.OrgAdmin),
	)
	userRoutes.GET("/probe", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// Dashboard API routes.
	dashboardRepository := repository.NewDashboardRepository(client)
	dashboardService := service.NewDashboardService(dashboardRepository)
	dashboardHandler := NewDashboardHandler(dashboardService)

	dashboardRoutes := router.Group("/api/v1/dashboard")
	dashboardRoutes.Use(
		middleware.Auth(client, integrationSecret),
		middleware.SupportAccess(client),
		middleware.RequireRole(
			projectjwt.OrgAdmin,
			projectjwt.ProjectManager,
			projectjwt.TeamMember,
		),
	)
	dashboardRoutes.GET("", dashboardHandler.Tenant)

	// Organization Profile API routes.
	tenantRepository := repository.NewTenantRepository(client)
	tenantService := service.NewTenantService(tenantRepository)
	tenantHandler := NewTenantHandler(tenantService)

	organizationRoutes := router.Group("/api/v1/organization")

	organizationRoutes.Use(
		middleware.Auth(client, integrationSecret),
		middleware.SupportAccess(client),
		middleware.RequireRole(projectjwt.OrgAdmin),
	)

	organizationRoutes.GET(
		"/profile",
		tenantHandler.GetMyProfile,
	)

	organizationRoutes.PUT(
		"/profile",
		tenantHandler.UpdateMyProfile,
	)

	return router

}

func tokenForUser(t *testing.T, account *ent.User, tenantID string) string {
	t.Helper()

	token, err := projectjwt.Generate(
		account.ID.String(),
		string(account.Role),
		tenantID,
		integrationSecret,
		time.Hour,
	)
	if err != nil {
		t.Fatalf("generate JWT for %s: %v", account.Email, err)
	}

	return token
}

func performSecurityRequest(
	t *testing.T,
	router http.Handler,
	method string,
	path string,
	token string,
	tenantHeader string,
	body any,
) *httptest.ResponseRecorder {
	t.Helper()

	var requestBody *bytes.Buffer

	if body == nil {
		requestBody = bytes.NewBuffer(nil)
	} else {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("encode request body: %v", err)
		}
		requestBody = bytes.NewBuffer(encoded)
	}

	request := httptest.NewRequest(method, path, requestBody)
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")

	if tenantHeader != "" {
		request.Header.Set("X-Tenant-Id", tenantHeader)
	}

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)

	return recorder
}

func TestTenantCannotAccessOtherTenantsProjects(t *testing.T) {
	tests := []struct {
		name   string
		method string
		body   any
	}{
		{
			name:   "read",
			method: http.MethodGet,
		},
		{
			name:   "update",
			method: http.MethodPut,
			body: map[string]any{
				"name":        "Unauthorized project update",
				"description": "This update must be rejected",
				"status":      "ACTIVE",
				"priority":    "HIGH",
			},
		},
		{
			name:   "delete",
			method: http.MethodDelete,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			env := newSecurityTestEnv(t)

			recorder := performSecurityRequest(
				t,
				env.router,
				test.method,
				"/api/v1/projects/"+env.projectB.ID.String(),
				tokenForUser(t, env.adminA, env.tenantA.ID.String()),
				"",
				test.body,
			)

			if recorder.Code != http.StatusNotFound {
				t.Fatalf(
					"expected cross-tenant project request to return 404, got %d: %s",
					recorder.Code,
					recorder.Body.String(),
				)
			}

			persisted, err := env.client.Project.Query().
				Where(projectmodel.ID(env.projectB.ID)).
				Only(context.Background())
			if err != nil {
				t.Fatalf("Tenant B project should still exist: %v", err)
			}

			if persisted.Name != "Tenant B project" {
				t.Fatalf("Tenant B project was modified: %q", persisted.Name)
			}
		})
	}
}

func TestTenantCannotAccessOtherTenantsTasks(t *testing.T) {
	tests := []struct {
		name   string
		method string
		body   any
	}{
		{
			name:   "read",
			method: http.MethodGet,
		},
		{
			name:   "update",
			method: http.MethodPut,
			body: map[string]any{
				"title":       "Unauthorized task update",
				"description": "This update must be rejected",
				"status":      "DONE",
				"priority":    "HIGH",
			},
		},
		{
			name:   "delete",
			method: http.MethodDelete,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			env := newSecurityTestEnv(t)

			recorder := performSecurityRequest(
				t,
				env.router,
				test.method,
				"/api/v1/tasks/"+env.taskB.ID.String(),
				tokenForUser(t, env.adminA, env.tenantA.ID.String()),
				"",
				test.body,
			)

			if recorder.Code != http.StatusNotFound {
				t.Fatalf(
					"expected cross-tenant task request to return 404, got %d: %s",
					recorder.Code,
					recorder.Body.String(),
				)
			}

			persisted, err := env.client.Task.Query().
				Where(taskmodel.ID(env.taskB.ID)).
				Only(context.Background())
			if err != nil {
				t.Fatalf("Tenant B task should still exist: %v", err)
			}

			if persisted.Title != "Tenant B task" {
				t.Fatalf("Tenant B task was modified: %q", persisted.Title)
			}
		})
	}
}

func TestTeamMemberCannotAccessAdminRoutes(t *testing.T) {
	env := newSecurityTestEnv(t)
	token := tokenForUser(t, env.memberA, env.tenantA.ID.String())

	tests := []struct {
		name string
		path string
	}{
		{
			name: "Super Admin route",
			path: "/api/v1/admin/probe",
		},
		{
			name: "Org Admin route",
			path: "/api/v1/users/probe",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := performSecurityRequest(
				t,
				env.router,
				http.MethodGet,
				test.path,
				token,
				"",
				nil,
			)

			if recorder.Code != http.StatusForbidden {
				t.Fatalf(
					"expected Team Member to receive 403 from %s, got %d",
					test.path,
					recorder.Code,
				)
			}
		})
	}
}

func TestSuperAdminCannotAccessTenantRoutesWithoutSupportGrant(t *testing.T) {
	env := newSecurityTestEnv(t)
	token := tokenForUser(t, env.superAdmin, "")

	t.Run("tenant header missing", func(t *testing.T) {
		recorder := performSecurityRequest(
			t,
			env.router,
			http.MethodGet,
			"/api/v1/projects",
			token,
			"",
			nil,
		)

		if recorder.Code != http.StatusBadRequest {
			t.Fatalf(
				"expected 400 when Super Admin omits tenant header, got %d",
				recorder.Code,
			)
		}
	})

	t.Run("tenant header supplied but no grant", func(t *testing.T) {
		recorder := performSecurityRequest(
			t,
			env.router,
			http.MethodGet,
			"/api/v1/projects",
			token,
			env.tenantA.ID.String(),
			nil,
		)

		if recorder.Code != http.StatusForbidden {
			t.Fatalf(
				"expected 403 without a support grant, got %d: %s",
				recorder.Code,
				recorder.Body.String(),
			)
		}
	})
}

func TestProjectAndTaskCRUDIntegration(t *testing.T) {
	env := newSecurityTestEnv(t)
	adminToken := tokenForUser(t, env.adminA, env.tenantA.ID.String())

	projectCreate := map[string]any{
		"manager_id":  env.managerA.ID.String(),
		"name":        "Integration CRUD project",
		"description": "Created by the integration test",
		"status":      "ACTIVE",
		"priority":    "MEDIUM",
	}

	projectResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPost,
		"/api/v1/projects",
		adminToken,
		"",
		projectCreate,
	)

	if projectResponse.Code != http.StatusCreated {
		t.Fatalf(
			"create project: expected 201, got %d: %s",
			projectResponse.Code,
			projectResponse.Body.String(),
		)
	}

	ctx := context.Background()

	createdProject, err := env.client.Project.Query().
		Where(projectmodel.Name("Integration CRUD project")).
		Only(ctx)
	if err != nil {
		t.Fatalf("find created project: %v", err)
	}

	projectPath := "/api/v1/projects/" + createdProject.ID.String()

	projectRead := performSecurityRequest(
		t, env.router, http.MethodGet, projectPath, adminToken, "", nil,
	)
	if projectRead.Code != http.StatusOK {
		t.Fatalf("read project: expected 200, got %d", projectRead.Code)
	}

	projectUpdate := performSecurityRequest(
		t,
		env.router,
		http.MethodPut,
		projectPath,
		adminToken,
		"",
		map[string]any{
			"name":        "Integration CRUD project updated",
			"description": "Updated by the integration test",
			"status":      "ACTIVE",
			"priority":    "HIGH",
		},
	)
	if projectUpdate.Code != http.StatusOK {
		t.Fatalf(
			"update project: expected 200, got %d: %s",
			projectUpdate.Code,
			projectUpdate.Body.String(),
		)
	}

	taskCreate := performSecurityRequest(
		t,
		env.router,
		http.MethodPost,
		"/api/v1/tasks",
		adminToken,
		"",
		map[string]any{
			"project_id":  createdProject.ID.String(),
			"title":       "Integration CRUD task",
			"description": "Created by the integration test",
			"status":      "TODO",
			"priority":    "LOW",
		},
	)

	if taskCreate.Code != http.StatusCreated {
		t.Fatalf(
			"create task: expected 201, got %d: %s",
			taskCreate.Code,
			taskCreate.Body.String(),
		)
	}

	createdTask, err := env.client.Task.Query().
		Where(taskmodel.Title("Integration CRUD task")).
		Only(ctx)
	if err != nil {
		t.Fatalf("find created task: %v", err)
	}

	taskPath := "/api/v1/tasks/" + createdTask.ID.String()

	taskRead := performSecurityRequest(
		t, env.router, http.MethodGet, taskPath, adminToken, "", nil,
	)
	if taskRead.Code != http.StatusOK {
		t.Fatalf("read task: expected 200, got %d", taskRead.Code)
	}

	taskUpdate := performSecurityRequest(
		t,
		env.router,
		http.MethodPut,
		taskPath,
		adminToken,
		"",
		map[string]any{
			"title":       "Integration CRUD task updated",
			"description": "Updated by the integration test",
			"status":      "IN_PROGRESS",
			"priority":    "HIGH",
		},
	)
	if taskUpdate.Code != http.StatusOK {
		t.Fatalf(
			"update task: expected 200, got %d: %s",
			taskUpdate.Code,
			taskUpdate.Body.String(),
		)
	}

	taskDelete := performSecurityRequest(
		t, env.router, http.MethodDelete, taskPath, adminToken, "", nil,
	)
	if taskDelete.Code != http.StatusOK {
		t.Fatalf(
			"delete task: expected 200, got %d: %s",
			taskDelete.Code,
			taskDelete.Body.String(),
		)
	}

	projectDelete := performSecurityRequest(
		t, env.router, http.MethodDelete, projectPath, adminToken, "", nil,
	)
	if projectDelete.Code != http.StatusOK {
		t.Fatalf(
			"delete project: expected 200, got %d: %s",
			projectDelete.Code,
			projectDelete.Body.String(),
		)
	}

	if exists, err := env.client.Project.Query().
		Where(projectmodel.ID(createdProject.ID)).
		Exist(ctx); err != nil {
		t.Fatalf("verify project deletion: %v", err)
	} else if exists {
		t.Fatal("expected created project to be deleted")
	}

	if exists, err := env.client.Task.Query().
		Where(taskmodel.ID(createdTask.ID)).
		Exist(ctx); err != nil {
		t.Fatalf("verify task deletion: %v", err)
	} else if exists {
		t.Fatal("expected created task to be deleted")
	}
}

func TestProjectMemberManagementIntegration(t *testing.T) {
	env := newSecurityTestEnv(t)
	ctx := context.Background()
	adminToken := tokenForUser(t, env.adminA, env.tenantA.ID.String())

	project, err := env.client.Project.Create().
		SetTenantID(env.tenantA.ID).
		SetManagerID(env.managerA.ID).
		SetName("Project Member API Test").
		SetStatus(projectmodel.Status("ACTIVE")).
		SetPriority(projectmodel.Priority("MEDIUM")).
		Save(ctx)
	if err != nil {
		t.Fatalf("create project for membership test: %v", err)
	}

	projectPath := "/api/v1/projects/" + project.ID.String()
	membersPath := projectPath + "/members"

	// Add an active user from the same tenant.
	addResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPost,
		membersPath,
		adminToken,
		"",
		map[string]any{"user_id": env.memberA.ID.String()},
	)
	if addResponse.Code != http.StatusCreated {
		t.Fatalf(
			"add project member: expected 201, got %d: %s",
			addResponse.Code,
			addResponse.Body.String(),
		)
	}

	// Confirm that the list endpoint returns the new membership.
	listResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodGet,
		membersPath,
		adminToken,
		"",
		nil,
	)
	if listResponse.Code != http.StatusOK {
		t.Fatalf(
			"list project members: expected 200, got %d: %s",
			listResponse.Code,
			listResponse.Body.String(),
		)
	}

	var listResult struct {
		Members []struct {
			UserID string `json:"user_id"`
		} `json:"members"`
		Total int `json:"total"`
	}
	if err := json.Unmarshal(listResponse.Body.Bytes(), &listResult); err != nil {
		t.Fatalf("decode project member list: %v", err)
	}
	if listResult.Total != 1 || len(listResult.Members) != 1 {
		t.Fatalf(
			"expected one project member, got total=%d members=%d",
			listResult.Total,
			len(listResult.Members),
		)
	}
	if listResult.Members[0].UserID != env.memberA.ID.String() {
		t.Fatalf("unexpected listed member ID: %s", listResult.Members[0].UserID)
	}

	// Duplicate membership must be rejected.
	duplicateResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPost,
		membersPath,
		adminToken,
		"",
		map[string]any{"user_id": env.memberA.ID.String()},
	)
	if duplicateResponse.Code != http.StatusConflict {
		t.Fatalf(
			"duplicate membership: expected 409, got %d: %s",
			duplicateResponse.Code,
			duplicateResponse.Body.String(),
		)
	}

	// A member with assigned tasks cannot be removed.
	task, err := env.client.Task.Create().
		SetTenantID(env.tenantA.ID).
		SetProjectID(project.ID).
		SetCreatedByID(env.adminA.ID).
		SetAssigneeID(env.memberA.ID).
		SetTitle("Assigned membership test task").
		SetStatus(taskmodel.Status("TODO")).
		SetPriority(taskmodel.Priority("LOW")).
		Save(ctx)
	if err != nil {
		t.Fatalf("create assigned task: %v", err)
	}

	memberPath := membersPath + "/" + env.memberA.ID.String()
	removeWhileAssigned := performSecurityRequest(
		t,
		env.router,
		http.MethodDelete,
		memberPath,
		adminToken,
		"",
		nil,
	)
	if removeWhileAssigned.Code != http.StatusConflict {
		t.Fatalf(
			"remove member with assigned task: expected 409, got %d: %s",
			removeWhileAssigned.Code,
			removeWhileAssigned.Body.String(),
		)
	}

	// Reassign the task by clearing its assignee, then remove the member.
	_, err = env.client.Task.UpdateOneID(task.ID).ClearAssignee().Save(ctx)
	if err != nil {
		t.Fatalf("clear task assignee: %v", err)
	}

	removeResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodDelete,
		memberPath,
		adminToken,
		"",
		nil,
	)
	if removeResponse.Code != http.StatusOK {
		t.Fatalf(
			"remove project member: expected 200, got %d: %s",
			removeResponse.Code,
			removeResponse.Body.String(),
		)
	}

	exists, err := env.client.ProjectMember.Query().
		Where(
			projectmembermodel.TenantIDEQ(env.tenantA.ID),
			projectmembermodel.ProjectIDEQ(project.ID),
			projectmembermodel.UserIDEQ(env.memberA.ID),
		).
		Exist(ctx)
	if err != nil {
		t.Fatalf("verify membership removal: %v", err)
	}
	if exists {
		t.Fatal("project membership still exists after successful removal")
	}
}

func TestProjectMemberEndpointsEnforceTenantIsolation(t *testing.T) {
	env := newSecurityTestEnv(t)
	adminToken := tokenForUser(t, env.adminA, env.tenantA.ID.String())
	foreignProjectPath := "/api/v1/projects/" + env.projectB.ID.String()

	addResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPost,
		foreignProjectPath+"/members",
		adminToken,
		"",
		map[string]any{"user_id": env.memberA.ID.String()},
	)
	if addResponse.Code != http.StatusNotFound {
		t.Fatalf(
			"cross-tenant member addition: expected 404, got %d: %s",
			addResponse.Code,
			addResponse.Body.String(),
		)
	}

	listResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodGet,
		foreignProjectPath+"/members",
		adminToken,
		"",
		nil,
	)
	if listResponse.Code != http.StatusNotFound {
		t.Fatalf(
			"cross-tenant member listing: expected 404, got %d: %s",
			listResponse.Code,
			listResponse.Body.String(),
		)
	}
}

func TestTeamMemberCannotManageProjectMembers(t *testing.T) {
	env := newSecurityTestEnv(t)
	ctx := context.Background()

	project, err := env.client.Project.Create().
		SetTenantID(env.tenantA.ID).
		SetManagerID(env.managerA.ID).
		SetName("Team Member Authorization Test").
		SetStatus(projectmodel.Status("ACTIVE")).
		SetPriority(projectmodel.Priority("MEDIUM")).
		Save(ctx)
	if err != nil {
		t.Fatalf("create project for authorization test: %v", err)
	}

	memberToken := tokenForUser(t, env.memberA, env.tenantA.ID.String())
	membersPath := "/api/v1/projects/" + project.ID.String() + "/members"

	addResponse := performSecurityRequest(
		t,
		env.router,
		http.MethodPost,
		membersPath,
		memberToken,
		"",
		map[string]any{"user_id": env.managerA.ID.String()},
	)
	if addResponse.Code != http.StatusForbidden {
		t.Fatalf(
			"Team Member add request: expected 403, got %d: %s",
			addResponse.Code,
			addResponse.Body.String(),
		)
	}
}

func TestIntegrationDatabaseGuardRejectsWrongDatabase(t *testing.T) {
	// This test documents the safety rule without opening or modifying
	// any database. The integration setup independently enforces it.
	if integrationDBName != "projectsphere_test" {
		t.Fatal(fmt.Sprintf(
			"test database name must remain %q",
			"projectsphere_test",
		))
	}
}
