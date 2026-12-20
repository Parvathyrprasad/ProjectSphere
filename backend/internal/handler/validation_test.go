package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestValidateProjectRequest(t *testing.T) {
	start := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 0, 5)
	beforeStart := start.AddDate(0, 0, -1)

	tests := []struct {
		name        string
		projectName string
		description string
		status      string
		priority    string
		startDate   *time.Time
		endDate     *time.Time
		wantError   bool
	}{
		{"valid project", "Website", "New website", "ACTIVE", "HIGH", &start, &end, false},
		{"empty name", "", "Description", "ACTIVE", "HIGH", nil, nil, true},
		{"name too long", strings.Repeat("a", 201), "", "", "", nil, nil, true},
		{"description too long", "Website", strings.Repeat("a", 5001), "", "", nil, nil, true},
		{"invalid status", "Website", "", "UNKNOWN", "", nil, nil, true},
		{"invalid priority", "Website", "", "", "URGENT", nil, nil, true},
		{"end date before start", "Website", "", "ACTIVE", "MEDIUM", &start, &beforeStart, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateProjectRequest(
				tt.projectName,
				tt.description,
				tt.status,
				tt.priority,
				tt.startDate,
				tt.endDate,
			)

			if (err != nil) != tt.wantError {
				t.Fatalf("wantError=%v, got error=%v", tt.wantError, err)
			}
		})
	}
}

func TestValidateTaskRequest(t *testing.T) {
	tests := []struct {
		name        string
		title       string
		description string
		wantError   bool
	}{
		{"valid task", "Prepare report", "Monthly report", false},
		{"empty title", "", "", true},
		{"title too long", strings.Repeat("a", 201), "", true},
		{"description too long", "Prepare report", strings.Repeat("a", 10001), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTaskRequest(tt.title, tt.description)
			if (err != nil) != tt.wantError {
				t.Fatalf("wantError=%v, got error=%v", tt.wantError, err)
			}
		})
	}
}

func TestValidateTaskStatusRequest(t *testing.T) {
	for _, status := range []string{"TODO", "IN_PROGRESS", "REVIEW", "DONE"} {
		t.Run(status, func(t *testing.T) {
			if err := validateTaskStatusRequest(status); err != nil {
				t.Fatalf("expected valid status %q: %v", status, err)
			}
		})
	}

	for _, status := range []string{"PENDING", "CANCELLED", ""} {
		t.Run("invalid_"+status, func(t *testing.T) {
			if err := validateTaskStatusRequest(status); err == nil {
				t.Fatalf("expected invalid status %q to be rejected", status)
			}
		})
	}
}

func TestValidateTaskPriorityRequest(t *testing.T) {
	for _, priority := range []string{"LOW", "MEDIUM", "HIGH"} {
		t.Run(priority, func(t *testing.T) {
			if err := validateTaskPriorityRequest(priority); err != nil {
				t.Fatalf("expected valid priority %q: %v", priority, err)
			}
		})
	}

	for _, priority := range []string{"URGENT", "CRITICAL", ""} {
		t.Run("invalid_"+priority, func(t *testing.T) {
			if err := validateTaskPriorityRequest(priority); err == nil {
				t.Fatalf("expected invalid priority %q to be rejected", priority)
			}
		})
	}
}

func TestLoginRejectsInvalidRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	authHandler := &AuthHandler{
		JWTSecret: "unused-for-invalid-request-tests",
	}
	router.POST("/login", authHandler.Login)

	tests := []struct {
		name string
		body string
	}{
		{"malformed JSON", `{"email":`},
		{"invalid email", `{"email":"not-an-email","password":"secret"}`},
		{"missing password", `{"email":"user@example.com"}`},
		{"missing email", `{"password":"secret"}`},
		{"empty request", `{}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(
				http.MethodPost,
				"/login",
				strings.NewReader(tt.body),
			)
			req.Header.Set("Content-Type", "application/json")

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, req)

			if recorder.Code != http.StatusBadRequest {
				t.Fatalf(
					"expected 400 for %s, got %d: %s",
					tt.name,
					recorder.Code,
					recorder.Body.String(),
				)
			}
		})
	}
}
