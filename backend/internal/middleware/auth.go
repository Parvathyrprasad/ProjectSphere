package middleware

import (
"net/http"
"strings"

"github.com/gin-gonic/gin"
"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
Sub      string `json:"sub"`
Role     string `json:"role"`
TenantID string `json:"tenant_id,omitempty"`
jwt.RegisteredClaims
}

func Auth(jwtSecret string) gin.HandlerFunc {
return func(c *gin.Context) {
h := c.GetHeader("Authorization")
if !strings.HasPrefix(h, "Bearer ") {
c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "missing token"})
return
}
tok := strings.TrimPrefix(h, "Bearer ")
claims := &Claims{}
parsed, err := jwt.ParseWithClaims(tok, claims, func(t *jwt.Token) (interface{}, error) {
return []byte(jwtSecret), nil
})
if err != nil || !parsed.Valid {
c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
return
}
c.Set("sub", claims.Sub)
c.Set("role", claims.Role)
c.Set("tenant_id", claims.TenantID)
c.Next()
}
}

func RequireRole(roles ...string) gin.HandlerFunc {
allowed := map[string]bool{}
for _, r := range roles {
allowed[r] = true
}
return func(c *gin.Context) {
role := c.GetString("role")
if !allowed[role] {
c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
return
}
c.Next()
}
}
