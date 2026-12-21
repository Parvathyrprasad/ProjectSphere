
import { DatePipe } from '@angular/common';
import { HttpErrorResponse } from '@angular/common/http';
import { Component, inject, OnInit, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { ActivatedRoute, Router } from '@angular/router';

import {
  ProjectTask,
  TaskStatus,
} from '../../../core/models/task.model';

import {
  TaskAttachment,
  TaskComment,
} from '../../../core/models/task-activity.model';

import { AuthService } from '../../../core/services/auth.service';
import { TaskService } from '../../../core/services/task.service';
import { TaskActivityService } from '../../../core/services/task-activity.service';

@Component({
  selector: 'app-task-details',
  standalone: true,
  imports: [DatePipe, ReactiveFormsModule],
  templateUrl: './task-details.html',
  styleUrl: './task-details.scss',
})
export class TaskDetailsComponent implements OnInit {
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly fb = inject(FormBuilder);

  private readonly taskService = inject(TaskService);
  private readonly activityService = inject(TaskActivityService);
  private readonly auth = inject(AuthService);

  readonly task = signal<ProjectTask | null>(null);
  readonly comments = signal<TaskComment[]>([]);
  readonly attachments = signal<TaskAttachment[]>([]);

  readonly loading = signal(true);
  readonly commentsLoading = signal(false);
  readonly attachmentsLoading = signal(false);
  readonly commentSaving = signal(false);
  readonly uploading = signal(false);
  readonly deletingAttachmentId = signal<string | null>(null);

  readonly statusSaving = signal(false);
  readonly selectedStatus = signal<TaskStatus>('TODO');

  readonly selectedFile = signal<File | null>(null);
  readonly errorMessage = signal('');
  readonly successMessage = signal('');

  readonly currentUserId = this.auth.user()?.id ?? '';
  readonly currentRole = this.auth.user()?.role ?? '';

  readonly canDeleteAttachments =
    ['ORG_ADMIN', 'PROJECT_MANAGER'].includes(this.currentRole);

  readonly statusOptions: { value: TaskStatus; label: string }[] = [
    { value: 'TODO', label: 'To Do' },
    { value: 'IN_PROGRESS', label: 'In Progress' },
    { value: 'REVIEW', label: 'Review' },
    { value: 'DONE', label: 'Done' },
  ];

  readonly commentForm = this.fb.nonNullable.group({
    body: ['', Validators.required],
  });

  private taskId = '';

  ngOnInit(): void {
    this.route.paramMap.subscribe((params) => {
      const id = params.get('id');

      if (!id) {
        void this.router.navigateByUrl('/app/tasks');
        return;
      }

      this.taskId = id;
      this.loadTask();
      this.loadComments();
      this.loadAttachments();
    });
  }

  loadTask(): void {
    this.loading.set(true);
    this.errorMessage.set('');

    this.taskService.getTask(this.taskId).subscribe({
      next: (response) => {
        this.task.set(response.task);
        this.selectedStatus.set(response.task.status);
        this.loading.set(false);
      },
      error: (error: unknown) => {
        this.errorMessage.set(
          this.getErrorMessage(error, 'Unable to load task details.'),
        );
        this.loading.set(false);
      },
    });
  }

  // Only the assigned Team Member can see the status editor.
  canUpdateTaskStatus(currentTask: ProjectTask): boolean {
    return (
      this.currentRole === 'TEAM_MEMBER' &&
      currentTask.assignee_id === this.currentUserId
    );
  }

  // Handle status dropdown changes.
  onStatusSelectionChange(event: Event): void {
    const value = (event.target as HTMLSelectElement).value;

    const validStatuses: TaskStatus[] = [
      'TODO',
      'IN_PROGRESS',
      'REVIEW',
      'DONE',
    ];

    if (validStatuses.includes(value as TaskStatus)) {
      this.selectedStatus.set(value as TaskStatus);
    }
  }

  // Save only the task status through the protected PATCH endpoint.
  saveStatus(): void {
    const currentTask = this.task();

    if (
      !currentTask ||
      !this.canUpdateTaskStatus(currentTask) ||
      this.statusSaving()
    ) {
      return;
    }

    const newStatus = this.selectedStatus();

    if (newStatus === currentTask.status) {
      return;
    }

    this.statusSaving.set(true);
    this.errorMessage.set('');
    this.successMessage.set('');

    this.taskService
      .updateTaskStatus(this.taskId, { status: newStatus })
      .subscribe({
        next: (response) => {
          this.task.set(response.task);
          this.selectedStatus.set(response.task.status);
          this.statusSaving.set(false);
          this.successMessage.set(
            'Task status updated successfully.',
          );
        },
        error: (error: unknown) => {
          this.selectedStatus.set(currentTask.status);
          this.statusSaving.set(false);
          this.errorMessage.set(
            this.getErrorMessage(
              error,
              'Unable to update task status.',
            ),
          );
        },
      });
  }

  loadComments(): void {
    this.commentsLoading.set(true);

    this.activityService.getComments(this.taskId).subscribe({
      next: (response) => {
        this.comments.set(response.comments);
        this.commentsLoading.set(false);
      },
      error: (error: unknown) => {
        this.errorMessage.set(
          this.getErrorMessage(error, 'Unable to load comments.'),
        );
        this.commentsLoading.set(false);
      },
    });
  }

  loadAttachments(): void {
    this.attachmentsLoading.set(true);

    this.activityService.getAttachments(this.taskId).subscribe({
      next: (response) => {
        this.attachments.set(response.attachments);
        this.attachmentsLoading.set(false);
      },
      error: (error: unknown) => {
        this.errorMessage.set(
          this.getErrorMessage(error, 'Unable to load attachments.'),
        );
        this.attachmentsLoading.set(false);
      },
    });
  }

  submitComment(): void {
    if (this.commentForm.invalid || this.commentSaving()) {
      this.commentForm.markAllAsTouched();
      return;
    }

    const body = this.commentForm.controls.body.value.trim();

    if (!body) {
      this.commentForm.controls.body.setErrors({ required: true });
      return;
    }

    this.commentSaving.set(true);
    this.errorMessage.set('');
    this.successMessage.set('');

    this.activityService.createComment(this.taskId, { body }).subscribe({
      next: (response) => {
        this.comments.update((items) => [...items, response.comment]);
        this.commentForm.reset({ body: '' });
        this.commentSaving.set(false);
        this.successMessage.set('Comment added successfully.');
      },
      error: (error: unknown) => {
        this.commentSaving.set(false);
        this.errorMessage.set(
          this.getErrorMessage(error, 'Unable to add comment.'),
        );
      },
    });
  }

  authorLabel(comment: TaskComment): string {
    return comment.author_id === this.currentUserId
      ? 'You'
      : 'Workspace member';
  }

  onFileSelected(event: Event): void {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0] ?? null;

    this.selectedFile.set(null);
    this.errorMessage.set('');

    if (!file) {
      return;
    }

    const maxSize = 10 * 1024 * 1024;

    if (file.size <= 0) {
      this.errorMessage.set('The selected file is empty.');
      input.value = '';
      return;
    }

    if (file.size > maxSize) {
      this.errorMessage.set('File size cannot exceed 10 MB.');
      input.value = '';
      return;
    }

    const allowedExtensions = [
      'pdf',
      'png',
      'jpg',
      'jpeg',
      'gif',
      'txt',
      'csv',
    ];

    const extension = file.name.split('.').pop()?.toLowerCase() ?? '';

    if (!allowedExtensions.includes(extension)) {
      this.errorMessage.set(
        'Allowed file types: PDF, PNG, JPEG, GIF, TXT and CSV.',
      );
      input.value = '';
      return;
    }

    this.selectedFile.set(file);
  }

  uploadSelectedFile(): void {
    const file = this.selectedFile();

    if (!file || this.uploading()) {
      return;
    }

    this.uploading.set(true);
    this.errorMessage.set('');
    this.successMessage.set('');

    this.activityService.uploadAttachment(this.taskId, file).subscribe({
      next: (response) => {
        this.attachments.update((items) => [
          ...items,
          response.attachment,
        ]);
        this.selectedFile.set(null);
        this.uploading.set(false);
        this.successMessage.set('Attachment uploaded successfully.');

        const input = document.getElementById(
          'task-attachment-input',
        ) as HTMLInputElement | null;

        if (input) {
          input.value = '';
        }
      },
      error: (error: unknown) => {
        this.uploading.set(false);
        this.errorMessage.set(
          this.getErrorMessage(error, 'Unable to upload attachment.'),
        );
      },
    });
  }

  downloadAttachment(attachment: TaskAttachment): void {
    this.errorMessage.set('');

    this.activityService
      .downloadAttachment(this.taskId, attachment.id)
      .subscribe({
        next: (blob) => {
          const url = URL.createObjectURL(blob);
          const link = document.createElement('a');

          link.href = url;
          link.download = attachment.file_name;
          document.body.appendChild(link);
          link.click();
          link.remove();

          URL.revokeObjectURL(url);
        },
        error: (error: unknown) => {
          this.errorMessage.set(
            this.getErrorMessage(error, 'Unable to download attachment.'),
          );
        },
      });
  }

  deleteAttachment(attachment: TaskAttachment): void {
    if (!this.canDeleteAttachments) {
      return;
    }

    const confirmed = window.confirm(
      `Delete attachment "${attachment.file_name}"?`,
    );

    if (!confirmed) {
      return;
    }

    this.deletingAttachmentId.set(attachment.id);
    this.errorMessage.set('');

    this.activityService
      .deleteAttachment(this.taskId, attachment.id)
      .subscribe({
        next: () => {
          this.attachments.update((items) =>
            items.filter((item) => item.id !== attachment.id),
          );
          this.deletingAttachmentId.set(null);
          this.successMessage.set('Attachment deleted successfully.');
        },
        error: (error: unknown) => {
          this.deletingAttachmentId.set(null);
          this.errorMessage.set(
            this.getErrorMessage(error, 'Unable to delete attachment.'),
          );
        },
      });
  }

  formatFileSize(bytes: number): string {
    if (bytes < 1024) {
      return `${bytes} B`;
    }

    if (bytes < 1024 * 1024) {
      return `${(bytes / 1024).toFixed(1)} KB`;
    }

    return `${(bytes / (1024 * 1024)).toFixed(2)} MB`;
  }

  backToTasks(): void {
    void this.router.navigateByUrl('/app/tasks');
  }

  private getErrorMessage(error: unknown, fallback: string): string {
    if (error instanceof HttpErrorResponse) {
      const body = error.error as {
        error?: { message?: string };
        message?: string;
      } | null;

      return body?.error?.message ?? body?.message ?? fallback;
    }

    return fallback;
  }
}
