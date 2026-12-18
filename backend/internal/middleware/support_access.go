package middleware

import (
"context"
"net/http"
"time"

"github.com/gin-gonic/gin"
"github.com/google/uuid"

"github.com/projectsphere/backend/ent"
"github.com/projectsphere/backend/ent/supportaccessgrant"
)

func SupportAccess(client *ent.Client) gin.HandlerFunc {
return func(c *gin.Context) {
role := c.GetString("role")
if role != "SUPER_ADMIN" {
c.Next()
return
}
target := c.GetHeader("X-Tenant-Id")
if target == "" {
c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "X-Tenant-Id required for SUPER_ADMIN tenant access"})
return
}
tid, err := uuid.Parse(target)
if err != nil {
c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "invalid X-Tenant-Id"})
return
}
sub := c.GetString("sub")
uid, err := uuid.Parse(sub)
if err != nil {
c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "invalid sub"})
return
}
ctx := context.Background()
grant, err := client.SupportAccessGrant.Query().
Where(
supportaccessgrant.TenantID(tid),
supportaccessgrant.GrantedTo(uid),
supportaccessgrant.RevokedAtIsNil(),
supportaccessgrant.ExpiresAtGT(time.Now()),
).
First(ctx)
if err != nil {
c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "no active support access grant"})
return
}
_, _ = client.AuditLog.Create().
SetTenantID(tid).
SetActorID(uid).
SetAction("support_access").
SetEntityType("tenant").
SetEntityID(tid).
SetMetadata(map[string]interface{}{"grant_id": grant.ID.String(), "path": c.Request.URL.Path}).
Save(ctx)
c.Set("tenant_id", tid.String())
c.Next()
}
}
