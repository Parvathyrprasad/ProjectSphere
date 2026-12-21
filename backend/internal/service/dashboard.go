package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/projectsphere/backend/internal/repository"
)

// DashboardService handles dashboard business logic.
type DashboardService struct {
	repository *repository.DashboardRepository
}

// NewDashboardService creates a new DashboardService.
func NewDashboardService(
	dashboardRepository *repository.DashboardRepository,
) *DashboardService {
	return &DashboardService{
		repository: dashboardRepository,
	}
}

// SuperAdminDashboard retrieves platform-wide statistics.
func (s *DashboardService) SuperAdminDashboard(
	ctx context.Context,
) (*repository.SuperAdminDashboardStats, error) {
	if s.repository == nil {
		return nil, fmt.Errorf("dashboard repository is not configured")
	}

	stats, err := s.repository.SuperAdmin(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"retrieving Super Admin dashboard: %w",
			err,
		)
	}

	return stats, nil
}

// TenantDashboard retrieves statistics for one organization.
func (s *DashboardService) TenantDashboard(
	ctx context.Context,
	tenantID uuid.UUID,
) (*repository.TenantDashboardStats, error) {
	if s.repository == nil {
		return nil, fmt.Errorf("dashboard repository is not configured")
	}

	if tenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	stats, err := s.repository.Tenant(ctx, tenantID)
	if err != nil {
		return nil, fmt.Errorf(
			"retrieving tenant dashboard: %w",
			err,
		)
	}

	return stats, nil
}

// ProjectManagerDashboard retrieves statistics for projects
// managed by one user within their organization.
func (s *DashboardService) ProjectManagerDashboard(
	ctx context.Context,
	tenantID uuid.UUID,
	managerID uuid.UUID,
) (*repository.ProjectManagerDashboardStats, error) {
	if s.repository == nil {
		return nil, fmt.Errorf("dashboard repository is not configured")
	}

	if tenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	if managerID == uuid.Nil {
		return nil, fmt.Errorf("valid manager ID is required")
	}

	stats, err := s.repository.ProjectManager(
		ctx,
		tenantID,
		managerID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"retrieving Project Manager dashboard: %w",
			err,
		)
	}

	return stats, nil
}

// TeamMemberDashboard retrieves statistics for tasks assigned
// to one Team Member within their organization.
func (s *DashboardService) TeamMemberDashboard(
	ctx context.Context,
	tenantID uuid.UUID,
	memberID uuid.UUID,
) (*repository.TeamMemberDashboardStats, error) {
	if s.repository == nil {
		return nil, fmt.Errorf("dashboard repository is not configured")
	}

	if tenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	if memberID == uuid.Nil {
		return nil, fmt.Errorf("valid Team Member ID is required")
	}

	stats, err := s.repository.TeamMember(
		ctx,
		tenantID,
		memberID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"retrieving Team Member dashboard: %w",
			err,
		)
	}

	return stats, nil
}
