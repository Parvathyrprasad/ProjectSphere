
import { HttpClient, HttpParams } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import {
  CreateTaskRequest,
  CreateTaskResponse,
  DeleteTaskResponse,
  TaskListParams,
  TaskListResponse,
  TaskResponse,
  TaskStatus,
  UpdateTaskRequest,
  UpdateTaskResponse,
} from '../models/task.model';

const API_URL = 'http://localhost:8080/api/v1/tasks';

export interface UpdateTaskStatusResponse {
  message: string;
  task: import('../models/task.model').ProjectTask;
}

@Injectable({
  providedIn: 'root',
})
export class TaskService {
  private readonly http = inject(HttpClient);

  // List tasks with search, filters, sorting and pagination.
  getTasks(params: TaskListParams = {}): Observable<TaskListResponse> {
    let httpParams = new HttpParams();

    if (params.search?.trim()) {
      httpParams = httpParams.set('search', params.search.trim());
    }

    if (params.project_id) {
      httpParams = httpParams.set('project_id', params.project_id);
    }

    if (params.assignee_id) {
      httpParams = httpParams.set('assignee_id', params.assignee_id);
    }

    if (params.status) {
      httpParams = httpParams.set('status', params.status);
    }

    if (params.priority) {
      httpParams = httpParams.set('priority', params.priority);
    }

    if (params.sort_by) {
      httpParams = httpParams.set('sort_by', params.sort_by);
    }

    if (params.sort_order) {
      httpParams = httpParams.set('sort_order', params.sort_order);
    }

    if (params.page !== undefined) {
      httpParams = httpParams.set('page', params.page);
    }

    if (params.page_size !== undefined) {
      httpParams = httpParams.set('page_size', params.page_size);
    }

    return this.http.get<TaskListResponse>(API_URL, {
      params: httpParams,
    });
  }

  // Retrieve one task by ID.
  getTask(taskId: string): Observable<TaskResponse> {
    return this.http.get<TaskResponse>(
      `${API_URL}/${encodeURIComponent(taskId)}`,
    );
  }

  // Create a task.
  createTask(request: CreateTaskRequest): Observable<CreateTaskResponse> {
    return this.http.post<CreateTaskResponse>(API_URL, request);
  }

  // Update an existing task.
  updateTask(
    taskId: string,
    request: UpdateTaskRequest,
  ): Observable<UpdateTaskResponse> {
    return this.http.put<UpdateTaskResponse>(
      `${API_URL}/${encodeURIComponent(taskId)}`,
      request,
    );
  }

  // Update only the status of a task assigned to the current Team Member.
  updateTaskStatus(
    taskId: string,
    status: TaskStatus,
  ): Observable<UpdateTaskStatusResponse> {
    return this.http.patch<UpdateTaskStatusResponse>(
      `${API_URL}/${encodeURIComponent(taskId)}/status`,
      { status },
    );
  }

  // Delete a task.
  deleteTask(taskId: string): Observable<DeleteTaskResponse> {
    return this.http.delete<DeleteTaskResponse>(
      `${API_URL}/${encodeURIComponent(taskId)}`,
    );
  }
}
