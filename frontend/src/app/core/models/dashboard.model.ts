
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

/**
 * Shared tenant dashboard statistics.
 * Some fields are optional because they differ by role.
 */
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

/**
 * Organization Admin dashboard.
 */
export interface OrganizationAdminDashboardStats
  extends TenantDashboardStats {
  total_users: number;
  active_users: number;
  total_projects: number;
  active_projects: number;
}

/**
 * Project Manager dashboard.
 */
export interface ProjectManagerDashboardStats
  extends TenantDashboardStats {
  total_projects: number;
  active_projects: number;
}

/**
 * Team Member dashboard.
 * Displays only personally assigned task statistics.
 */
export interface TeamMemberDashboardStats
  extends TenantDashboardStats {
}

/**
 * Super Admin dashboard response.
 */
export interface SuperAdminDashboardResponse {
  dashboard: SuperAdminDashboardStats;
}

/**
 * Tenant dashboard response for all three tenant roles.
 */
export interface TenantDashboardResponse {
  dashboard:
    | OrganizationAdminDashboardStats
    | ProjectManagerDashboardStats
    | TeamMemberDashboardStats;
}
