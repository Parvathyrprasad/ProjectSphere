
export interface SuperAdminDashboardStats {
  total_tenants: number;
  active_tenants: number;
  inactive_tenants: number;

  total_users: number;
  active_users: number;
  inactive_users: number;

  total_projects: number;
  total_tasks: number;
}

export interface TenantDashboardStats {
  total_users?: number;
  active_users?: number;

  total_projects?: number;
  active_projects?: number;

  total_tasks: number;
  todo_tasks: number;
  in_progress_tasks: number;
  review_tasks: number;
  done_tasks: number;
  overdue_tasks: number;
}

export interface ProjectManagerDashboardStats
  extends TenantDashboardStats {
}

export interface TeamMemberDashboardStats
  extends TenantDashboardStats {
  // Statistics are restricted to tasks assigned
  // to the authenticated Team Member.
}

export interface SuperAdminDashboardResponse {
  dashboard: SuperAdminDashboardStats;
}

export interface TenantDashboardResponse {
  dashboard:
    | TenantDashboardStats
    | ProjectManagerDashboardStats
    | TeamMemberDashboardStats;
}
