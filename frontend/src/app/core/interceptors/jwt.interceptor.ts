
import { HttpInterceptorFn } from '@angular/common/http';
import { AUTH_TOKEN_KEY } from '../services/auth.service';

const API_BASE_URL = 'http://localhost:8080/api/v1';

export const jwtInterceptor: HttpInterceptorFn = (req, next) => {
  let token: string | null = null;

  try {
    token =
      typeof sessionStorage !== 'undefined'
        ? sessionStorage.getItem(AUTH_TOKEN_KEY)
        : null;
  } catch {
    token = null;
  }

  const isBackendRequest = req.url.startsWith(API_BASE_URL);
  const isLoginRequest = req.url.endsWith('/auth/login');

  if (!isBackendRequest || isLoginRequest || !token) {
    return next(req);
  }

  return next(
    req.clone({
      setHeaders: {
        Authorization: `Bearer ${token}`,
      },
    }),
  );
};
