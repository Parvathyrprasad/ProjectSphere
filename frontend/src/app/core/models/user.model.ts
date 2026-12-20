
export type TenantUserRole =
  | 'ORG_ADMIN'
  | 'PROJECT_MANAGER'
  | 'TEAM_MEMBER';

export interface OrganizationUser {
  id: string;
  tenant_id?: string;
  full_name: string;
  email: string;
  role: TenantUserRole;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface UserListResponse {
  users: OrganizationUser[];
  total: number;
  page: number;
  page_size: number;
}

export interface UserResponse {
  user: OrganizationUser;
}

export interface CreateUserRequest {
  full_name: string;
  email: string;
  password: string;
  role: TenantUserRole;
}

export interface CreateUserResponse {
  message: string;
  user: OrganizationUser;
}

export interface UpdateUserRequest {
  full_name: string;
  email: string;
  password?: string;
  role?: TenantUserRole;
  is_active?: boolean;
}

export interface UpdateUserResponse {
  message: string;
  user: OrganizationUser;
}

export interface DeactivateUserResponse {
  message: string;
}

export interface UserListParams {
  search?: string;
  role?: TenantUserRole | '';
  is_active?: boolean;
  sort_by?: 'full_name' | 'created_at';
  sort_order?: 'asc' | 'desc';
  page?: number;
  page_size?: number;
}
