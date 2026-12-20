
import { HttpClient, HttpParams } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import {
  AuditLogListParams,
  AuditLogListResponse,
} from '../models/audit.model';

const API_URL = 'http://localhost:8080/api/v1';

@Injectable({
  providedIn: 'root',
})
export class AuditService {
  private readonly http = inject(HttpClient);

  // Build query parameters for audit log filtering and pagination.
  private buildParams(params: AuditLogListParams): HttpParams {
    let httpParams = new HttpParams();

    if (params.actor_id) {
      httpParams = httpParams.set('actor_id', params.actor_id);
    }

    if (params.action?.trim()) {
      httpParams = httpParams.set('action', params.action.trim());
    }

    if (params.entity_type?.trim()) {
      httpParams = httpParams.set('entity_type', params.entity_type.trim());
    }

    if (params.entity_id?.trim()) {
      httpParams = httpParams.set('entity_id', params.entity_id.trim());
    }

    if (params.from) {
      httpParams = httpParams.set('from', params.from);
    }

    if (params.to) {
      httpParams = httpParams.set('to', params.to);
    }

    if (params.page !== undefined) {
      httpParams = httpParams.set('page', params.page);
    }

    if (params.page_size !== undefined) {
      httpParams = httpParams.set('page_size', params.page_size);
    }

    return httpParams;
  }

  // Retrieve audit logs belonging to the authenticated organization.
  getTenantAuditLogs(
    params: AuditLogListParams = {},
  ): Observable<AuditLogListResponse> {
    return this.http.get<AuditLogListResponse>(
      `${API_URL}/audit-logs`,
      {
        params: this.buildParams(params),
      },
    );
  }

  // Retrieve audit logs across all tenants (Super Admin only).
  getPlatformAuditLogs(
    params: AuditLogListParams = {},
  ): Observable<AuditLogListResponse> {
    return this.http.get<AuditLogListResponse>(
      `${API_URL}/admin/audit-logs`,
      {
        params: this.buildParams(params),
      },
    );
  }
}
