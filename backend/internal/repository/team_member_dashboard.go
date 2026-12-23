package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/ent/task"
)

// TeamMemberDashboardStats contains statistics for tasks
// assigned to the authenticated team member.
type TeamMemberDashboardStats struct {
	TotalTasks      int `json:"total_tasks"`
	TodoTasks       int `json:"todo_tasks"`
	InProgressTasks int `json:"in_progress_tasks"`
	ReviewTasks     int `json:"review_tasks"`
	DoneTasks       int `json:"done_tasks"`
	OverdueTasks    int `json:"overdue_tasks"`
}

// TeamMember returns statistics only for tasks assigned
// to the specified user within the authenticated tenant.
func (r *DashboardRepository) TeamMember(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
) (*TeamMemberDashboardStats, error) {
	if r.client == nil {
		return nil, fmt.Errorf("dashboard repository has no database client")
	}

	if tenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	if userID == uuid.Nil {
		return nil, fmt.Errorf("valid team member ID is required")
	}

	stats := &TeamMemberDashboardStats{}
	now := time.Now()

	// Every query uses both tenant ID and authenticated assignee ID.
	baseQuery := func() *ent.TaskQuery {
		return r.client.Task.Query().Where(
			task.TenantIDEQ(tenantID),
			task.AssigneeIDEQ(userID),
		)
	}

	var err error

	stats.TotalTasks, err = baseQuery().Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting assigned tasks: %w", err)
	}

	stats.TodoTasks, err = baseQuery().
		Where(task.StatusEQ(task.StatusTODO)).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting assigned TODO tasks: %w", err)
	}

	stats.InProgressTasks, err = baseQuery().
		Where(task.StatusEQ(task.StatusIN_PROGRESS)).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting assigned IN_PROGRESS tasks: %w", err)
	}

	stats.ReviewTasks, err = baseQuery().
		Where(task.StatusEQ(task.StatusREVIEW)).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting assigned REVIEW tasks: %w", err)
	}

	stats.DoneTasks, err = baseQuery().
		Where(task.StatusEQ(task.StatusDONE)).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting assigned DONE tasks: %w", err)
	}

	stats.OverdueTasks, err = baseQuery().
		Where(
			task.DueDateLT(now),
			task.StatusNEQ(task.StatusDONE),
		).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting assigned overdue tasks: %w", err)
	}

	return stats, nil
}
