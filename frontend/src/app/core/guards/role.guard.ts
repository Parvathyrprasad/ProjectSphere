
import { inject } from '@angular/core';
import { CanActivateFn, Router } from '@angular/router';

import { UserRole } from '../models/auth.model';
import { AuthService } from '../services/auth.service';

export const roleGuard: CanActivateFn = (route) => {
  const authService = inject(AuthService);
  const router = inject(Router);

  const allowedRoles = route.data['roles'] as UserRole[] | undefined;
  const currentUser = authService.user();

  if (!currentUser) {
    return router.createUrlTree(['/login']);
  }

  // No role restriction configured.
  if (!allowedRoles?.length) {
    return true;
  }

  // Allow users with an authorized role.
  if (allowedRoles.includes(currentUser.role)) {
    return true;
  }

  // Redirect unauthorized users to their own workspace.
  const homeRoute =
    currentUser.role === 'SUPER_ADMIN'
      ? '/admin'
      : '/app/dashboard';

  return router.createUrlTree([homeRoute]);
};
