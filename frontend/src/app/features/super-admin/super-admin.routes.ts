import { Routes } from '@angular/router';

export const SUPER_ADMIN_ROUTES: Routes = [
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
        loadComponent: () =>
          import('./super-admin-home').then(
            (m) => m.SuperAdminHomeComponent,
          ),
        title: 'Super Admin Dashboard | ProjectSphere',
      },
      {
        path: 'tenants',
        loadComponent: () =>
          import('./tenants/tenant-management').then(
            (m) => m.TenantManagementComponent,
          ),
        title: 'Organizations | ProjectSphere',
      },
      {
        path: 'activity-logs',
        loadComponent: () =>
          import('./activity-logs/activity-logs').then(
            (m) => m.ActivityLogsComponent,
          ),
        title: 'Activity Logs | ProjectSphere',
      },
      {
        path: 'platform-settings',
        loadComponent: () =>
          import('./platform-settings/platform-settings').then(
            (m) => m.PlatformSettingsComponent,
          ),
        title: 'Platform Settings | ProjectSphere',
      },
    ],
  },
];