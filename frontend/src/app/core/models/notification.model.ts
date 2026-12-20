
export interface Notification {
  id: string;
  tenant_id: string;
  user_id: string;
  title: string;
  message: string;
  is_read: boolean;
  created_at: string;
}

export interface NotificationListResponse {
  notifications: Notification[];
  total: number;
  page: number;
  page_size: number;
}

export interface UnreadNotificationCountResponse {
  unread_count: number;
}

export interface NotificationActionResponse {
  message: string;
  updated_count?: number;
}

export interface NotificationListParams {
  is_read?: boolean;
  page?: number;
  page_size?: number;
}
