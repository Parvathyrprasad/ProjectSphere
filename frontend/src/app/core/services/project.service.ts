import { HttpClient, HttpParams } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import {
  AddProjectMemberRequest,
  AddProjectMemberResponse,
  CreateProjectRequest,
  CreateProjectResponse,
  DeleteProjectResponse,
  ProjectListParams,
  ProjectListResponse,
  ProjectMemberListResponse,
  ProjectResponse,
  RemoveProjectMemberResponse,
  UpdateProjectRequest,
  UpdateProjectResponse,
} from '../models/project.model';

const API_URL = 'http://localhost:8080/api/v1/projects';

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

  // Retrieve all members assigned to a project.
  getProjectMembers(
    projectId: string,
  ): Observable<ProjectMemberListResponse> {
    return this.http.get<ProjectMemberListResponse>(
      `${API_URL}/${encodeURIComponent(projectId)}/members`,
    );
  }

  // Add a Team Member to a project.
  addProjectMember(
    projectId: string,
    request: AddProjectMemberRequest,
  ): Observable<AddProjectMemberResponse> {
    return this.http.post<AddProjectMemberResponse>(
      `${API_URL}/${encodeURIComponent(projectId)}/members`,
      request,
    );
  }

  // Remove a Team Member from a project.
  removeProjectMember(
    projectId: string,
    userId: string,
  ): Observable<RemoveProjectMemberResponse> {
    return this.http.delete<RemoveProjectMemberResponse>(
      `${API_URL}/${encodeURIComponent(projectId)}/members/${encodeURIComponent(userId)}`,
    );
  }
}