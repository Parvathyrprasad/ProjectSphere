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
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/projectsphere/backend/ent"
	_ "github.com/projectsphere/backend/docs"
	"github.com/projectsphere/backend/internal/config"
	"github.com/projectsphere/backend/internal/handler"
	"github.com/projectsphere/backend/internal/middleware"
)

// @Summary Health check
// @Description Returns API and database health status.
// @Tags health
// @Produce json
// @Success 200 {object} map[string]string
// @Failure 503 {object} map[string]string
// @Router /health [get]
func healthHandler(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "degraded", "db": "down"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "up", "db": "ok"})
	}
}

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	if cfg.GinMode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Ent client (ORM + migrations)
	client, err := ent.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("ent open: %v", err)
	}
	defer client.Close()

	if err := client.Schema.Create(context.Background()); err != nil {
		log.Fatalf("schema create: %v", err)
	}

	// database/sql handle for health pings
	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("sql open: %v", err)
	}
	defer db.Close()

	pingCtx, cancelPing := context.WithTimeout(context.Background(), 2*time.Second)
	if err := db.PingContext(pingCtx); err != nil {
		log.Printf("warning: db ping failed at startup: %v", err)
	} else {
		log.Printf("db ping ok")
	}
	cancelPing()

	router := gin.New()
	router.Use(gin.Recovery(), gin.Logger(), middleware.CORS(cfg.CORSOrigins, cfg.FrontendURL))

	// Swagger UI
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Health check (handler defined above with swag annotations)
	router.GET("/api/v1/health", healthHandler(db))

	// Auth: login
	authH := &handler.AuthHandler{Client: client, JWTSecret: cfg.JWTSecret}
	router.POST("/api/v1/auth/login", authH.Login)

	// Admin: support grants (SUPER_ADMIN only)
	grantsH := &handler.GrantsHandler{Client: client}
	admin := router.Group("/api/v1/admin")
	admin.Use(middleware.Auth(cfg.JWTSecret), middleware.RequireRole("SUPER_ADMIN"))
	{
		admin.POST("/support-grants", grantsH.Create)
		admin.GET("/support-grants", grantsH.List)
		admin.POST("/support-grants/:id/revoke", grantsH.Revoke)
	}

	// Tenant routes: Auth + SupportAccess
	tenant := router.Group("/api/v1/tenant")
	tenant.Use(middleware.Auth(cfg.JWTSecret), middleware.SupportAccess(client))
	{
		tenant.GET("/projects", func(c *gin.Context) {
			tid := c.GetString("tenant_id")
			c.JSON(http.StatusOK, gin.H{"tenant_id": tid, "projects": []string{}})
		})
	}

	srv := &http.Server{
		Addr:              "0.0.0.0:" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down...")
	shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutCtx)
}