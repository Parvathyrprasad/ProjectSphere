
import { HttpClient, HttpParams } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import {
  CreateTenantRequest,
  CreateTenantResponse,
  OrganizationProfileResponse,
  TenantListParams,
  TenantListResponse,
  TenantStatus,
  UpdateOrganizationProfileRequest,
  UpdateOrganizationProfileResponse,
  UpdateTenantStatusResponse,
} from '../models/tenant.model';

const API_URL = 'http://localhost:8080/api/v1/admin/tenants';
const ORGANIZATION_PROFILE_API_URL =
  'http://localhost:8080/api/v1/organization/profile';

@Injectable({
  providedIn: 'root',
})
export class TenantService {
  private readonly http = inject(HttpClient);

  // Retrieve organizations with search, status filter and pagination.
  getTenants(params: TenantListParams = {}): Observable<TenantListResponse> {
    let httpParams = new HttpParams();

    if (params.search?.trim()) {
      httpParams = httpParams.set('search', params.search.trim());
    }

    if (params.status) {
      httpParams = httpParams.set('status', params.status);
    }

    if (params.page !== undefined) {
      httpParams = httpParams.set('page', params.page);
    }

    if (params.page_size !== undefined) {
      httpParams = httpParams.set('page_size', params.page_size);
    }

    return this.http.get<TenantListResponse>(API_URL, {
      params: httpParams,
    });
  }

  // Create a new organization.
  createTenant(
    request: CreateTenantRequest,
  ): Observable<CreateTenantResponse> {
    return this.http.post<CreateTenantResponse>(API_URL, request);
  }

  // Activate or deactivate an organization.
  updateTenantStatus(
    tenantId: string,
    status: TenantStatus,
  ): Observable<UpdateTenantStatusResponse> {
    return this.http.patch<UpdateTenantStatusResponse>(
      `${API_URL}/${encodeURIComponent(tenantId)}/status`,
      { status },
    );
  }

  // Retrieve the authenticated organization's profile.
  getMyOrganizationProfile(): Observable<OrganizationProfileResponse> {
    return this.http.get<OrganizationProfileResponse>(
      ORGANIZATION_PROFILE_API_URL,
    );
  }

  // Update the authenticated organization's name and contact email.
  updateMyOrganizationProfile(
    request: UpdateOrganizationProfileRequest,
  ): Observable<UpdateOrganizationProfileResponse> {
    return this.http.put<UpdateOrganizationProfileResponse>(
      ORGANIZATION_PROFILE_API_URL,
      request,
    );
  }
}
