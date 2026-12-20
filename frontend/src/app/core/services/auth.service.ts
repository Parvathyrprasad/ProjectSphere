
import { computed, inject, Injectable, signal } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Router } from '@angular/router';
import { Observable, finalize, map, tap } from 'rxjs';

import {
  AuthUser,
  LoginRequest,
  LoginResponse,
  MeResponse,
} from '../models/auth.model';

const API_URL = 'http://localhost:8080/api/v1';

export const AUTH_TOKEN_KEY = 'projectsphere_access_token';

@Injectable({
  providedIn: 'root',
})
export class AuthService {
  private readonly http = inject(HttpClient);
  private readonly router = inject(Router);

  // Private authentication state
  private readonly userState = signal<AuthUser | null>(null);
  private readonly tokenState = signal<string | null>(this.readToken());
  private readonly loadingState = signal(false);

  // Public read-only signals
  readonly user = this.userState.asReadonly();
  readonly accessToken = this.tokenState.asReadonly();
  readonly isLoading = this.loadingState.asReadonly();

  readonly isAuthenticated = computed(
    () => this.tokenState() !== null,
  );

  readonly role = computed(
    () => this.userState()?.role ?? null,
  );

  // Authenticate using the backend login endpoint
  login(credentials: LoginRequest): Observable<LoginResponse> {
    this.loadingState.set(true);

    return this.http
      .post<LoginResponse>(`${API_URL}/auth/login`, credentials)
      .pipe(
        tap((response) => {
          this.saveToken(response.token);
          this.userState.set(response.user);
        }),
        finalize(() => this.loadingState.set(false)),
      );
  }

  // Retrieve the currently authenticated user's profile
  getCurrentUser(): Observable<AuthUser> {
    return this.http
      .get<MeResponse>(`${API_URL}/auth/me`)
      .pipe(
        map((response) => response.user),
        tap((user) => this.userState.set(user)),
      );
  }

  // Clear authentication state without navigation
  clearSession(): void {
    this.saveToken(null);
    this.userState.set(null);
  }

  // Logout and navigate to login
  logout(): void {
    this.clearSession();
    void this.router.navigate(['/login']);
  }

  // Save or remove the access token
  private saveToken(token: string | null): void {
    this.tokenState.set(token);

    try {
      if (typeof sessionStorage !== 'undefined') {
        if (token) {
          sessionStorage.setItem(AUTH_TOKEN_KEY, token);
        } else {
          sessionStorage.removeItem(AUTH_TOKEN_KEY);
        }
      }
    } catch {
      // Keep in-memory state if browser storage is unavailable.
    }
  }

  // Restore token from the current browser session
  private readToken(): string | null {
    try {
      if (typeof sessionStorage !== 'undefined') {
        return sessionStorage.getItem(AUTH_TOKEN_KEY);
      }

      return null;
    } catch {
      return null;
    }
  }
}

