
import { HttpClient, HttpParams } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import {
  NotificationActionResponse,
  NotificationListParams,
  NotificationListResponse,
  UnreadNotificationCountResponse,
} from '../models/notification.model';

const API_URL = 'http://localhost:8080/api/v1/notifications';

@Injectable({
  providedIn: 'root',
})
export class NotificationService {
  private readonly http = inject(HttpClient);

  // Retrieve notifications belonging to the authenticated user.
  getNotifications(
    params: NotificationListParams = {},
  ): Observable<NotificationListResponse> {
    let httpParams = new HttpParams();

    if (params.is_read !== undefined) {
      httpParams = httpParams.set('is_read', params.is_read);
    }

    if (params.page !== undefined) {
      httpParams = httpParams.set('page', params.page);
    }

    if (params.page_size !== undefined) {
      httpParams = httpParams.set('page_size', params.page_size);
    }

    return this.http.get<NotificationListResponse>(API_URL, {
      params: httpParams,
    });
  }

  // Get the authenticated user's unread notification count.
  getUnreadCount(): Observable<UnreadNotificationCountResponse> {
    return this.http.get<UnreadNotificationCountResponse>(
      `${API_URL}/unread-count`,
    );
  }

  // Mark one notification as read.
  markAsRead(
    notificationId: string,
  ): Observable<NotificationActionResponse> {
    return this.http.patch<NotificationActionResponse>(
      `${API_URL}/${encodeURIComponent(notificationId)}/read`,
      {},
    );
  }

  // Mark all notifications as read.
  markAllAsRead(): Observable<NotificationActionResponse> {
    return this.http.patch<NotificationActionResponse>(
      `${API_URL}/read-all`,
      {},
    );
  }
}
