import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import { environment } from '../../../environments/environment';

import {
  PlatformSettingsResponse,
  UpdatePlatformSettingsRequest,
  UpdatePlatformSettingsResponse,
} from '../models/platform-settings.model';

const API_URL = `${environment.apiBaseUrl}/admin/settings`;

@Injectable({
  providedIn: 'root',
})
export class PlatformSettingsService {
  private readonly http = inject(HttpClient);

  getSettings(): Observable<PlatformSettingsResponse> {
    return this.http.get<PlatformSettingsResponse>(API_URL);
  }

  updateSettings(
    request: UpdatePlatformSettingsRequest,
  ): Observable<UpdatePlatformSettingsResponse> {
    return this.http.put<UpdatePlatformSettingsResponse>(
      API_URL,
      request,
    );
  }
}