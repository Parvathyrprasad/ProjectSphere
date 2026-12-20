
import { HttpClient } from '@angular/common/http';
import { inject, Injectable } from '@angular/core';
import { Observable } from 'rxjs';

import {
  CreateTaskAttachmentResponse,
  CreateTaskCommentRequest,
  CreateTaskCommentResponse,
  DeleteTaskAttachmentResponse,
  TaskAttachmentListResponse,
  TaskCommentListResponse,
} from '../models/task-activity.model';

const API_URL = 'http://localhost:8080/api/v1/tasks';

@Injectable({
  providedIn: 'root',
})
export class TaskActivityService {
  private readonly http = inject(HttpClient);

  // Retrieve comments belonging to a task.
  getComments(taskId: string): Observable<TaskCommentListResponse> {
    return this.http.get<TaskCommentListResponse>(
      `${API_URL}/${encodeURIComponent(taskId)}/comments`,
    );
  }

  // Add a comment to a task.
  createComment(
    taskId: string,
    request: CreateTaskCommentRequest,
  ): Observable<CreateTaskCommentResponse> {
    return this.http.post<CreateTaskCommentResponse>(
      `${API_URL}/${encodeURIComponent(taskId)}/comments`,
      request,
    );
  }

  // Retrieve attachments belonging to a task.
  getAttachments(taskId: string): Observable<TaskAttachmentListResponse> {
    return this.http.get<TaskAttachmentListResponse>(
      `${API_URL}/${encodeURIComponent(taskId)}/attachments`,
    );
  }

  // Upload an attachment using multipart/form-data.
  uploadAttachment(
    taskId: string,
    file: File,
  ): Observable<CreateTaskAttachmentResponse> {
    const formData = new FormData();
    formData.append('file', file, file.name);

    return this.http.post<CreateTaskAttachmentResponse>(
      `${API_URL}/${encodeURIComponent(taskId)}/attachments`,
      formData,
    );
  }

  // Download an attachment as binary data.
  downloadAttachment(
    taskId: string,
    attachmentId: string,
  ): Observable<Blob> {
    return this.http.get(
      `${API_URL}/${encodeURIComponent(taskId)}/attachments/${encodeURIComponent(attachmentId)}/download`,
      {
        responseType: 'blob',
      },
    );
  }

  // Delete an attachment.
  deleteAttachment(
    taskId: string,
    attachmentId: string,
  ): Observable<DeleteTaskAttachmentResponse> {
    return this.http.delete<DeleteTaskAttachmentResponse>(
      `${API_URL}/${encodeURIComponent(taskId)}/attachments/${encodeURIComponent(attachmentId)}`,
    );
  }
}
