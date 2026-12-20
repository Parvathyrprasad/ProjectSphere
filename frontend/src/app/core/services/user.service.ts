
import { HttpClient, HttpParams } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import {
  CreateUserRequest,
  CreateUserResponse,
  DeactivateUserResponse,
  OrganizationUser,
  UpdateUserRequest,
  UpdateUserResponse,
  UserListParams,
  UserListResponse,
  UserResponse,
} from '../models/user.model';

const API_URL = 'http://localhost:8080/api/v1/users';

@Injectable({
  providedIn: 'root',
})
export class UserService {
  private readonly http = inject(HttpClient);

  // List users with search, filters, sorting and pagination.
  getUsers(params: UserListParams = {}): Observable<UserListResponse> {
    let httpParams = new HttpParams();

    if (params.search?.trim()) {
      httpParams = httpParams.set('search', params.search.trim());
    }

    if (params.role) {
      httpParams = httpParams.set('role', params.role);
    }

    if (params.is_active !== undefined) {
      httpParams = httpParams.set('is_active', params.is_active);
    }

    if (params.sort_by) {
      httpParams = httpParams.set('sort_by', params.sort_by);
    }

    if (params.sort_order) {
      httpParams = httpParams.set('sort_order', params.sort_order);
    }

    if (params.page !== undefined) {
      httpParams = httpParams.set('page', params.page);
    }

    if (params.page_size !== undefined) {
      httpParams = httpParams.set('page_size', params.page_size);
    }

    return this.http.get<UserListResponse>(API_URL, {
      params: httpParams,
    });
  }

  // Get one organization user.
  getUser(userId: string): Observable<UserResponse> {
    return this.http.get<UserResponse>(
      `${API_URL}/${encodeURIComponent(userId)}`,
    );
  }

  // Create a new organization user.
  createUser(request: CreateUserRequest): Observable<CreateUserResponse> {
    return this.http.post<CreateUserResponse>(API_URL, request);
  }

  // Update user details, role, password or active status.
  updateUser(
    userId: string,
    request: UpdateUserRequest,
  ): Observable<UpdateUserResponse> {
    return this.http.put<UpdateUserResponse>(
      `${API_URL}/${encodeURIComponent(userId)}`,
      request,
    );
  }

  // Deactivate a user without permanently deleting the record.
  deactivateUser(userId: string): Observable<DeactivateUserResponse> {
    return this.http.delete<DeactivateUserResponse>(
      `${API_URL}/${encodeURIComponent(userId)}`,
    );
  }
}
