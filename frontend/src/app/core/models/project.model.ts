
export type ProjectStatus =
  | 'PLANNED'
  | 'ACTIVE'
  | 'COMPLETED'
  | 'ON_HOLD';

export type ProjectPriority =
  | 'LOW'
  | 'MEDIUM'
  | 'HIGH';

export interface Project {
  id: string;
  tenant_id: string;
  manager_id: string;
  manager_name: string;
  name: string;
  description: string;
  status: ProjectStatus;
  priority: ProjectPriority;
  start_date?: string | null;
  end_date?: string | null;
  created_at: string;
  updated_at: string;
}

export interface ProjectListResponse {
  projects: Project[];
  total: number;
  page: number;
  page_size: number;
}

export interface ProjectResponse {
  project: Project;
}

export interface CreateProjectRequest {
  manager_id: string;
  name: string;
  description: string;
  status: ProjectStatus;
  priority: ProjectPriority;
  start_date?: string | null;
  end_date?: string | null;
}

export interface CreateProjectResponse {
  message: string;
  project: Project;
}

export interface UpdateProjectRequest {
  manager_id?: string;
  name: string;
  description: string;
  status: ProjectStatus;
  priority: ProjectPriority;
  start_date?: string | null;
  end_date?: string | null;
}

export interface UpdateProjectResponse {
  message: string;
  project: Project;
}

export interface DeleteProjectResponse {
  message: string;
}

export interface ProjectListParams {
  search?: string;
  status?: ProjectStatus | '';
  priority?: ProjectPriority | '';
  sort_by?: 'name' | 'created_at';
  sort_order?: 'asc' | 'desc';
  page?: number;
  page_size?: number;
}

export interface ProjectMemberUser {
  id: string;
  full_name: string;
  email: string;
  role: string;
}

export interface ProjectMember {
  id: string;
  project_id: string;
  user_id: string;
  role_in_project: string;
  joined_at: string;
  user?: ProjectMemberUser | null;
}

export interface ProjectMemberListResponse {
  members: ProjectMember[];
  total: number;
}

export interface AddProjectMemberRequest {
  user_id: string;
}

export interface AddProjectMemberResponse {
  message: string;
  member: ProjectMember;
}

export interface RemoveProjectMemberResponse {
  message: string;
}