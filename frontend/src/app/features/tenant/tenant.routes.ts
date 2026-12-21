
import { Routes } from '@angular/router';

import { roleGuard } from '../../core/guards/role.guard';

export const TENANT_ROUTES: Routes = [
  {
    path: '',
    loadComponent: () =>
      import('../../shared/layout/workspace-layout').then(
        (m) => m.WorkspaceLayoutComponent,
      ),
    children: [
      {
        path: '',
        pathMatch: 'full',
        redirectTo: 'dashboard',
      },
      {
        path: 'dashboard',
        loadComponent: () =>
          import('./tenant-home').then(
            (m) => m.TenantHomeComponent,
          ),
        title: 'Tenant Dashboard | ProjectSphere',
      },
      {
        path: 'organization-profile',
        canActivate: [roleGuard],
        data: {
          roles: ['ORG_ADMIN'],
        },
        loadComponent: () =>
          import('./organization-profile/organization-profile').then(
            (m) => m.OrganizationProfileComponent,
          ),
        title: 'Organization Profile | ProjectSphere',
      },
      {
        path: 'projects',
        loadComponent: () =>
          import('./projects/project-management').then(
            (m) => m.ProjectManagementComponent,
          ),
        title: 'Project Management | ProjectSphere',
      },
      {
        path: 'tasks',
        loadComponent: () =>
          import('./tasks/task-management').then(
            (m) => m.TaskManagementComponent,
          ),
        title: 'Task Management | ProjectSphere',
      },
      {
        path: 'tasks/:id',
        loadComponent: () =>
          import('./tasks/task-details').then(
            (m) => m.TaskDetailsComponent,
          ),
        title: 'Task Details | ProjectSphere',
      },
      {
        path: 'notifications',
        loadComponent: () =>
          import('./notifications/notification-list').then(
            (m) => m.NotificationListComponent,
          ),
        title: 'Notifications | ProjectSphere',
      },

      // Tenant Audit Logs: Organization Admin only
      {
        path: 'audit-logs',
        canActivate: [roleGuard],
        data: {
          roles: ['ORG_ADMIN'],
        },
        loadComponent: () =>
          import('./audit-logs/audit-logs').then(
            (m) => m.AuditLogsComponent,
          ),
        title: 'Audit Logs | ProjectSphere',
      },

      // User Management: Organization Admin only
      {
        path: 'users',
        canActivate: [roleGuard],
        data: {
          roles: ['ORG_ADMIN'],
        },
        loadComponent: () =>
          import('./users/user-management').then(
            (m) => m.UserManagementComponent,
          ),
        title: 'User Management | ProjectSphere',
      },
    ],
  },
];
