package handler

import (
"context"
"net/http"
"time"

"github.com/gin-gonic/gin"
"github.com/google/uuid"

"github.com/projectsphere/backend/ent"
)

type GrantsHandler struct {
Client *ent.Client
}

type createGrantReq struct {
TenantID  string `json:"tenant_id" binding:"required,uuid"`
GrantedTo string `json:"granted_to" binding:"required,uuid"`
Reason    string `json:"reason" binding:"required"`
ExpiresAt string `json:"expires_at" binding:"required"`
}

func (h *GrantsHandler) Create(c *gin.Context) {
var req createGrantReq
if err := c.ShouldBindJSON(&req); err != nil {
c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
return
}
tid, _ := uuid.Parse(req.TenantID)
to, _ := uuid.Parse(req.GrantedTo)
exp, err := time.Parse(time.RFC3339, req.ExpiresAt)
if err != nil {
c.JSON(http.StatusBadRequest, gin.H{"error": "invalid expires_at (use RFC3339)"})
return
}
sub, _ := uuid.Parse(c.GetString("sub"))
g, err := h.Client.SupportAccessGrant.Create().
SetTenantID(tid).
SetGrantedBy(sub).
SetGrantedTo(to).
SetReason(req.Reason).
SetExpiresAt(exp).
Save(context.Background())
if err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
return
}
c.JSON(http.StatusCreated, gin.H{"id": g.ID.String()})
}

func (h *GrantsHandler) List(c *gin.Context) {
grants, err := h.Client.SupportAccessGrant.Query().All(context.Background())
if err != nil {
c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
return
}
c.JSON(http.StatusOK, grants)
}

func (h *GrantsHandler) Revoke(c *gin.Context) {
id, err := uuid.Parse(c.Param("id"))
if err != nil {
c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
return
}
err = h.Client.SupportAccessGrant.UpdateOneID(id).
SetRevokedAt(time.Now()).
Exec(context.Background())
if err != nil {
c.JSON(http.StatusNotFound, gin.H{"error": "grant not found"})
return
}
c.JSON(http.StatusOK, gin.H{"status": "revoked"})
}
