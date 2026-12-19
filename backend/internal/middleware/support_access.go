package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/ent/supportaccessgrant"
	"github.com/projectsphere/backend/ent/tenant"
	"github.com/projectsphere/backend/internal/response"
	projectjwt "github.com/projectsphere/backend/pkg/jwt"
)

// SupportAccess allows a Super Admin to access a tenant
// only when an active support grant exists.
func SupportAccess(client *ent.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("role")

		// Ordinary users must retain their database-verified tenant.
		// Never allow X-Tenant-Id to override their tenant identity.
		if role != projectjwt.SuperAdmin {
			if c.GetString("tenant_id") == "" {
				response.Forbidden(
					c,
					"Tenant identity is required",
				)
				return
			}

			c.Next()
			return
		}

		ctx := c.Request.Context()

		// 1. Read and validate the target tenant header.
		target := c.GetHeader("X-Tenant-Id")

		if target == "" {
			response.BadRequest(
				c,
				"X-Tenant-Id is required for Super Admin tenant access",
			)
			return
		}

		tenantID, err := uuid.Parse(target)
		if err != nil || tenantID == uuid.Nil {
			response.BadRequest(c, "Invalid X-Tenant-Id")
			return
		}

		// 2. Validate the authenticated Super Admin ID.
		userID, err := uuid.Parse(c.GetString("user_id"))
		if err != nil || userID == uuid.Nil {
			response.Unauthorized(
				c,
				"Invalid authenticated user identity",
			)
			return
		}

		// 3. Check database availability after request validation.
		if client == nil {
			slog.Error("support access: database client unavailable")
			response.InternalServerError(c)
			return
		}

		// 4. Verify that the target organization exists and is active.
		organization, err := client.Tenant.Query().
			Where(tenant.ID(tenantID)).
			Only(ctx)

		if ent.IsNotFound(err) {
			response.NotFound(c, "Organization not found")
			return
		}

		if err != nil {
			slog.Error(
				"support access: tenant lookup failed",
				"error", err,
				"tenant_id", tenantID.String(),
			)
			response.InternalServerError(c)
			return
		}

		if string(organization.Status) != "ACTIVE" {
			response.Forbidden(c, "Organization is inactive")
			return
		}

		// 5. Find a valid, non-revoked and unexpired support grant.
		grant, err := client.SupportAccessGrant.Query().
			Where(
				supportaccessgrant.TenantID(tenantID),
				supportaccessgrant.GrantedTo(userID),
				supportaccessgrant.RevokedAtIsNil(),
				supportaccessgrant.ExpiresAtGT(time.Now()),
			).
			First(ctx)

		if ent.IsNotFound(err) {
			response.Forbidden(
				c,
				"No active support access grant exists for this organization",
			)
			return
		}

		if err != nil {
			slog.Error(
				"support access: grant lookup failed",
				"error", err,
				"tenant_id", tenantID.String(),
			)
			response.InternalServerError(c)
			return
		}

		// 6. Record successful support access in the audit log.
		_, err = client.AuditLog.Create().
			SetTenantID(tenantID).
			SetActorID(userID).
			SetAction("support_access").
			SetEntityType("tenant").
			SetEntityID(tenantID.String()).
			SetMetadata(map[string]interface{}{
				"grant_id": grant.ID.String(),
				"path":     c.Request.URL.Path,
				"method":   c.Request.Method,
			}).
			Save(ctx)

		if err != nil {
			slog.Error(
				"support access: audit logging failed",
				"error", err,
				"tenant_id", tenantID.String(),
				"actor_id", userID.String(),
			)
			response.InternalServerError(c)
			return
		}

		// 7. Set the explicitly authorized tenant context.
		c.Set("tenant_id", tenantID.String())
		c.Set("support_access", true)
		c.Set("support_access_grant_id", grant.ID.String())

		slog.Info(
			"Super Admin tenant support access authorized",
			"actor_id", userID.String(),
			"tenant_id", tenantID.String(),
			"grant_id", grant.ID.String(),
		)

		c.Next()
	}
}
