
export type UserRole =
  | 'SUPER_ADMIN'
  | 'ORG_ADMIN'
  | 'PROJECT_MANAGER'
  | 'TEAM_MEMBER';

export interface AuthUser {
  id: string;
  email: string;
  full_name: string;
  role: UserRole;
  tenant_id: string;
  is_active?: boolean;
}

export interface LoginRequest {
  email: string;
  password: string;
}

export interface LoginResponse {
  token: string;
  token_type: 'Bearer';
  expires_in: number;
  user: AuthUser;
}

export interface MeResponse {
  user: AuthUser;
}

export interface ApiErrorDetail {
  code: string;
  message: string;
}

export interface ApiErrorResponse {
  error: ApiErrorDetail;
}
