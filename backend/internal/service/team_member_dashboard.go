package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/projectsphere/backend/internal/repository"
)

// TeamMemberDashboard retrieves dashboard statistics
// for tasks assigned to one authenticated team member.
func (s *DashboardService) TeamMemberDashboard(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
) (*repository.TeamMemberDashboardStats, error) {
	if s.repository == nil {
		return nil, fmt.Errorf("dashboard repository is not configured")
	}

	if tenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	if userID == uuid.Nil {
		return nil, fmt.Errorf("valid team member ID is required")
	}

	stats, err := s.repository.TeamMember(
		ctx,
		tenantID,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"retrieving Team Member dashboard: %w",
			err,
		)
	}

	return stats, nil
}
