package service

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/projectsphere/backend/internal/repository"
)

func TestProjectServiceCreateRejectsMissingIdentity(t *testing.T) {
	tests := []struct {
		name   string
		params repository.ProjectCreateParams
		want   string
	}{
		{
			name: "missing tenant",
			params: repository.ProjectCreateParams{
				ActorID:   uuid.New(),
				ManagerID: uuid.New(),
			},
			want: "valid tenant ID is required",
		},
		{
			name: "missing actor",
			params: repository.ProjectCreateParams{
				TenantID:  uuid.New(),
				ManagerID: uuid.New(),
			},
			want: "valid authenticated user ID is required",
		},
		{
			name: "missing manager",
			params: repository.ProjectCreateParams{
				TenantID: uuid.New(),
				ActorID:  uuid.New(),
			},
			want: "valid project manager ID is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &ProjectService{
				repository: &repository.ProjectRepository{},
			}

			_, err := svc.Create(context.Background(), tt.params)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected error containing %q, got %v", tt.want, err)
			}
		})
	}
}

func TestProjectServiceUpdateRejectsMissingIdentity(t *testing.T) {
	tests := []struct {
		name   string
		params repository.ProjectUpdateParams
		want   string
	}{
		{
			name: "missing tenant",
			params: repository.ProjectUpdateParams{
				ActorID:   uuid.New(),
				ProjectID: uuid.New(),
			},
			want: "valid tenant ID is required",
		},
		{
			name: "missing actor",
			params: repository.ProjectUpdateParams{
				TenantID:  uuid.New(),
				ProjectID: uuid.New(),
			},
			want: "valid authenticated user ID is required",
		},
		{
			name: "missing project",
			params: repository.ProjectUpdateParams{
				TenantID: uuid.New(),
				ActorID:  uuid.New(),
			},
			want: "valid project ID is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &ProjectService{
				repository: &repository.ProjectRepository{},
			}

			_, err := svc.Update(context.Background(), tt.params)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected error containing %q, got %v", tt.want, err)
			}
		})
	}
}

func TestProjectServiceDeleteRejectsMissingIdentity(t *testing.T) {
	tests := []struct {
		name   string
		params repository.ProjectDeleteParams
		want   string
	}{
		{
			name: "missing tenant",
			params: repository.ProjectDeleteParams{
				ActorID:   uuid.New(),
				ProjectID: uuid.New(),
			},
			want: "valid tenant ID is required",
		},
		{
			name: "missing actor",
			params: repository.ProjectDeleteParams{
				TenantID:  uuid.New(),
				ProjectID: uuid.New(),
			},
			want: "valid authenticated user ID is required",
		},
		{
			name: "missing project",
			params: repository.ProjectDeleteParams{
				TenantID: uuid.New(),
				ActorID:  uuid.New(),
			},
			want: "valid project ID is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &ProjectService{
				repository: &repository.ProjectRepository{},
			}

			err := svc.Delete(context.Background(), tt.params)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected error containing %q, got %v", tt.want, err)
			}
		})
	}
}
