package handler

import (
"context"
"net/http"
"time"

"github.com/gin-gonic/gin"
"github.com/golang-jwt/jwt/v5"
"golang.org/x/crypto/bcrypt"

"github.com/projectsphere/backend/ent"
"github.com/projectsphere/backend/ent/user"
"github.com/projectsphere/backend/internal/middleware"
)

type AuthHandler struct {
Client    *ent.Client
JWTSecret string
}

type loginReq struct {
Email    string `json:"email" binding:"required,email"`
Password string `json:"password" binding:"required"`
}

func (h *AuthHandler) Login(c *gin.Context) {
var req loginReq
if err := c.ShouldBindJSON(&req); err != nil {
c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
return
}
u, err := h.Client.User.Query().Where(user.Email(req.Email)).Only(context.Background())
if err != nil {
c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
return
}
if !u.IsActive {
c.JSON(http.StatusForbidden, gin.H{"error": "user deactivated"})
return
}
if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)); err != nil {
c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
return
}

claims := middleware.Claims{
Sub:  u.ID.String(),
Role: string(u.Role),
}
if u.TenantID != nil {
claims.TenantID = u.TenantID.String()
}
claims.ExpiresAt = jwt.NewNumericDate(time.Now().Add(24 * time.Hour))
claims.IssuedAt = jwt.NewNumericDate(time.Now())

tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
signed, err := tok.SignedString([]byte(h.JWTSecret))
if err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"error": "token error"})
return
}
c.JSON(http.StatusOK, gin.H{
"token": signed,
"user": gin.H{
"id":        u.ID.String(),
"email":     u.Email,
"full_name": u.FullName,
"role":      u.Role,
"tenant_id": u.TenantID,
},
})
}
