package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/ent/tenant"
	"github.com/projectsphere/backend/ent/user"
	"github.com/projectsphere/backend/internal/response"
	projectjwt "github.com/projectsphere/backend/pkg/jwt"
)

// Auth validates the JWT and verifies the user's current database state.
func Auth(client *ent.Client, jwtSecret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Read the Authorization header.
		authHeader := strings.TrimSpace(
			c.GetHeader("Authorization"),
		)

		parts := strings.SplitN(authHeader, " ", 2)

		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") ||
			strings.TrimSpace(parts[1]) == "" {
			response.Unauthorized(
				c,
				"A valid Bearer token is required",
			)
			return
		}

		// 2. Validate JWT signature, expiry, issuer and claims.
		claims, err := projectjwt.Parse(
			strings.TrimSpace(parts[1]),
			jwtSecret,
		)

		if err != nil {
			response.Unauthorized(
				c,
				"Invalid or expired access token",
			)
			return
		}

		// 3. Parse the authenticated user ID.
		userID, err := uuid.Parse(claims.UserID)
		if err != nil || userID == uuid.Nil {
			response.Unauthorized(
				c,
				"Invalid access token identity",
			)
			return
		}

		// 4. Ensure the database client is available.
		if client == nil {
			response.InternalServerError(c)
			return
		}

		ctx := c.Request.Context()

		// 5. Load the current user from PostgreSQL.
		currentUser, err := client.User.Query().
			Where(user.ID(userID)).
			Only(ctx)

		if ent.IsNotFound(err) {
			response.Unauthorized(
				c,
				"User account no longer exists",
			)
			return
		}

		if err != nil {
			response.InternalServerError(c)
			return
		}

		// 6. Reject inactive users.
		if !currentUser.IsActive {
			response.Forbidden(
				c,
				"User account is inactive",
			)
			return
		}

		// 7. Verify that the role in the JWT is still current.
		currentRole := string(currentUser.Role)

		if currentRole != claims.Role {
			response.Unauthorized(
				c,
				"Access token is no longer valid",
			)
			return
		}

		// 8. Verify the user's tenant identity.
		verifiedTenantID := ""

		if currentRole == projectjwt.SuperAdmin {
			// Super Admin accounts must remain global.
			if currentUser.TenantID != nil ||
				claims.TenantID != "" {
				response.Forbidden(
					c,
					"Invalid Super Admin account configuration",
				)
				return
			}
		} else {
			// Every organization user must have a tenant.
			if currentUser.TenantID == nil ||
				claims.TenantID == "" {
				response.Forbidden(
					c,
					"User is not assigned to an organization",
				)
				return
			}

			verifiedTenantID = currentUser.TenantID.String()

			// Compare JWT tenant identity against PostgreSQL.
			if verifiedTenantID != claims.TenantID {
				response.Unauthorized(
					c,
					"Access token tenant identity is no longer valid",
				)
				return
			}

			tenantID := *currentUser.TenantID

			// 9. Verify that the organization is active.
			organization, err := client.Tenant.Query().
				Where(tenant.ID(tenantID)).
				Only(ctx)

			if ent.IsNotFound(err) {
				response.Forbidden(
					c,
					"Organization is unavailable",
				)
				return
			}

			if err != nil {
				response.InternalServerError(c)
				return
			}

			if string(organization.Status) != "ACTIVE" {
				response.Forbidden(
					c,
					"Organization is inactive",
				)
				return
			}
		}

		// 10. Store database-verified identity in Gin context.
		c.Set("sub", currentUser.ID.String())
		c.Set("user_id", currentUser.ID.String())
		c.Set("role", currentRole)
		c.Set("tenant_id", verifiedTenantID)

		// Store the verified Ent user for the /auth/me handler.
		c.Set("authenticated_user", currentUser)

		c.Next()
	}
}

// RequireRole restricts an endpoint to the specified roles.
func RequireRole(roles ...string) gin.HandlerFunc {
	allowed := make(map[string]bool, len(roles))

	for _, role := range roles {
		allowed[role] = true
	}

	return func(c *gin.Context) {
		role := c.GetString("role")

		if !allowed[role] {
			response.Forbidden(
				c,
				"You do not have permission to access this resource",
			)
			return
		}

		c.Next()
	}
}
