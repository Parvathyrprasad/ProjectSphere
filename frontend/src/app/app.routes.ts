
import { Routes } from '@angular/router';

import { authGuard } from './core/guards/auth.guard';
import { roleGuard } from './core/guards/role.guard';
import { UserRole } from './core/models/auth.model';

export const routes: Routes = [
  // Common login page
  {
    path: 'login',
    loadComponent: () =>
      import('./features/auth/login/login').then(
        (m) => m.LoginComponent,
      ),
  },

  // Super Admin workspace
  {
    path: 'admin',
    canActivate: [authGuard, roleGuard],
    data: {
      roles: ['SUPER_ADMIN'] satisfies UserRole[],
    },
    loadChildren: () =>
      import('./features/super-admin/super-admin.routes').then(
        (m) => m.SUPER_ADMIN_ROUTES,
      ),
  },

  // Tenant workspace
  {
    path: 'app',
    canActivate: [authGuard, roleGuard],
    data: {
      roles: [
        'ORG_ADMIN',
        'PROJECT_MANAGER',
        'TEAM_MEMBER',
      ] satisfies UserRole[],
    },
    loadChildren: () =>
      import('./features/tenant/tenant.routes').then(
        (m) => m.TENANT_ROUTES,
      ),
  },

  // Default route
  {
    path: '',
    pathMatch: 'full',
    redirectTo: 'login',
  },

  // Unknown route
  {
    path: '**',
    redirectTo: 'login',
  },
];
