package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestSupportAccessPreservesTenantIdentity(t *testing.T) {
	router := gin.New()

	router.Use(func(c *gin.Context) {
		c.Set("role", "ORG_ADMIN")
		c.Set("tenant_id", "acme-verified-tenant")
		c.Next()
	})

	router.Use(SupportAccess(nil))

	router.GET("/tenant", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"tenant_id": c.GetString("tenant_id"),
		})
	})

	req := httptest.NewRequest(http.MethodGet, "/tenant", nil)

	// Attempt to override the verified tenant.
	req.Header.Set("X-Tenant-Id", "another-tenant")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}

	expected := `"tenant_id":"acme-verified-tenant"`

	if !contains(recorder.Body.String(), expected) {
		t.Fatalf(
			"tenant identity was changed: got %s",
			recorder.Body.String(),
		)
	}
}

func TestSupportAccessRejectsTenantUserWithoutTenant(t *testing.T) {
	router := gin.New()

	router.Use(func(c *gin.Context) {
		c.Set("role", "ORG_ADMIN")
		c.Set("tenant_id", "")
		c.Next()
	})

	router.Use(SupportAccess(nil))

	router.GET("/tenant", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/tenant", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf(
			"expected 403, got %d",
			recorder.Code,
		)
	}
}

func TestSupportAccessRequiresTenantHeaderForSuperAdmin(t *testing.T) {
	router := gin.New()

	router.Use(func(c *gin.Context) {
		c.Set("role", "SUPER_ADMIN")
		c.Set("user_id", "super-admin-id")
		c.Next()
	})

	router.Use(SupportAccess(nil))

	router.GET("/tenant", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/tenant", nil)
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected 400, got %d",
			recorder.Code,
		)
	}
}

func TestSupportAccessRejectsInvalidTenantHeader(t *testing.T) {
	router := gin.New()

	router.Use(func(c *gin.Context) {
		c.Set("role", "SUPER_ADMIN")
		c.Set("user_id", "super-admin-id")
		c.Next()
	})

	router.Use(SupportAccess(nil))

	router.GET("/tenant", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodGet, "/tenant", nil)
	req.Header.Set("X-Tenant-Id", "invalid-uuid")

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected 400, got %d",
			recorder.Code,
		)
	}
}

func contains(value, substring string) bool {
	return len(value) >= len(substring) &&
		findSubstring(value, substring)
}

func findSubstring(value, substring string) bool {
	for i := 0; i+len(substring) <= len(value); i++ {
		if value[i:i+len(substring)] == substring {
			return true
		}
	}

	return false
}
