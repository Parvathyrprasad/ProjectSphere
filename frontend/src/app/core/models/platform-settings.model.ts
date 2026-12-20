export interface PlatformSettings {
  platform_name: string;
  support_email: string;
  default_timezone: string;
  maintenance_mode: boolean;
  allow_new_organizations: boolean;
  updated_by?: string | null;
  updated_at: string;
}

export interface PlatformSettingsResponse {
  settings: PlatformSettings;
}

export interface UpdatePlatformSettingsRequest {
  platform_name: string;
  support_email: string;
  default_timezone: string;
  maintenance_mode: boolean;
  allow_new_organizations: boolean;
}

export interface UpdatePlatformSettingsResponse {
  message: string;
  settings: PlatformSettings;
}