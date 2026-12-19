package handler

import (
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/ent/tenant"
	"github.com/projectsphere/backend/ent/user"
	"github.com/projectsphere/backend/internal/response"
	projectjwt "github.com/projectsphere/backend/pkg/jwt"
	"golang.org/x/crypto/bcrypt"
)

const loginTokenExpiry = 24 * time.Hour

type AuthHandler struct {
	Client    *ent.Client
	JWTSecret string
}

type loginReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// Login authenticates a user and returns a JWT.
func (h *AuthHandler) Login(c *gin.Context) {
	ctx := c.Request.Context()

	// 1. Validate the request.
	var req loginReq

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "A valid email and password are required")
		return
	}

	req.Email = strings.TrimSpace(req.Email)

	// 2. Find the user.
	u, err := h.Client.User.Query().
		Where(user.Email(req.Email)).
		Only(ctx)

	if ent.IsNotFound(err) {
		response.Unauthorized(c, "Invalid email or password")
		return
	}

	if err != nil {
		log.Printf("login: user lookup failed: %v", err)
		response.InternalServerError(c)
		return
	}

	// 3. Verify the password using bcrypt.
	if err := bcrypt.CompareHashAndPassword(
		[]byte(u.PasswordHash),
		[]byte(req.Password),
	); err != nil {
		response.Unauthorized(c, "Invalid email or password")
		return
	}

	// 4. Reject inactive users.
	if !u.IsActive {
		response.Forbidden(c, "User account is inactive")
		return
	}

	role := string(u.Role)
	tenantID := ""

	// 5. Validate Super Admin or tenant-user identity.
	if role == projectjwt.SuperAdmin {
		if u.TenantID != nil {
			log.Printf("login: invalid Super Admin tenant configuration")
			response.Forbidden(c, "Invalid account configuration")
			return
		}
	} else {
		if u.TenantID == nil {
			response.Forbidden(
				c,
				"User account is not assigned to an organization",
			)
			return
		}

		tenantID = u.TenantID.String()

		// 6. Verify that the organization is active.
		organization, err := h.Client.Tenant.Query().
			Where(tenant.ID(*u.TenantID)).
			Only(ctx)

		if ent.IsNotFound(err) {
			response.Forbidden(c, "Organization is unavailable")
			return
		}

		if err != nil {
			log.Printf("login: tenant lookup failed: %v", err)
			response.InternalServerError(c)
			return
		}

		if string(organization.Status) != "ACTIVE" {
			response.Forbidden(c, "Organization is inactive")
			return
		}
	}

	// 7. Generate the JWT.
	token, err := projectjwt.Generate(
		u.ID.String(),
		role,
		tenantID,
		h.JWTSecret,
		loginTokenExpiry,
	)

	if err != nil {
		log.Printf("login: JWT generation failed: %v", err)
		response.InternalServerError(c)
		return
	}

	// 8. Return the token and user information.
	c.JSON(http.StatusOK, gin.H{
		"token":      token,
		"token_type": "Bearer",
		"expires_in": int64(loginTokenExpiry.Seconds()),
		"user": gin.H{
			"id":        u.ID.String(),
			"email":     u.Email,
			"full_name": u.FullName,
			"role":      role,
			"tenant_id": tenantID,
		},
	})
}

// Me returns the currently authenticated user's profile.
// The user is obtained from the verified authentication middleware.
func (h *AuthHandler) Me(c *gin.Context) {
	value, exists := c.Get("authenticated_user")

	if !exists {
		response.InternalServerError(c)
		return
	}

	u, ok := value.(*ent.User)
	if !ok || u == nil {
		response.InternalServerError(c)
		return
	}

	tenantID := ""

	if u.TenantID != nil {
		tenantID = u.TenantID.String()
	}

	c.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"id":        u.ID.String(),
			"email":     u.Email,
			"full_name": u.FullName,
			"role":      string(u.Role),
			"tenant_id": tenantID,
			"is_active": u.IsActive,
		},
	})
}
