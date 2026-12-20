
import { inject } from '@angular/core';
import { CanActivateFn, Router } from '@angular/router';
import { catchError, map, of } from 'rxjs';

import { AuthService } from '../services/auth.service';

export const authGuard: CanActivateFn = () => {
  const authService = inject(AuthService);
  const router = inject(Router);

  // No token: send the user to login.
  if (!authService.accessToken()) {
    return router.createUrlTree(['/login']);
  }

  // User already verified during this application session.
  if (authService.user()) {
    return true;
  }

  // Verify a restored token with the backend.
  return authService.getCurrentUser().pipe(
    map(() => true),
    catchError(() => {
      authService.clearSession();
      return of(router.createUrlTree(['/login']));
    }),
  );
};
