package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/projectsphere/backend/ent"
	"github.com/projectsphere/backend/ent/project"
	"github.com/projectsphere/backend/ent/task"
	"github.com/projectsphere/backend/ent/tenant"
	"github.com/projectsphere/backend/ent/user"
)

// DashboardRepository handles dashboard database queries.
type DashboardRepository struct {
	client *ent.Client
}

// SuperAdminDashboardStats contains platform-wide statistics.
type SuperAdminDashboardStats struct {
	TotalTenants    int `json:"total_tenants"`
	ActiveTenants   int `json:"active_tenants"`
	InactiveTenants int `json:"inactive_tenants"`

	TotalUsers    int `json:"total_users"`
	ActiveUsers   int `json:"active_users"`
	InactiveUsers int `json:"inactive_users"`

	TotalProjects int `json:"total_projects"`
	TotalTasks    int `json:"total_tasks"`
}

// TenantDashboardStats contains organization-specific statistics.
type TenantDashboardStats struct {
	TotalUsers  int `json:"total_users"`
	ActiveUsers int `json:"active_users"`

	TotalProjects  int `json:"total_projects"`
	ActiveProjects int `json:"active_projects"`

	TotalTasks      int `json:"total_tasks"`
	TodoTasks       int `json:"todo_tasks"`
	InProgressTasks int `json:"in_progress_tasks"`
	ReviewTasks     int `json:"review_tasks"`
	DoneTasks       int `json:"done_tasks"`
	OverdueTasks    int `json:"overdue_tasks"`
}

// ProjectManagerDashboardStats contains statistics
// limited to projects managed by one Project Manager.
type ProjectManagerDashboardStats struct {
	TotalProjects  int `json:"total_projects"`
	ActiveProjects int `json:"active_projects"`

	TotalTasks      int `json:"total_tasks"`
	TodoTasks       int `json:"todo_tasks"`
	InProgressTasks int `json:"in_progress_tasks"`
	ReviewTasks     int `json:"review_tasks"`
	DoneTasks       int `json:"done_tasks"`
	OverdueTasks    int `json:"overdue_tasks"`
}

// TeamMemberDashboardStats contains statistics for tasks
// assigned to one Team Member within their organization.
type TeamMemberDashboardStats struct {
	TotalTasks      int `json:"total_tasks"`
	TodoTasks       int `json:"todo_tasks"`
	InProgressTasks int `json:"in_progress_tasks"`
	ReviewTasks     int `json:"review_tasks"`
	DoneTasks       int `json:"done_tasks"`
	OverdueTasks    int `json:"overdue_tasks"`
}

// TeamMember retrieves statistics only for tasks assigned
// to one Team Member within the authenticated organization.
func (r *DashboardRepository) TeamMember(
	ctx context.Context,
	tenantID uuid.UUID,
	memberID uuid.UUID,
) (*TeamMemberDashboardStats, error) {
	if r.client == nil {
		return nil, fmt.Errorf(
			"dashboard repository has no database client",
		)
	}

	if tenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	if memberID == uuid.Nil {
		return nil, fmt.Errorf("valid Team Member ID is required")
	}

	stats := &TeamMemberDashboardStats{}
	var err error

	// All queries are restricted to the authenticated tenant
	// and tasks assigned to the authenticated Team Member.

	stats.TotalTasks, err = r.client.Task.Query().
		Where(
			task.TenantIDEQ(tenantID),
			task.AssigneeIDEQ(memberID),
		).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting assigned tasks: %w", err)
	}

	stats.TodoTasks, err = r.client.Task.Query().
		Where(
			task.TenantIDEQ(tenantID),
			task.AssigneeIDEQ(memberID),
			task.StatusEQ(task.StatusTODO),
		).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting assigned TODO tasks: %w", err)
	}

	stats.InProgressTasks, err = r.client.Task.Query().
		Where(
			task.TenantIDEQ(tenantID),
			task.AssigneeIDEQ(memberID),
			task.StatusEQ(task.StatusIN_PROGRESS),
		).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting assigned IN_PROGRESS tasks: %w", err)
	}

	stats.ReviewTasks, err = r.client.Task.Query().
		Where(
			task.TenantIDEQ(tenantID),
			task.AssigneeIDEQ(memberID),
			task.StatusEQ(task.StatusREVIEW),
		).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting assigned REVIEW tasks: %w", err)
	}

	stats.DoneTasks, err = r.client.Task.Query().
		Where(
			task.TenantIDEQ(tenantID),
			task.AssigneeIDEQ(memberID),
			task.StatusEQ(task.StatusDONE),
		).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting assigned DONE tasks: %w", err)
	}

	now := time.Now()

	stats.OverdueTasks, err = r.client.Task.Query().
		Where(
			task.TenantIDEQ(tenantID),
			task.AssigneeIDEQ(memberID),
			task.DueDateLT(now),
			task.StatusNEQ(task.StatusDONE),
		).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting assigned overdue tasks: %w", err)
	}

	return stats, nil
}

// NewDashboardRepository creates a DashboardRepository.
func NewDashboardRepository(client *ent.Client) *DashboardRepository {
	return &DashboardRepository{
		client: client,
	}
}

// SuperAdmin retrieves platform-wide dashboard statistics.
func (r *DashboardRepository) SuperAdmin(
	ctx context.Context,
) (*SuperAdminDashboardStats, error) {

	if r.client == nil {
		return nil, fmt.Errorf(
			"dashboard repository has no database client",
		)
	}

	stats := &SuperAdminDashboardStats{}

	var err error

	// 1. Count all tenants.
	stats.TotalTenants, err = r.client.Tenant.Query().
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting tenants: %w", err)
	}

	// 2. Count active tenants.
	stats.ActiveTenants, err = r.client.Tenant.Query().
		Where(tenant.StatusEQ(tenant.StatusACTIVE)).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting active tenants: %w", err)
	}

	// 3. Count inactive tenants.
	stats.InactiveTenants, err = r.client.Tenant.Query().
		Where(tenant.StatusEQ(tenant.StatusINACTIVE)).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting inactive tenants: %w", err)
	}

	// 4. Count organization users.
	// Platform Super Admin accounts are excluded.
	stats.TotalUsers, err = r.client.User.Query().
		Where(user.RoleNEQ(user.RoleSUPER_ADMIN)).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting organization users: %w", err)
	}

	// 5. Count active organization users.
	stats.ActiveUsers, err = r.client.User.Query().
		Where(
			user.RoleNEQ(user.RoleSUPER_ADMIN),
			user.IsActiveEQ(true),
		).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting active users: %w", err)
	}

	// 6. Calculate inactive organization users.
	stats.InactiveUsers = stats.TotalUsers - stats.ActiveUsers

	// 7. Count all projects.
	stats.TotalProjects, err = r.client.Project.Query().
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting projects: %w", err)
	}

	// 8. Count all tasks.
	stats.TotalTasks, err = r.client.Task.Query().
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting tasks: %w", err)
	}

	return stats, nil
}

// Tenant retrieves dashboard statistics for one organization.
func (r *DashboardRepository) Tenant(
	ctx context.Context,
	tenantID uuid.UUID,
) (*TenantDashboardStats, error) {

	if r.client == nil {
		return nil, fmt.Errorf(
			"dashboard repository has no database client",
		)
	}

	if tenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	stats := &TenantDashboardStats{}

	var err error

	// 1. Count users belonging to this tenant.
	stats.TotalUsers, err = r.client.User.Query().
		Where(user.TenantIDEQ(tenantID)).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting tenant users: %w", err)
	}

	// 2. Count active users belonging to this tenant.
	stats.ActiveUsers, err = r.client.User.Query().
		Where(
			user.TenantIDEQ(tenantID),
			user.IsActiveEQ(true),
		).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting active tenant users: %w", err)
	}

	// 3. Count tenant projects.
	stats.TotalProjects, err = r.client.Project.Query().
		Where(project.TenantIDEQ(tenantID)).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting tenant projects: %w", err)
	}

	// 4. Count active tenant projects.
	stats.ActiveProjects, err = r.client.Project.Query().
		Where(
			project.TenantIDEQ(tenantID),
			project.StatusEQ(project.StatusACTIVE),
		).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting active tenant projects: %w", err)
	}

	// 5. Count all tenant tasks.
	stats.TotalTasks, err = r.client.Task.Query().
		Where(task.TenantIDEQ(tenantID)).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting tenant tasks: %w", err)
	}

	// 6. Count tasks by status.
	stats.TodoTasks, err = r.client.Task.Query().
		Where(
			task.TenantIDEQ(tenantID),
			task.StatusEQ(task.StatusTODO),
		).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting TODO tasks: %w", err)
	}

	stats.InProgressTasks, err = r.client.Task.Query().
		Where(
			task.TenantIDEQ(tenantID),
			task.StatusEQ(task.StatusIN_PROGRESS),
		).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting IN_PROGRESS tasks: %w", err)
	}

	stats.ReviewTasks, err = r.client.Task.Query().
		Where(
			task.TenantIDEQ(tenantID),
			task.StatusEQ(task.StatusREVIEW),
		).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting REVIEW tasks: %w", err)
	}

	stats.DoneTasks, err = r.client.Task.Query().
		Where(
			task.TenantIDEQ(tenantID),
			task.StatusEQ(task.StatusDONE),
		).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting DONE tasks: %w", err)
	}

	// 7. Count overdue tenant tasks.
	// Tasks without due dates are excluded.
	// Completed tasks are not considered overdue.
	now := time.Now()

	stats.OverdueTasks, err = r.client.Task.Query().
		Where(
			task.TenantIDEQ(tenantID),
			task.DueDateLT(now),
			task.StatusNEQ(task.StatusDONE),
		).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting overdue tasks: %w", err)
	}

	return stats, nil
}

// ProjectManager retrieves statistics for projects
// assigned to one Project Manager within their organization.
func (r *DashboardRepository) ProjectManager(
	ctx context.Context,
	tenantID uuid.UUID,
	managerID uuid.UUID,
) (*ProjectManagerDashboardStats, error) {

	if r.client == nil {
		return nil, fmt.Errorf(
			"dashboard repository has no database client",
		)
	}

	if tenantID == uuid.Nil {
		return nil, fmt.Errorf("valid tenant ID is required")
	}

	if managerID == uuid.Nil {
		return nil, fmt.Errorf("valid manager ID is required")
	}

	stats := &ProjectManagerDashboardStats{}

	var err error

	// 1. Count projects assigned to this manager
	// within the authenticated organization.
	stats.TotalProjects, err = r.client.Project.Query().
		Where(
			project.TenantIDEQ(tenantID),
			project.ManagerIDEQ(managerID),
		).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"counting manager projects: %w",
			err,
		)
	}

	// 2. Count active projects assigned to this manager.
	stats.ActiveProjects, err = r.client.Project.Query().
		Where(
			project.TenantIDEQ(tenantID),
			project.ManagerIDEQ(managerID),
			project.StatusEQ(project.StatusACTIVE),
		).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"counting active manager projects: %w",
			err,
		)
	}

	// The following queries count only tasks that belong to
	// projects managed by this user and to this organization.

	// 3. Count all tasks across the manager's projects.
	stats.TotalTasks, err = r.client.Task.Query().
		Where(
			task.TenantIDEQ(tenantID),
			task.HasProjectWith(
				project.TenantIDEQ(tenantID),
				project.ManagerIDEQ(managerID),
			),
		).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"counting manager tasks: %w",
			err,
		)
	}

	// 4. Count TODO tasks.
	stats.TodoTasks, err = r.client.Task.Query().
		Where(
			task.TenantIDEQ(tenantID),
			task.StatusEQ(task.StatusTODO),
			task.HasProjectWith(
				project.TenantIDEQ(tenantID),
				project.ManagerIDEQ(managerID),
			),
		).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"counting manager TODO tasks: %w",
			err,
		)
	}

	// 5. Count IN_PROGRESS tasks.
	stats.InProgressTasks, err = r.client.Task.Query().
		Where(
			task.TenantIDEQ(tenantID),
			task.StatusEQ(task.StatusIN_PROGRESS),
			task.HasProjectWith(
				project.TenantIDEQ(tenantID),
				project.ManagerIDEQ(managerID),
			),
		).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"counting manager IN_PROGRESS tasks: %w",
			err,
		)
	}

	// 6. Count REVIEW tasks.
	stats.ReviewTasks, err = r.client.Task.Query().
		Where(
			task.TenantIDEQ(tenantID),
			task.StatusEQ(task.StatusREVIEW),
			task.HasProjectWith(
				project.TenantIDEQ(tenantID),
				project.ManagerIDEQ(managerID),
			),
		).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"counting manager REVIEW tasks: %w",
			err,
		)
	}

	// 7. Count DONE tasks.
	stats.DoneTasks, err = r.client.Task.Query().
		Where(
			task.TenantIDEQ(tenantID),
			task.StatusEQ(task.StatusDONE),
			task.HasProjectWith(
				project.TenantIDEQ(tenantID),
				project.ManagerIDEQ(managerID),
			),
		).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"counting manager DONE tasks: %w",
			err,
		)
	}

	// 8. Count overdue tasks across the manager's projects.
	// Tasks without due dates are excluded.
	// Completed tasks are not considered overdue.
	now := time.Now()

	stats.OverdueTasks, err = r.client.Task.Query().
		Where(
			task.TenantIDEQ(tenantID),
			task.DueDateLT(now),
			task.StatusNEQ(task.StatusDONE),
			task.HasProjectWith(
				project.TenantIDEQ(tenantID),
				project.ManagerIDEQ(managerID),
			),
		).
		Count(ctx)
	if err != nil {
		return nil, fmt.Errorf(
			"counting manager overdue tasks: %w",
			err,
		)
	}

	return stats, nil
}
