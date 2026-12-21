
import { inject } from '@angular/core';
import { CanActivateFn, Router } from '@angular/router';
import { catchError, map, of } from 'rxjs';

import { UserRole, AuthUser } from '../models/auth.model';
import { AuthService } from '../services/auth.service';

export const roleGuard: CanActivateFn = (route) => {
  const authService = inject(AuthService);
  const router = inject(Router);

  const allowedRoles = route.data['roles'] as UserRole[] | undefined;

  // No saved token means the user must log in.
  if (!authService.accessToken()) {
    return router.createUrlTree(['/login']);
  }

  // Check permissions only after the user is available.
  const checkRole = (currentUser: AuthUser) => {
    if (!allowedRoles?.length) {
      return true;
    }

    if (allowedRoles.includes(currentUser.role)) {
      return true;
    }

    const homeRoute =
      currentUser.role === 'SUPER_ADMIN'
        ? '/admin'
        : '/app/dashboard';

    return router.createUrlTree([homeRoute]);
  };

  // User is already restored.
  const currentUser = authService.user();

  if (currentUser) {
    return checkRole(currentUser);
  }

  // Wait for user restoration before checking permissions.
  return authService.getCurrentUser().pipe(
    map((user) => checkRole(user)),
    catchError(() => {
      authService.clearSession();

      return of(router.createUrlTree(['/login']));
    }),
  );
};
