package service

import (
	"strings"
	"testing"
)

func TestValidateTaskInput(t *testing.T) {
	tests := []struct {
		name        string
		title       string
		description string
		wantError   bool
	}{
		{"valid input", "Prepare report", "Monthly report", false},
		{"empty title", "", "Description", true},
		{"title exceeds 200 characters", strings.Repeat("a", 201), "", true},
		{"description exceeds 10000 characters", "Task", strings.Repeat("a", 10001), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTaskInput(tt.title, tt.description)
			if (err != nil) != tt.wantError {
				t.Fatalf("wantError=%v, got error=%v", tt.wantError, err)
			}
		})
	}
}

func TestValidateTaskStatus(t *testing.T) {
	validStatuses := []string{"TODO", "IN_PROGRESS", "REVIEW", "DONE"}

	for _, status := range validStatuses {
		t.Run(status, func(t *testing.T) {
			if err := validateTaskStatus(status); err != nil {
				t.Fatalf("expected %q to be valid: %v", status, err)
			}
		})
	}

	for _, status := range []string{"PENDING", "CANCELLED", "done", ""} {
		t.Run("invalid_"+status, func(t *testing.T) {
			if err := validateTaskStatus(status); err == nil {
				t.Fatalf("expected %q to be rejected", status)
			}
		})
	}
}

func TestValidateTaskPriority(t *testing.T) {
	for _, priority := range []string{"LOW", "MEDIUM", "HIGH"} {
		t.Run(priority, func(t *testing.T) {
			if err := validateTaskPriority(priority); err != nil {
				t.Fatalf("expected %q to be valid: %v", priority, err)
			}
		})
	}

	for _, priority := range []string{"URGENT", "CRITICAL", ""} {
		t.Run("invalid_"+priority, func(t *testing.T) {
			if err := validateTaskPriority(priority); err == nil {
				t.Fatalf("expected %q to be rejected", priority)
			}
		})
	}
}
