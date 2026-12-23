import { HttpClient, HttpParams } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import {
  CreateProjectRequest,
  CreateProjectResponse,
  DeleteProjectResponse,
  ProjectListParams,
  ProjectListResponse,
  ProjectResponse,
  UpdateProjectRequest,
  UpdateProjectResponse,
} from '../models/project.model';

const API_URL = 'http://localhost:8080/api/v1/projects';

// Project member returned by the backend.
export interface ProjectMember {
  id: string;
  tenant_id: string;
  project_id: string;
  user_id: string;
  full_name: string;
  email: string;
  role: string;
  role_in_project: string;
  joined_at: string;
}

// Response from GET /projects/:id/members
export interface ProjectMembersResponse {
  members: ProjectMember[];
}

// Available organization Team Member.
export interface AvailableProjectMember {
  id: string;
  full_name: string;
  email: string;
  role: string;
}

// Response from GET /projects/:id/available-members
export interface AvailableProjectMembersResponse {
  users: AvailableProjectMember[];
}

// Response from adding a project member.
export interface AddProjectMemberResponse {
  message: string;
}

// Response from removing a project member.
export interface ProjectMemberActionResponse {
  message: string;
}

@Injectable({
  providedIn: 'root',
})
export class ProjectService {
  private readonly http = inject(HttpClient);

  // List projects with search, filters, sorting and pagination.
  getProjects(
    params: ProjectListParams = {},
  ): Observable<ProjectListResponse> {
    let httpParams = new HttpParams();

    if (params.search?.trim()) {
      httpParams = httpParams.set('search', params.search.trim());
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

    return this.http.get<ProjectListResponse>(API_URL, {
      params: httpParams,
    });
  }

  // Retrieve one project.
  getProject(projectId: string): Observable<ProjectResponse> {
    return this.http.get<ProjectResponse>(
      `${API_URL}/${encodeURIComponent(projectId)}`,
    );
  }

  // Create a project.
  createProject(
    request: CreateProjectRequest,
  ): Observable<CreateProjectResponse> {
    return this.http.post<CreateProjectResponse>(API_URL, request);
  }

  // Update an existing project.
  updateProject(
    projectId: string,
    request: UpdateProjectRequest,
  ): Observable<UpdateProjectResponse> {
    return this.http.put<UpdateProjectResponse>(
      `${API_URL}/${encodeURIComponent(projectId)}`,
      request,
    );
  }

  // Delete a project.
  deleteProject(projectId: string): Observable<DeleteProjectResponse> {
    return this.http.delete<DeleteProjectResponse>(
      `${API_URL}/${encodeURIComponent(projectId)}`,
    );
  }

  // Retrieve members belonging to a project.
  getProjectMembers(
    projectId: string,
  ): Observable<ProjectMembersResponse> {
    return this.http.get<ProjectMembersResponse>(
      `${API_URL}/${encodeURIComponent(projectId)}/members`,
    );
  }

  // Retrieve active Team Members not yet assigned to the project.
  getAvailableProjectMembers(
    projectId: string,
  ): Observable<AvailableProjectMembersResponse> {
    return this.http.get<AvailableProjectMembersResponse>(
      `${API_URL}/${encodeURIComponent(projectId)}/available-members`,
    );
  }

  // Add an existing Team Member to a project.
  addProjectMember(
    projectId: string,
    userId: string,
  ): Observable<AddProjectMemberResponse> {
    return this.http.post<AddProjectMemberResponse>(
      `${API_URL}/${encodeURIComponent(projectId)}/members`,
      {
        user_id: userId,
      },
    );
  }

  // Remove a member from a project.
  removeProjectMember(
    projectId: string,
    userId: string,
  ): Observable<ProjectMemberActionResponse> {
    return this.http.delete<ProjectMemberActionResponse>(
      `${API_URL}/${encodeURIComponent(projectId)}/members/${encodeURIComponent(userId)}`,
    );
  }
}