// @title ProjectSphere API
// @version 1.0
// @description Multi-tenant SaaS platform for projects, teams, tasks, comments, attachments, notifications and audit logs.
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/projectsphere/backend/docs"
	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/internal/config"
	"github.com/projectsphere/backend/internal/handler"
	"github.com/projectsphere/backend/internal/middleware"
	"github.com/projectsphere/backend/internal/repository"
	"github.com/projectsphere/backend/internal/service"
)

// healthHandler checks the API's database connectivity.
//
// @Summary Health check
// @Description Returns API and database health status.
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Failure 503 {object} map[string]string
// @Router /health [get]
func healthHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(
			c.Request.Context(),
			2*time.Second,
		)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {
			slog.Warn(
				"health check failed",
				"error", err,
			)

			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "degraded",
				"db":     "down",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status": "up",
			"db":     "ok",
		})
	}
}

func main() {
	if err := run(); err != nil {
		slog.Error(
			"ProjectSphere server stopped",
			"error", err,
		)
		os.Exit(1)
	}
}

func run() error {
	// 1. Load application configuration.
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading configuration: %w", err)
	}

	// 2. Configure structured JSON logging.
	logLevel := slog.LevelInfo

	if cfg.GinMode == gin.DebugMode {
		logLevel = slog.LevelDebug
	}

	logger := slog.New(
		slog.NewJSONHandler(
			os.Stdout,
			&slog.HandlerOptions{
				Level: logLevel,
			},
		),
	)

	slog.SetDefault(logger)

	slog.Info("Starting ProjectSphere API")

	// 3. Configure Gin mode.
	switch cfg.GinMode {
	case gin.DebugMode, gin.ReleaseMode, gin.TestMode:
		gin.SetMode(cfg.GinMode)
	default:
		return fmt.Errorf("invalid GIN_MODE: %s", cfg.GinMode)
	}

	// 4. Connect to PostgreSQL using Ent.
	client, err := ent.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("opening Ent database connection: %w", err)
	}
	defer client.Close()

	// Database schema changes are managed by cmd/migrate.
	// Do not run client.Schema.Create() during server startup.

	// 5. Open database/sql connection for health checks.
	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("opening SQL database connection: %w", err)
	}
	defer db.Close()

	// 6. Verify PostgreSQL connectivity.
	pingCtx, cancelPing := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	err = db.PingContext(pingCtx)
	cancelPing()

	if err != nil {
		return fmt.Errorf("PostgreSQL health check failed: %w", err)
	}

	slog.Info("PostgreSQL connection established")

	// 7. Initialize the Gin router.
	router := gin.New()

	router.Use(
		gin.Recovery(),
		middleware.RequestLogger(),
		middleware.CORS(
			cfg.CORSOrigins,
			cfg.FrontendURL,
		),
	)

	// 8. Swagger documentation.
	router.GET(
		"/swagger/*any",
		ginSwagger.WrapHandler(swaggerFiles.Handler),
	)

	// 9. Health endpoints.
	router.GET("/health", healthHandler(db))
	router.GET("/api/v1/health", healthHandler(db))

	// 10. Authentication handlers.
	authHandler := &handler.AuthHandler{
		Client:    client,
		JWTSecret: cfg.JWTSecret,
	}

	// Public login endpoint.
	router.POST(
		"/api/v1/auth/login",
		authHandler.Login,
	)

	// Authenticated current-user profile.
	router.GET(
		"/api/v1/auth/me",
		middleware.Auth(client, cfg.JWTSecret),
		authHandler.Me,
	)

	// 11. Initialize Super Admin handlers.
	grantsHandler := &handler.GrantsHandler{
		Client: client,
	}

	// Initialize Tenant Repository, Service and Handler.
	tenantRepository := repository.NewTenantRepository(client)

	tenantService := service.NewTenantService(
		tenantRepository,
	)

	tenantHandler := handler.NewTenantHandler(
		tenantService,
	)

	// Initialize Dashboard Repository, Service and Handler.
	dashboardRepository := repository.NewDashboardRepository(client)

	dashboardService := service.NewDashboardService(
		dashboardRepository,
	)

	dashboardHandler := handler.NewDashboardHandler(
		dashboardService,
	)

	// Initialize Audit Repository, Service and Handler.
	auditRepository := repository.NewAuditRepository(client)

	auditService := service.NewAuditService(
		auditRepository,
	)

	auditHandler := handler.NewAuditHandler(
		auditService,
	)

	// Initialize persistent platform settings handler.
	platformSettingsHandler := handler.NewPlatformSettingsHandler(db)

	// All routes in this group require an authenticated Super Admin.
	admin := router.Group("/api/v1/admin")

	admin.Use(
		middleware.Auth(client, cfg.JWTSecret),
		middleware.RequireRole("SUPER_ADMIN"),
	)

	{
		// Support-grant management.
		admin.POST(
			"/support-grants",
			grantsHandler.Create,
		)

		admin.GET(
			"/support-grants",
			grantsHandler.List,
		)

		admin.POST(
			"/support-grants/:id/revoke",
			grantsHandler.Revoke,
		)

		// Super Admin tenant management.
		admin.GET(
			"/tenants",
			tenantHandler.List,
		)

		admin.POST(
			"/tenants",
			tenantHandler.Create,
		)

		admin.PATCH(
			"/tenants/:id/status",
			tenantHandler.UpdateStatus,
		)

		// Super Admin platform dashboard.
		admin.GET(
			"/dashboard",
			dashboardHandler.SuperAdmin,
		)

		// Super Admin can view audit logs across all tenants.
		admin.GET(
			"/audit-logs",
			auditHandler.ListAll,
		)

		// Super Admin platform settings.
		admin.GET(
			"/settings",
			platformSettingsHandler.Get,
		)

		admin.PUT(
			"/settings",
			platformSettingsHandler.Update,
		)
	}

	// Tenant audit logs are limited to the authenticated tenant.
	// Only organization admins can view their tenant's audit history.
	auditRoutes := router.Group("/api/v1/audit-logs")

	auditRoutes.Use(
		middleware.Auth(client, cfg.JWTSecret),
		middleware.SupportAccess(client),
		middleware.RequireRole("ORG_ADMIN"),
	)

	auditRoutes.GET(
		"",
		auditHandler.ListTenant,
	)

	// 12. Register authenticated Tenant Dashboard route.
	//
	// Auth verifies the current user's identity.
	// SupportAccess establishes the authorized tenant context.
	// RequireRole allows organization admins, project managers,
	// and Team Members to access their role-specific dashboards.
	dashboardRoutes := router.Group("/api/v1/dashboard")

	dashboardRoutes.Use(
		middleware.Auth(client, cfg.JWTSecret),
		middleware.SupportAccess(client),
		middleware.RequireRole(
			"ORG_ADMIN",
			"PROJECT_MANAGER",
			"TEAM_MEMBER",
		),
	)

	dashboardRoutes.GET(
		"",
		dashboardHandler.Tenant,
	)

	// 13. Initialize Project Repository, Service and Handler.
	projectRepository := repository.NewProjectRepository(client)

	projectService := service.NewProjectService(
		projectRepository,
	)

	projectHandler := handler.NewProjectHandler(
		projectService,
	)

	// Organization profile routes.
	// Only authenticated Organization Admins can access their profile.
	organizationRoutes := router.Group("/api/v1/organization")

	organizationRoutes.Use(
		middleware.Auth(client, cfg.JWTSecret),
		middleware.SupportAccess(client),
		middleware.RequireRole("ORG_ADMIN"),
	)

	organizationRoutes.GET(
		"/profile",
		tenantHandler.GetMyProfile,
	)

	organizationRoutes.PUT(
		"/profile",
		tenantHandler.UpdateMyProfile,
	)

	// Tenant audit logs are limited to the authenticated tenant.

	// 14. Register authenticated Project API routes.
	//
	// Auth verifies the user's JWT and current database identity.
	// SupportAccess establishes the authorized tenant context.
	// RequireRole checks the user's current role.
	projectRoutes := router.Group("/api/v1/projects")

	projectRoutes.Use(
		middleware.Auth(client, cfg.JWTSecret),
		middleware.SupportAccess(client),
		middleware.RequireRole(
			"SUPER_ADMIN",
			"ORG_ADMIN",
			"PROJECT_MANAGER",
			"TEAM_MEMBER",
		),
	)

	{
		// List tenant projects with search, filtering and pagination.
		projectRoutes.GET(
			"",
			projectHandler.List,
		)

		// Retrieve one project within the authenticated tenant.
		projectRoutes.GET(
			"/:id",
			projectHandler.Get,
		)

		// List members belonging to a project.
		// All authorized project roles can view members.
		projectRoutes.GET(
			"/:id/members",
			projectHandler.ListMembers,
		)

		// Add an existing organization user to a project.
		// Only organization admins and project managers can add members.
		projectRoutes.POST(
			"/:id/members",
			middleware.RequireRole(
				"ORG_ADMIN",
				"PROJECT_MANAGER",
			),
			projectHandler.AddMember,
		)

		// Remove a member from a project.
		// Only organization admins and project managers can remove members.
		projectRoutes.DELETE(
			"/:id/members/:user_id",
			middleware.RequireRole(
				"ORG_ADMIN",
				"PROJECT_MANAGER",
			),
			projectHandler.RemoveMember,
		)

		// Create a project.
		projectRoutes.POST(
			"",
			middleware.RequireRole(
				"ORG_ADMIN",
				"PROJECT_MANAGER",
			),
			projectHandler.Create,
		)

		// Update a project.
		projectRoutes.PUT(
			"/:id",
			middleware.RequireRole(
				"ORG_ADMIN",
				"PROJECT_MANAGER",
			),
			projectHandler.Update,
		)

		// Delete a project.
		projectRoutes.DELETE(
			"/:id",
			middleware.RequireRole("ORG_ADMIN"),
			projectHandler.Delete,
		)
	}

	// 15. Initialize User Repository, Service and Handler.
	userRepository := repository.NewUserRepository(client)

	userService := service.NewUserService(
		userRepository,
	)

	userHandler := handler.NewUserHandler(
		userService,
	)

	// 16. Register authenticated User Management routes.
	//
	// Auth verifies the user's identity.
	// SupportAccess establishes the authorized tenant context.
	//
	// Organization Admins can manage organization users.
	// Project Managers can only list active TEAM_MEMBER accounts.
	userRoutes := router.Group("/api/v1/users")

	userRoutes.Use(
		middleware.Auth(client, cfg.JWTSecret),
		middleware.SupportAccess(client),
	)

	{
		// List users belonging to the authenticated tenant.
		// Project Manager results are restricted inside UserHandler.List.
		userRoutes.GET(
			"",
			middleware.RequireRole(
				"ORG_ADMIN",
				"PROJECT_MANAGER",
			),
			userHandler.List,
		)

		// Retrieve one user: Organization Admin only.
		userRoutes.GET(
			"/:id",
			middleware.RequireRole("ORG_ADMIN"),
			userHandler.Get,
		)

		// Create a user: Organization Admin only.
		userRoutes.POST(
			"",
			middleware.RequireRole("ORG_ADMIN"),
			userHandler.Create,
		)

		// Update a user's details: Organization Admin only.
		userRoutes.PUT(
			"/:id",
			middleware.RequireRole("ORG_ADMIN"),
			userHandler.Update,
		)

		// Deactivate a user: Organization Admin only.
		userRoutes.DELETE(
			"/:id",
			middleware.RequireRole("ORG_ADMIN"),
			userHandler.Delete,
		)
	}

	// 17. Initialize Task Repository, Service and Handler.
	taskRepository := repository.NewTaskRepository(client)

	taskService := service.NewTaskService(
		taskRepository,
	)

	taskHandler := handler.NewTaskHandler(
		taskService,
	)

	// Initialize Task Comment Repository, Service and Handler.
	taskCommentRepository := repository.NewTaskCommentRepository(client)

	taskCommentService := service.NewTaskCommentService(
		taskCommentRepository,
	)

	taskCommentHandler := handler.NewTaskCommentHandler(
		taskCommentService,
	)

	// Initialize Task Attachment Repository, Service and Handler.
	taskAttachmentRepository := repository.NewTaskAttachmentRepository(client)

	taskAttachmentService := service.NewTaskAttachmentService(
		taskAttachmentRepository,
	)

	taskAttachmentHandler := handler.NewTaskAttachmentHandler(
		taskAttachmentService,
	)

	// 18. Register authenticated Task Management routes.
	//
	// Auth verifies the user's JWT and current database identity.
	// SupportAccess establishes the authorized tenant context.
	// RequireRole enforces task, comment and attachment access.
	taskRoutes := router.Group("/api/v1/tasks")

	taskRoutes.Use(
		middleware.Auth(client, cfg.JWTSecret),
		middleware.SupportAccess(client),
		middleware.RequireRole(
			"ORG_ADMIN",
			"PROJECT_MANAGER",
			"TEAM_MEMBER",
		),
	)

	{
		// View tasks: all tenant roles.
		taskRoutes.GET(
			"",
			taskHandler.List,
		)

		taskRoutes.GET(
			"/:id",
			taskHandler.Get,
		)

		// Create tasks: organization admins and project managers.
		taskRoutes.POST(
			"",
			middleware.RequireRole(
				"ORG_ADMIN",
				"PROJECT_MANAGER",
			),
			taskHandler.Create,
		)

		// Update task details: organization admins and project managers.
		taskRoutes.PUT(
			"/:id",
			middleware.RequireRole(
				"ORG_ADMIN",
				"PROJECT_MANAGER",
			),
			taskHandler.Update,
		)

		// Update task status: only the assigned Team Member.
		taskRoutes.PATCH(
			"/:id/status",
			middleware.RequireRole("TEAM_MEMBER"),
			taskHandler.UpdateStatus,
		)

		// Delete tasks: organization admins and project managers.
		taskRoutes.DELETE(
			"/:id",
			middleware.RequireRole(
				"ORG_ADMIN",
				"PROJECT_MANAGER",
			),
			taskHandler.Delete,
		)

		// List comments belonging to a task.
		taskRoutes.GET(
			"/:id/comments",
			taskCommentHandler.List,
		)

		// Create a comment on a task.
		taskRoutes.POST(
			"/:id/comments",
			taskCommentHandler.Create,
		)

		// List attachments belonging to a task.
		taskRoutes.GET(
			"/:id/attachments",
			taskAttachmentHandler.List,
		)

		// Upload an attachment to a task.
		taskRoutes.POST(
			"/:id/attachments",
			taskAttachmentHandler.Upload,
		)

		// Download an attachment.
		taskRoutes.GET(
			"/:id/attachments/:attachment_id/download",
			taskAttachmentHandler.Download,
		)

		// Delete an attachment: Admin and Project Manager only.
		taskRoutes.DELETE(
			"/:id/attachments/:attachment_id",
			middleware.RequireRole(
				"ORG_ADMIN",
				"PROJECT_MANAGER",
			),
			taskAttachmentHandler.Delete,
		)
	}

	// 19. Initialize Notification Repository, Service and Handler.
	notificationRepository := repository.NewNotificationRepository(client)

	notificationService := service.NewNotificationService(
		notificationRepository,
	)

	notificationHandler := handler.NewNotificationHandler(
		notificationService,
	)

	// 20. Register authenticated Notification API routes.
	//
	// Auth verifies the user's identity.
	// SupportAccess establishes the authorized tenant context.
	// The repository additionally filters by tenant ID and user ID.
	notificationRoutes := router.Group("/api/v1/notifications")

	notificationRoutes.Use(
		middleware.Auth(client, cfg.JWTSecret),
		middleware.SupportAccess(client),
		middleware.RequireRole(
			"ORG_ADMIN",
			"PROJECT_MANAGER",
			"TEAM_MEMBER",
		),
	)

	{
		// List notifications belonging to the authenticated user.
		notificationRoutes.GET(
			"",
			notificationHandler.List,
		)

		// Get unread notification count.
		notificationRoutes.GET(
			"/unread-count",
			notificationHandler.UnreadCount,
		)

		// Mark one notification as read.
		notificationRoutes.PATCH(
			"/:id/read",
			notificationHandler.MarkRead,
		)

		// Mark all notifications as read.
		notificationRoutes.PATCH(
			"/read-all",
			notificationHandler.MarkAllRead,
		)
	}

	// 21. Configure the HTTP server.
	server := &http.Server{
		Addr:              "0.0.0.0:" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// 22. Start the HTTP server.
	serverErrors := make(chan error, 1)

	go func() {
		slog.Info(
			"ProjectSphere API listening",
			"address", server.Addr,
			"mode", cfg.GinMode,
		)

		err := server.ListenAndServe()

		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- err
		}
	}()

	// 23. Handle operating-system shutdown signals.
	quit := make(chan os.Signal, 1)

	signal.Notify(
		quit,
		syscall.SIGINT,
		syscall.SIGTERM,
	)

	defer signal.Stop(quit)

	select {
	case sig := <-quit:
		slog.Info(
			"Shutdown signal received",
			"signal", sig.String(),
		)

	case err := <-serverErrors:
		return fmt.Errorf("HTTP server failed: %w", err)
	}

	// 24. Graceful shutdown.
	shutdownCtx, cancelShutdown := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancelShutdown()

	if err := server.Shutdown(shutdownCtx); err != nil {
		_ = server.Close()
		return fmt.Errorf("graceful shutdown failed: %w", err)
	}

	slog.Info("ProjectSphere API stopped successfully")

	return nil
}
