package middleware

import (
"net/http"

"github.com/gin-gonic/gin"
)

// CORS sets Access-Control-* headers using the provided origins allow-list.
// If origins is empty, allow the FrontendURL as a default.
func CORS(origins []string, frontendURL string) gin.HandlerFunc {
allowed := origins
if len(allowed) == 0 && frontendURL != "" {
allowed = []string{frontendURL}
}
allowAll := false
for _, o := range allowed {
if o == "*" {
allowAll = true
}
}
return func(c *gin.Context) {
origin := c.GetHeader("Origin")
if allowAll {
c.Header("Access-Control-Allow-Origin", "*")
} else if origin != "" {
for _, o := range allowed {
if o == origin {
c.Header("Access-Control-Allow-Origin", origin)
c.Header("Vary", "Origin")
break
}
}
}
c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type")
c.Header("Access-Control-Allow-Credentials", "true")
if c.Request.Method == http.MethodOptions {
c.AbortWithStatus(http.StatusNoContent)
return
}
c.Next()
}
}
