
import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import {
  SuperAdminDashboardResponse,
  TenantDashboardResponse,
} from '../models/dashboard.model';

const API_URL = 'http://localhost:8080/api/v1';

@Injectable({
  providedIn: 'root',
})
export class DashboardService {
  private readonly http = inject(HttpClient);

  // Retrieve platform-wide statistics.
  getSuperAdminDashboard(): Observable<SuperAdminDashboardResponse> {
    return this.http.get<SuperAdminDashboardResponse>(
      `${API_URL}/admin/dashboard`,
    );
  }

  // Retrieve statistics for the authenticated user's organization.
  getTenantDashboard(): Observable<TenantDashboardResponse> {
    return this.http.get<TenantDashboardResponse>(
      `${API_URL}/dashboard`,
    );
  }
}
