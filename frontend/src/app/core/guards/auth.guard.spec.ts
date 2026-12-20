import { TestBed } from '@angular/core/testing';
import {
  ActivatedRouteSnapshot,
  Router,
  RouterStateSnapshot,
  UrlTree,
  provideRouter,
} from '@angular/router';
import { firstValueFrom, Observable, of, throwError } from 'rxjs';

import { AuthService } from '../services/auth.service';
import { authGuard } from './auth.guard';

describe('authGuard', () => {
  let authServiceMock: {
    accessToken: ReturnType<typeof vi.fn>;
    user: ReturnType<typeof vi.fn>;
    getCurrentUser: ReturnType<typeof vi.fn>;
    clearSession: ReturnType<typeof vi.fn>;
  };

  beforeEach(() => {
    authServiceMock = {
      accessToken: vi.fn(),
      user: vi.fn(),
      getCurrentUser: vi.fn(),
      clearSession: vi.fn(),
    };

    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        { provide: AuthService, useValue: authServiceMock },
      ],
    });
  });

  function executeGuard() {
    return TestBed.runInInjectionContext(() =>
      authGuard(
        {} as ActivatedRouteSnapshot,
        {} as RouterStateSnapshot,
      ),
    );
  }

  it('should redirect to login when there is no access token', () => {
    authServiceMock.accessToken.mockReturnValue(null);

    const router = TestBed.inject(Router);
    const result = executeGuard();

    expect(result).toEqual(router.createUrlTree(['/login']));
    expect(authServiceMock.getCurrentUser).not.toHaveBeenCalled();
  });

  it('should allow access when the token and user are already available', () => {
    authServiceMock.accessToken.mockReturnValue('valid-token');
    authServiceMock.user.mockReturnValue({ id: 'user-1' });

    const result = executeGuard();

    expect(result).toBe(true);
    expect(authServiceMock.getCurrentUser).not.toHaveBeenCalled();
  });

  it('should verify a restored token with the backend', async () => {
    authServiceMock.accessToken.mockReturnValue('restored-token');
    authServiceMock.user.mockReturnValue(null);
    authServiceMock.getCurrentUser.mockReturnValue(
      of({ id: 'user-1' }),
    );

    const result = executeGuard() as Observable<boolean>;

    await expect(firstValueFrom(result)).resolves.toBe(true);
    expect(authServiceMock.getCurrentUser).toHaveBeenCalledOnce();
  });

  it('should clear the session and redirect when token verification fails', async () => {
    authServiceMock.accessToken.mockReturnValue('expired-token');
    authServiceMock.user.mockReturnValue(null);
    authServiceMock.getCurrentUser.mockReturnValue(
      throwError(() => new Error('Unauthorized')),
    );

    const router = TestBed.inject(Router);
    const result = executeGuard() as Observable<UrlTree>;

    const redirect = await firstValueFrom(result);

    expect(authServiceMock.clearSession).toHaveBeenCalledOnce();
    expect(redirect).toEqual(router.createUrlTree(['/login']));
  });
});
