export type TenantStatus = 'ACTIVE' | 'INACTIVE';

export interface Tenant {
  id: string;
  name: string;
  slug: string;
  contact_email: string;
  status: TenantStatus;
  created_at: string;
  updated_at: string;
}

export interface TenantListResponse {
  tenants: Tenant[];
  total: number;
  page: number;
  page_size: number;
}

export interface CreateTenantRequest {
  name: string;
  slug: string;
  contact_email: string;
  admin_full_name: string;
  admin_email: string;
  admin_password: string;
}

export interface CreateTenantResponse {
  message: string;
  tenant: Tenant;
}

export interface UpdateTenantStatusRequest {
  status: TenantStatus;
}

export interface UpdateTenantStatusResponse {
  message: string;
  tenant: Tenant;
}

export interface TenantListParams {
  search?: string;
  status?: TenantStatus | '';
  page?: number;
  page_size?: number;
}
