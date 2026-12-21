import { inject } from '@angular/core';
import { ActivatedRouteSnapshot, CanActivateFn, Router } from '@angular/router';
import { catchError, map, of } from 'rxjs';

import { UserRole } from '../models/auth.model';
import { AuthService } from '../services/auth.service';

export const authGuard: CanActivateFn = (route) => {
  const authService = inject(AuthService);
  const router = inject(Router);

  const allowedRoles = route.data['roles'] as UserRole[] | undefined;

  if (!authService.accessToken()) {
    return router.createUrlTree(['/login']);
  }

  const authorize = () => {
    const currentUser = authService.user();

    if (!currentUser) {
      return router.createUrlTree(['/login']);
    }

    if (!allowedRoles?.length || allowedRoles.includes(currentUser.role)) {
      return true;
    }

    const homeRoute =
      currentUser.role === 'SUPER_ADMIN'
        ? '/admin'
        : '/app/dashboard';

    return router.createUrlTree([homeRoute]);
  };

  // User is already verified in this application session.
  if (authService.user()) {
    return authorize();
  }

  // Restore and verify the user before checking route permissions.
  return authService.getCurrentUser().pipe(
    map(() => authorize()),
    catchError(() => {
      authService.clearSession();
      return of(router.createUrlTree(['/login']));
    }),
  );
};
