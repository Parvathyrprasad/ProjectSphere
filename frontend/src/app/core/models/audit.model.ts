
export interface AuditLog {
  id: string;
  tenant_id: string | null;
  actor_id: string;
  action: string;
  entity_type: string;
  entity_id: string;
  metadata?: Record<string, unknown>;
  created_at: string;
}

export interface AuditLogListResponse {
  audit_logs: AuditLog[];
  total: number;
  page: number;
  page_size: number;
}

export interface AuditLogListParams {
  actor_id?: string;
  action?: string;
  entity_type?: string;
  entity_id?: string;
  from?: string;
  to?: string;
  page?: number;
  page_size?: number;
}
