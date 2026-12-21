
export type TaskStatus =
  | 'TODO'
  | 'IN_PROGRESS'
  | 'REVIEW'
  | 'DONE';

export type TaskPriority =
  | 'LOW'
  | 'MEDIUM'
  | 'HIGH';

export interface ProjectTask {
  id: string;
  project_id: string;
  assignee_id: string | null;
  created_by_id: string;
  title: string;
  description: string;
  status: TaskStatus;
  priority: TaskPriority;
  due_date: string | null;
  created_at: string;
  updated_at: string;
}

export interface TaskListResponse {
  tasks: ProjectTask[];
  total: number;
  page: number;
  page_size: number;
}

export interface TaskResponse {
  task: ProjectTask;
}

export interface CreateTaskRequest {
  project_id: string;
  assignee_id: string | null;
  title: string;
  description: string;
  status: TaskStatus;
  priority: TaskPriority;
  due_date: string | null;
}

export interface CreateTaskResponse {
  message: string;
  task: ProjectTask;
}

export interface UpdateTaskRequest {
  title: string;
  description: string;
  assignee_id: string | null;
  status: TaskStatus;
  priority: TaskPriority;
  due_date: string | null;
}

export interface UpdateTaskResponse {
  message: string;
  task: ProjectTask;
}

// Team Members can submit only the status field.
export interface UpdateTaskStatusRequest {
  status: TaskStatus;
}

export interface DeleteTaskResponse {
  message: string;
}

export interface TaskListParams {
  search?: string;
  project_id?: string;
  assignee_id?: string;
  status?: TaskStatus | '';
  priority?: TaskPriority | '';
  sort_by?: 'title' | 'created_at';
  sort_order?: 'asc' | 'desc';
  page?: number;
  page_size?: number;
}
