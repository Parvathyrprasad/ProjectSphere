
import { DatePipe } from '@angular/common';
import { HttpErrorResponse } from '@angular/common/http';
import { Component, computed, inject, OnInit, signal } from '@angular/core';

import {
  FormBuilder,
  ReactiveFormsModule,
  Validators,
} from '@angular/forms';
import { FormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';

import { ConfirmDialogComponent } from '../../../shared/components/confirm-dialog/confirm-dialog';
import { StatusBadgeComponent } from '../../../shared/components/status-badge/status-badge';
import { ToastNotificationComponent } from '../../../shared/components/toast-notification/toast-notification';
import { EmptyStateComponent } from '../../../shared/components/empty-state/empty-state';
import { LoadingSkeletonComponent } from '../../../shared/components/loading-skeleton/loading-skeleton';

import {
  CreateTaskRequest,
  ProjectTask,
  TaskPriority,
  TaskStatus,
  UpdateTaskRequest,
} from '../../../core/models/task.model';
import { Project, ProjectMember } from '../../../core/models/project.model';
import { OrganizationUser } from '../../../core/models/user.model';

import { AuthService } from '../../../core/services/auth.service';
import { ProjectService } from '../../../core/services/project.service';
import { TaskService } from '../../../core/services/task.service';
import { UserService } from '../../../core/services/user.service';

@Component({
  selector: 'app-task-management',
  standalone: true,
  imports: [
    FormsModule,
    ReactiveFormsModule,
    DatePipe,
    RouterLink,
    ConfirmDialogComponent,
    StatusBadgeComponent,
    ToastNotificationComponent,
    EmptyStateComponent,
    LoadingSkeletonComponent,
  ],
  templateUrl: './task-management.html',
  styleUrl: './task-management.scss',
})
export class TaskManagementComponent implements OnInit {
  private readonly fb = inject(FormBuilder);
  private readonly taskService = inject(TaskService);
  private readonly projectService = inject(ProjectService);
  private readonly userService = inject(UserService);
  private readonly auth = inject(AuthService);

  readonly tasks = signal<ProjectTask[]>([]);
  readonly projects = signal<Project[]>([]);
  readonly users = signal<OrganizationUser[]>([]);

  // Active Team Members available for assignment in the selected project.
  readonly projectMembers = signal<ProjectMember[]>([]);
  readonly projectMembersLoading = signal(false);
  readonly projectMembersError = signal('');

  // Cache member names so Project Managers can see task assignees in the table.
  readonly projectMemberNames = signal<Record<string, string>>({});
  private readonly projectsWithCachedMembers = new Set<string>();

  readonly loading = signal(false);
  readonly saving = signal(false);
  readonly deleting = signal(false);

  readonly errorMessage = signal('');
  readonly successMessage = signal('');

  readonly showFormModal = signal(false);
  readonly deleteTarget = signal<ProjectTask | null>(null);
  readonly editingTaskId = signal<string | null>(null);

  readonly total = signal(0);
  readonly page = signal(1);
  readonly pageSize = 10;

  readonly totalPages = computed(() =>
    Math.max(1, Math.ceil(this.total() / this.pageSize)),
  );

  readonly startRecord = computed(() =>
    this.total() === 0
      ? 0
      : (this.page() - 1) * this.pageSize + 1,
  );

  readonly endRecord = computed(() =>
    Math.min(this.page() * this.pageSize, this.total()),
  );

  readonly currentRole = computed(
    () => this.auth.user()?.role ?? '',
  );

  readonly currentUserId = computed(
    () => this.auth.user()?.id ?? '',
  );

  readonly isOrgAdmin = computed(
    () => this.currentRole() === 'ORG_ADMIN',
  );

  readonly isProjectManager = computed(
    () => this.currentRole() === 'PROJECT_MANAGER',
  );

  readonly isTeamMember = computed(
    () => this.currentRole() === 'TEAM_MEMBER',
  );

  readonly canManageTasks = computed(() =>
    ['ORG_ADMIN', 'PROJECT_MANAGER'].includes(this.currentRole()),
  );

  readonly canDeleteTasks = computed(() =>
    ['ORG_ADMIN', 'PROJECT_MANAGER'].includes(this.currentRole()),
  );

  readonly myTasksOnly = signal(
    this.auth.user()?.role === 'TEAM_MEMBER',
  );

  readonly statusOptions: TaskStatus[] = [
    'TODO',
    'IN_PROGRESS',
    'REVIEW',
    'DONE',
  ];

  readonly priorityOptions: TaskPriority[] = [
    'LOW',
    'MEDIUM',
    'HIGH',
  ];

  searchTerm = '';
  statusFilter: TaskStatus | '' = '';
  priorityFilter: TaskPriority | '' = '';
  projectFilter = '';
  sortBy: 'title' | 'created_at' = 'created_at';
  sortOrder: 'asc' | 'desc' = 'desc';

  readonly taskForm = this.fb.nonNullable.group({
    project_id: ['', Validators.required],
    assignee_id: [''],
    title: [
      '',
      [Validators.required, Validators.maxLength(200)],
    ],
    description: ['', Validators.maxLength(10000)],
    status: ['TODO' as TaskStatus, Validators.required],
    priority: ['MEDIUM' as TaskPriority, Validators.required],
    due_date: [''],
  });

  ngOnInit(): void {
    this.loadTasks();
    this.loadProjects();

    // The Users endpoint is restricted to Organization Admins.
    if (this.isOrgAdmin()) {
      this.loadUsers();
    }
  }

  // Retrieve tasks using backend filters and pagination.
  loadTasks(): void {
    this.loading.set(true);
    this.errorMessage.set('');

    const assigneeId = this.myTasksOnly()
      ? this.currentUserId()
      : undefined;

    if (this.myTasksOnly() && !assigneeId) {
      this.loading.set(false);
      this.errorMessage.set(
        'Unable to identify the authenticated user.',
      );
      return;
    }

    this.taskService
      .getTasks({
        search: this.searchTerm.trim(),
        project_id: this.projectFilter || undefined,
        assignee_id: assigneeId,
        status: this.statusFilter,
        priority: this.priorityFilter,
        sort_by: this.sortBy,
        sort_order: this.sortOrder,
        page: this.page(),
        page_size: this.pageSize,
      })
      .subscribe({
        next: (response) => {
          this.tasks.set(response.tasks);
          this.loadProjectMemberNamesForTasks(response.tasks);
          this.total.set(response.total);
          this.page.set(response.page);
          this.loading.set(false);
        },
        error: (error: unknown) => {
          this.errorMessage.set(
            this.getErrorMessage(error, 'Unable to load tasks.'),
          );
          this.loading.set(false);
        },
      });
  }

  // Load projects for the task project dropdown.
  private loadProjects(): void {
    this.projectService
      .getProjects({
        page: 1,
        page_size: 100,
        sort_by: 'created_at',
        sort_order: 'desc',
      })
      .subscribe({
        next: (response) => {
          this.projects.set(response.projects);
        },
        error: (error: unknown) => {
          this.errorMessage.set(
            this.getErrorMessage(error, 'Unable to load projects.'),
          );
        },
      });
  }

  // Only Org Admins can load organization users.
  private loadUsers(): void {
    this.userService
      .getUsers({
        is_active: true,
        sort_by: 'full_name',
        sort_order: 'asc',
        page: 1,
        page_size: 100,
      })
      .subscribe({
        next: (response) => {
          this.users.set(response.users);
        },
        error: (error: unknown) => {
          this.errorMessage.set(
            this.getErrorMessage(error, 'Unable to load users.'),
          );
        },
      });
  }

  // Load member names for projects represented on the current task page.
  // This avoids using the organization-wide Users endpoint for Project Managers.
  private loadProjectMemberNamesForTasks(tasks: ProjectTask[]): void {
    if (!this.isProjectManager()) {
      return;
    }

    const projectIds = [...new Set(tasks.map((task) => task.project_id))];

    for (const projectId of projectIds) {
      if (this.projectsWithCachedMembers.has(projectId)) {
        continue;
      }

      this.projectsWithCachedMembers.add(projectId);

      this.projectService.getProjectMembers(projectId).subscribe({
        next: (response) => {
          this.cacheProjectMemberNames(response.members);
        },
        error: () => {
          // Allow a later task reload to retry this lookup.
          this.projectsWithCachedMembers.delete(projectId);
        },
      });
    }
  }

  private cacheProjectMemberNames(members: ProjectMember[]): void {
    const names = { ...this.projectMemberNames() };

    for (const member of members) {
      if (member.user?.full_name) {
        names[member.user_id] = member.user.full_name;
      }
    }

    this.projectMemberNames.set(names);
  }

  // Retrieve active Team Members for the selected project.
  private loadProjectMembers(projectId: string): void {
    this.projectMembers.set([]);
    this.projectMembersError.set('');

    if (!projectId) {
      this.projectMembersLoading.set(false);
      return;
    }

    this.projectMembersLoading.set(true);

    this.projectService.getProjectMembers(projectId).subscribe({
      next: (response) => {
        this.cacheProjectMemberNames(response.members);
        this.projectsWithCachedMembers.add(projectId);

        // Ignore stale responses after another project is selected or the
        // form is closed/reset.
        if (this.taskForm.controls.project_id.value !== projectId) {
          return;
        }

        const activeTeamMembers = response.members.filter(
          (member) =>
            member.user?.is_active === true &&
            member.user?.role === 'TEAM_MEMBER',
        );

        this.projectMembers.set(activeTeamMembers);
        this.projectMembersLoading.set(false);
      },
      error: (error: unknown) => {
        if (this.taskForm.controls.project_id.value !== projectId) {
          return;
        }

        this.projectMembers.set([]);
        this.projectMembersLoading.set(false);
        this.projectMembersError.set(
          this.getErrorMessage(
            error,
            'Unable to load members for this project.',
          ),
        );
      },
    });
  }

  // Load the member list whenever a Project Manager changes the project.
  onProjectChanged(): void {
    const projectId = this.taskForm.controls.project_id.value;

    this.taskForm.controls.assignee_id.setValue('');
    this.projectMembers.set([]);
    this.projectMembersError.set('');

    if (this.isProjectManager() && projectId) {
      this.loadProjectMembers(projectId);
    } else {
      this.projectMembersLoading.set(false);
    }
  }

  projectName(projectId: string): string {
    return (
      this.projects().find((project) => project.id === projectId)?.name ??
      'Project unavailable'
    );
  }

  assigneeName(task: ProjectTask): string {
    if (!task.assignee_id) {
      return 'Unassigned';
    }

    return (
      this.users().find((user) => user.id === task.assignee_id)?.full_name ??
      this.projectMemberNames()[task.assignee_id] ??
      'Assigned user'
    );
  }

  formatStatus(status: TaskStatus): string {
    return status.replace('_', ' ');
  }

  // Switch between all organization tasks and the current user's tasks.
  setTaskView(myTasks: boolean): void {
    if (this.myTasksOnly() === myTasks) {
      return;
    }

    this.myTasksOnly.set(myTasks);
    this.page.set(1);
    this.loadTasks();
  }

  onFiltersChanged(): void {
    this.page.set(1);
    this.loadTasks();
  }

  // Clear all task filters and reload the task list.
  clearFilters(): void {
    this.searchTerm = '';
    this.statusFilter = '';
    this.priorityFilter = '';
    this.projectFilter = '';

    this.page.set(1);
    this.loadTasks();
  }

  changePage(nextPage: number): void {
    if (
      nextPage < 1 ||
      nextPage > this.totalPages() ||
      nextPage === this.page()
    ) {
      return;
    }

    this.page.set(nextPage);
    this.loadTasks();
  }

  private emptyForm(): void {
    this.taskForm.reset({
      project_id: '',
      assignee_id: '',
      title: '',
      description: '',
      status: 'TODO',
      priority: 'MEDIUM',
      due_date: '',
    });
  }

  openCreateModal(): void {
    if (!this.canManageTasks()) {
      return;
    }

    this.editingTaskId.set(null);
    this.emptyForm();
    this.taskForm.controls.project_id.enable();
    this.projectMembers.set([]);
    this.projectMembersLoading.set(false);
    this.projectMembersError.set('');

    this.errorMessage.set('');
    this.showFormModal.set(true);
  }

  openEditModal(task: ProjectTask): void {
    if (!this.canManageTasks()) {
      return;
    }

    this.editingTaskId.set(task.id);

    this.taskForm.reset({
      project_id: task.project_id,
      assignee_id: task.assignee_id ?? '',
      title: task.title,
      description: task.description,
      status: task.status,
      priority: task.priority,
      due_date: task.due_date
        ? task.due_date.slice(0, 10)
        : '',
    });

    // Project cannot be changed through the current update API.
    this.taskForm.controls.project_id.disable();

    if (this.isProjectManager()) {
      this.loadProjectMembers(task.project_id);
    }

    this.errorMessage.set('');
    this.showFormModal.set(true);
  }

  closeFormModal(): void {
    if (this.saving()) {
      return;
    }

    this.showFormModal.set(false);
    this.editingTaskId.set(null);
    this.taskForm.controls.project_id.enable();
    this.emptyForm();
    this.projectMembers.set([]);
    this.projectMembersLoading.set(false);
    this.projectMembersError.set('');
  }

  private toISOStringDate(value: string): string | null {
    return value ? `${value}T00:00:00.000Z` : null;
  }

  submitTask(): void {
    this.errorMessage.set('');
    this.successMessage.set('');

    if (this.taskForm.invalid) {
      this.taskForm.markAllAsTouched();
      return;
    }

    const form = this.taskForm.getRawValue();

    const title = form.title.trim();
    const description = form.description.trim();

    if (!title) {
      this.errorMessage.set('Task title is required.');
      return;
    }

    if (title.length > 200) {
      this.errorMessage.set(
        'Task title cannot exceed 200 characters.',
      );
      return;
    }

    if (description.length > 10000) {
      this.errorMessage.set(
        'Task description cannot exceed 10000 characters.',
      );
      return;
    }

    const assigneeId = form.assignee_id.trim() || null;
    const dueDate = this.toISOStringDate(form.due_date);

    // Do not submit a Project Manager assignment until the selected project's
    // active Team Members have been loaded and the assignee has been verified.
    // The backend performs the authoritative tenant/activity/membership checks.
    if (this.isProjectManager() && assigneeId) {
      if (this.projectMembersLoading()) {
        this.errorMessage.set('Wait until project members finish loading.');
        return;
      }

      if (this.projectMembersError()) {
        this.errorMessage.set(
          'Project members could not be verified. Close and reopen the form, then try again.',
        );
        return;
      }

      if (
        !this.projectMembers().some((member) => member.user_id === assigneeId)
      ) {
        this.errorMessage.set(
          'Select an active Team Member assigned to this project.',
        );
        return;
      }
    }

    this.saving.set(true);

    const taskId = this.editingTaskId();

    if (taskId) {
      const request: UpdateTaskRequest = {
        title,
        description,
        assignee_id:
          this.isOrgAdmin() || this.isProjectManager()
            ? assigneeId
            : this.getExistingAssigneeId(taskId),
        status: form.status,
        priority: form.priority,
        due_date: dueDate,
      };

      this.taskService.updateTask(taskId, request).subscribe({
        next: () => {
          this.finishSaving('Task updated successfully.');
        },
        error: (error: unknown) => {
          this.handleSaveError(error);
        },
      });
    } else {
      const request: CreateTaskRequest = {
        project_id: form.project_id,
        assignee_id:
          this.isOrgAdmin() || this.isProjectManager()
            ? assigneeId
            : null,
        title,
        description,
        status: form.status,
        priority: form.priority,
        due_date: dueDate,
      };

      this.taskService.createTask(request).subscribe({
        next: () => {
          this.finishSaving('Task created successfully.');
        },
        error: (error: unknown) => {
          this.handleSaveError(error);
        },
      });
    }
  }

  // Preserve the current assignment when a Project Manager edits a task.
  private getExistingAssigneeId(taskId: string): string | null {
    return (
      this.tasks().find((task) => task.id === taskId)?.assignee_id ?? null
    );
  }

  private finishSaving(message: string): void {
    this.saving.set(false);
    this.showFormModal.set(false);
    this.editingTaskId.set(null);
    this.taskForm.controls.project_id.enable();
    this.emptyForm();
    this.projectMembers.set([]);
    this.projectMembersLoading.set(false);
    this.projectMembersError.set('');

    this.successMessage.set(message);
    this.page.set(1);
    this.loadTasks();
  }

  private handleSaveError(error: unknown): void {
    this.saving.set(false);
    this.errorMessage.set(
      this.getErrorMessage(error, 'Unable to save the task.'),
    );
  }

  askDeleteConfirmation(task: ProjectTask): void {
    if (!this.canDeleteTasks()) {
      return;
    }

    this.errorMessage.set('');
    this.deleteTarget.set(task);
  }

  cancelDelete(): void {
    if (this.deleting()) {
      return;
    }

    this.deleteTarget.set(null);
  }

  confirmDelete(): void {
    const task = this.deleteTarget();

    if (!task || !this.canDeleteTasks()) {
      return;
    }

    this.deleting.set(true);
    this.errorMessage.set('');

    this.taskService.deleteTask(task.id).subscribe({
      next: () => {
        this.deleting.set(false);
        this.deleteTarget.set(null);
        this.successMessage.set('Task deleted successfully.');

        if (this.tasks().length === 1 && this.page() > 1) {
          this.page.update((currentPage) => currentPage - 1);
        }

        this.loadTasks();
      },
      error: (error: unknown) => {
        this.deleting.set(false);
        this.errorMessage.set(
          this.getErrorMessage(error, 'Unable to delete this task.'),
        );
        this.deleteTarget.set(null);
      },
    });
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
