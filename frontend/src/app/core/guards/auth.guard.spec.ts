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

  function executeGuard(data: Record<string, unknown> = {}) {
    return TestBed.runInInjectionContext(() =>
      authGuard(
        { data } as ActivatedRouteSnapshot,
        {} as RouterStateSnapshot,
      ),
    );
  }

  it('redirects to login when there is no access token', () => {
    authServiceMock.accessToken.mockReturnValue(null);

    const router = TestBed.inject(Router);
    const result = executeGuard();

    expect(result).toEqual(router.createUrlTree(['/login']));
    expect(authServiceMock.getCurrentUser).not.toHaveBeenCalled();
  });

  it('allows access when a verified user has no route role restriction', () => {
    authServiceMock.accessToken.mockReturnValue('valid-token');
    authServiceMock.user.mockReturnValue({
      id: 'user-1',
      role: 'ORG_ADMIN',
    });

    expect(executeGuard()).toBe(true);
    expect(authServiceMock.getCurrentUser).not.toHaveBeenCalled();
  });

  it('allows a user whose role is permitted by the route', () => {
    authServiceMock.accessToken.mockReturnValue('valid-token');
    authServiceMock.user.mockReturnValue({
      id: 'user-1',
      role: 'SUPER_ADMIN',
    });

    expect(executeGuard({ roles: ['SUPER_ADMIN'] })).toBe(true);
  });

  it('redirects an authenticated user with the wrong role to their workspace', () => {
    authServiceMock.accessToken.mockReturnValue('valid-token');
    authServiceMock.user.mockReturnValue({
      id: 'user-1',
      role: 'TEAM_MEMBER',
    });

    const router = TestBed.inject(Router);
    const result = executeGuard({ roles: ['SUPER_ADMIN'] });

    expect(result).toEqual(router.createUrlTree(['/app/dashboard']));
  });

  it('restores the user before checking route roles', async () => {
    authServiceMock.accessToken.mockReturnValue('restored-token');
    authServiceMock.user.mockReturnValue(null);

    authServiceMock.getCurrentUser.mockImplementation(() => {
      authServiceMock.user.mockReturnValue({
        id: 'user-1',
        role: 'ORG_ADMIN',
      });

      return of({
        id: 'user-1',
        role: 'ORG_ADMIN',
      });
    });

    const result = executeGuard({
      roles: ['ORG_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'],
    }) as Observable<boolean | UrlTree>;

    await expect(firstValueFrom(result)).resolves.toBe(true);
    expect(authServiceMock.getCurrentUser).toHaveBeenCalledOnce();
  });

  it('redirects a restored user when their role is not permitted', async () => {
    authServiceMock.accessToken.mockReturnValue('restored-token');
    authServiceMock.user.mockReturnValue(null);

    authServiceMock.getCurrentUser.mockImplementation(() => {
      authServiceMock.user.mockReturnValue({
        id: 'user-1',
        role: 'TEAM_MEMBER',
      });

      return of({
        id: 'user-1',
        role: 'TEAM_MEMBER',
      });
    });

    const router = TestBed.inject(Router);

    const result = executeGuard({
      roles: ['SUPER_ADMIN'],
    }) as Observable<boolean | UrlTree>;

    await expect(firstValueFrom(result)).resolves.toEqual(
      router.createUrlTree(['/app/dashboard']),
    );
  });

  it('clears the session and redirects when token verification fails', async () => {
    authServiceMock.accessToken.mockReturnValue('expired-token');
    authServiceMock.user.mockReturnValue(null);
    authServiceMock.getCurrentUser.mockReturnValue(
      throwError(() => new Error('Unauthorized')),
    );

    const router = TestBed.inject(Router);

    const result = executeGuard() as Observable<boolean | UrlTree>;
    const redirect = await firstValueFrom(result);

    expect(authServiceMock.clearSession).toHaveBeenCalledOnce();
    expect(redirect).toEqual(router.createUrlTree(['/login']));
  });
});
