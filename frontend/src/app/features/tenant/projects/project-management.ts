
import { DatePipe } from '@angular/common';
import { HttpErrorResponse } from '@angular/common/http';
import {
  Component,
  computed,
  inject,
  OnInit,
  signal,
} from '@angular/core';
import {
  AbstractControl,
  FormControl,
  FormGroup,
  FormsModule,
  ReactiveFormsModule,
  ValidationErrors,
  ValidatorFn,
  Validators,
} from '@angular/forms';

import { OrganizationUser } from '../../../core/models/user.model';
import {
  CreateProjectRequest,
  Project,
  ProjectPriority,
  ProjectStatus,
  UpdateProjectRequest,
} from '../../../core/models/project.model';
import { AuthService } from '../../../core/services/auth.service';
import {
  AvailableProjectMember,
  ProjectMember,
} from '../../../core/services/project.service';
import { ProjectService } from '../../../core/services/project.service';
import { UserService } from '../../../core/services/user.service';

// Prevent project names containing only whitespace.
const nonWhitespaceValidator: ValidatorFn = (
  control: AbstractControl,
): ValidationErrors | null => {
  const value = typeof control.value === 'string'
    ? control.value
    : '';

  return value.trim().length > 0 ? null : { whitespace: true };
};

// Ensure the end date is not before the start date.
const projectDateRangeValidator: ValidatorFn = (
  control: AbstractControl,
): ValidationErrors | null => {
  const startDate = control.get('start_date')?.value as string;
  const endDate = control.get('end_date')?.value as string;

  if (startDate && endDate && endDate < startDate) {
    return { dateRange: true };
  }

  return null;
};

// Strongly typed Reactive Form controls.
type ProjectFormControls = {
  name: FormControl<string>;
  description: FormControl<string>;
  manager_id: FormControl<string>;
  status: FormControl<ProjectStatus>;
  priority: FormControl<ProjectPriority>;
  start_date: FormControl<string>;
  end_date: FormControl<string>;
};

@Component({
  selector: 'app-project-management',
  standalone: true,
  imports: [FormsModule, ReactiveFormsModule, DatePipe],
  templateUrl: './project-management.html',
  styleUrl: './project-management.scss',
})
export class ProjectManagementComponent implements OnInit {
  private readonly projectService = inject(ProjectService);
  private readonly userService = inject(UserService);
  private readonly auth = inject(AuthService);

  // Project and manager data.
  readonly projects = signal<Project[]>([]);
  readonly managers = signal<OrganizationUser[]>([]);

  // Loading and saving states.
  readonly loading = signal(false);
  readonly saving = signal(false);
  readonly deleting = signal(false);

  // Notifications.
  readonly errorMessage = signal('');
  readonly successMessage = signal('');

  // Project form and delete modal states.
  readonly showFormModal = signal(false);
  readonly deleteTarget = signal<Project | null>(null);

  // Project membership modal and data.
  readonly membersProject = signal<Project | null>(null);
  readonly projectMembers = signal<ProjectMember[]>([]);
  readonly availableMembers = signal<AvailableProjectMember[]>([]);
  readonly selectedMemberId = signal('');

  // Membership loading and action states.
  readonly membersLoading = signal(false);
  readonly availableMembersLoading = signal(false);
  readonly addingMember = signal(false);
  readonly removingMemberId = signal<string | null>(null);

  // Membership-specific notifications.
  readonly membersError = signal('');
  readonly membersSuccess = signal('');

  // Currently edited project.
  readonly editingProjectId = signal<string | null>(null);

  // Pagination.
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

  // User roles.
  readonly currentRole = computed(
    () => this.auth.user()?.role ?? '',
  );

  readonly isOrgAdmin = computed(
    () => this.currentRole() === 'ORG_ADMIN',
  );

  readonly isProjectManager = computed(
    () => this.currentRole() === 'PROJECT_MANAGER',
  );

  readonly canManageProjects = computed(() =>
    ['ORG_ADMIN', 'PROJECT_MANAGER'].includes(this.currentRole()),
  );

  readonly canDeleteProjects = computed(
    () => this.currentRole() === 'ORG_ADMIN',
  );

  // Available project status options.
  readonly statusOptions: ProjectStatus[] = [
    'PLANNED',
    'ACTIVE',
    'COMPLETED',
    'ON_HOLD',
  ];

  // Available project priority options.
  readonly priorityOptions: ProjectPriority[] = [
    'LOW',
    'MEDIUM',
    'HIGH',
  ];

  // Search, filtering and sorting.
  searchTerm = '';
  statusFilter: ProjectStatus | '' = '';
  priorityFilter: ProjectPriority | '' = '';
  sortBy: 'name' | 'created_at' = 'created_at';
  sortOrder: 'asc' | 'desc' = 'desc';

  // Typed Reactive Form.
  readonly projectForm = new FormGroup<ProjectFormControls>(
    {
      name: new FormControl('', {
        nonNullable: true,
        validators: [
          Validators.required,
          Validators.maxLength(200),
          nonWhitespaceValidator,
        ],
      }),

      description: new FormControl('', {
        nonNullable: true,
        validators: [
          Validators.maxLength(5000),
        ],
      }),

      manager_id: new FormControl('', {
        nonNullable: true,
        validators: [
          Validators.required,
        ],
      }),

      status: new FormControl<ProjectStatus>('PLANNED', {
        nonNullable: true,
      }),

      priority: new FormControl<ProjectPriority>('MEDIUM', {
        nonNullable: true,
      }),

      start_date: new FormControl('', {
        nonNullable: true,
      }),

      end_date: new FormControl('', {
        nonNullable: true,
      }),
    },
    {
      validators: projectDateRangeValidator,
    },
  );

  ngOnInit(): void {
    this.loadProjects();

    // Only Org Admins can access the organization Users API.
    if (this.isOrgAdmin()) {
      this.loadProjectManagers();
    }
  }

  // Reset the form to its default values.
  private resetProjectForm(managerId = ''): void {
    this.projectForm.reset({
      name: '',
      description: '',
      manager_id: managerId,
      status: 'PLANNED',
      priority: 'MEDIUM',
      start_date: '',
      end_date: '',
    });

    this.projectForm.markAsPristine();
    this.projectForm.markAsUntouched();
  }

  // Load projects using the backend search and filter API.
  loadProjects(): void {
    this.loading.set(true);
    this.errorMessage.set('');

    this.projectService
      .getProjects({
        search: this.searchTerm.trim(),
        status: this.statusFilter,
        priority: this.priorityFilter,
        sort_by: this.sortBy,
        sort_order: this.sortOrder,
        page: this.page(),
        page_size: this.pageSize,
      })
      .subscribe({
        next: (response) => {
          this.projects.set(response.projects);
          this.total.set(response.total);
          this.page.set(response.page);
          this.loading.set(false);
        },

        error: (error: unknown) => {
          this.errorMessage.set(
            this.getErrorMessage(
              error,
              'Unable to load projects.',
            ),
          );
          this.loading.set(false);
        },
      });
  }

  // Load active Project Managers for the Org Admin assignment dropdown.
  private loadProjectManagers(): void {
    this.userService
      .getUsers({
        role: 'PROJECT_MANAGER',
        is_active: true,
        sort_by: 'full_name',
        sort_order: 'asc',
        page: 1,
        page_size: 100,
      })
      .subscribe({
        next: (response) => {
          this.managers.set(response.users);
        },

        error: (error: unknown) => {
          this.errorMessage.set(
            this.getErrorMessage(
              error,
              'Unable to load project managers.',
            ),
          );
        },
      });
  }

  // Get a manager name directly from the project API response.
  managerName(project: Project): string {
    if (project.manager_name?.trim()) {
      return project.manager_name;
    }

    const manager = this.managers().find(
      (user) => user.id === project.manager_id,
    );

    return manager?.full_name ?? 'Manager unavailable';
  }

  // Get the manager name shown in the read-only form.
  selectedManagerName(): string {
    const editingId = this.editingProjectId();

    if (editingId) {
      const existingProject = this.projects().find(
        (project) => project.id === editingId,
      );

      if (existingProject) {
        return this.managerName(existingProject);
      }
    }

    return this.auth.user()?.full_name ?? 'Current Project Manager';
  }

  // Reload the first page when search or filters change.
  onFiltersChanged(): void {
    this.page.set(1);
    this.loadProjects();
  }

  // Change the current page.
  changePage(nextPage: number): void {
    if (
      nextPage < 1 ||
      nextPage > this.totalPages() ||
      nextPage === this.page()
    ) {
      return;
    }

    this.page.set(nextPage);
    this.loadProjects();
  }

  // Open the create project form.
  openCreateModal(): void {
    this.editingProjectId.set(null);

    let managerId = '';

    if (this.isProjectManager()) {
      // A Project Manager creating a project becomes its manager.
      managerId = this.auth.user()?.id ?? '';
    } else if (this.managers().length === 1) {
      managerId = this.managers()[0].id;
    }

    this.resetProjectForm(managerId);

    this.errorMessage.set('');
    this.showFormModal.set(true);
  }

  // Open the edit project form.
  openEditModal(project: Project): void {
    this.editingProjectId.set(project.id);

    this.projectForm.reset({
      name: project.name,
      description: project.description,
      manager_id: project.manager_id,
      status: project.status,
      priority: project.priority,
      start_date: project.start_date
        ? project.start_date.slice(0, 10)
        : '',
      end_date: project.end_date
        ? project.end_date.slice(0, 10)
        : '',
    });

    this.projectForm.markAsPristine();
    this.projectForm.markAsUntouched();

    this.errorMessage.set('');
    this.showFormModal.set(true);
  }

  // Close the create/edit modal.
  closeFormModal(): void {
    if (this.saving()) {
      return;
    }

    this.showFormModal.set(false);
    this.editingProjectId.set(null);
    this.resetProjectForm();
  }

  // Convert a date input into the RFC3339 format expected by Go time.Time.
  private toISOStringDate(value: string): string | null {
    return value ? `${value}T00:00:00.000Z` : null;
  }

  // Validate and submit the project form.
  submitProject(): void {
    this.errorMessage.set('');
    this.successMessage.set('');

    if (this.projectForm.invalid) {
      this.projectForm.markAllAsTouched();
      return;
    }

    const values = this.projectForm.getRawValue();

    const name = values.name.trim();
    const description = values.description.trim();

    const request: CreateProjectRequest = {
      manager_id: values.manager_id,
      name,
      description,
      status: values.status,
      priority: values.priority,
      start_date: this.toISOStringDate(values.start_date),
      end_date: this.toISOStringDate(values.end_date),
    };

    this.saving.set(true);

    const projectId = this.editingProjectId();

    if (projectId) {
      const updateRequest: UpdateProjectRequest = request;

      this.projectService
        .updateProject(projectId, updateRequest)
        .subscribe({
          next: () => {
            this.finishSaving('Project updated successfully.');
          },

          error: (error: unknown) => {
            this.handleSaveError(error);
          },
        });
    } else {
      this.projectService.createProject(request).subscribe({
        next: () => {
          this.finishSaving('Project created successfully.');
        },

        error: (error: unknown) => {
          this.handleSaveError(error);
        },
      });
    }
  }

  // Handle a successful create or update.
  private finishSaving(message: string): void {
    this.saving.set(false);
    this.showFormModal.set(false);
    this.editingProjectId.set(null);
    this.resetProjectForm();

    this.successMessage.set(message);
    this.page.set(1);
    this.loadProjects();
  }

  // Handle create/update errors.
  private handleSaveError(error: unknown): void {
    this.saving.set(false);

    this.errorMessage.set(
      this.getErrorMessage(
        error,
        'Unable to save the project.',
      ),
    );
  }

  // Open the member-management modal for a project.
  openManageMembers(project: Project): void {
    this.membersProject.set(project);
    this.projectMembers.set([]);
    this.availableMembers.set([]);
    this.selectedMemberId.set('');
    this.membersError.set('');
    this.membersSuccess.set('');

    this.loadProjectMembers(project.id);
    this.loadAvailableProjectMembers(project.id);
  }

  // Close the member-management modal.
  closeManageMembers(): void {
    if (this.addingMember() || this.removingMemberId()) {
      return;
    }

    this.membersProject.set(null);
    this.projectMembers.set([]);
    this.availableMembers.set([]);
    this.selectedMemberId.set('');
    this.membersError.set('');
    this.membersSuccess.set('');
  }

  // Load the users who are already members of the selected project.
  private loadProjectMembers(projectId: string): void {
    this.membersLoading.set(true);
    this.membersError.set('');

    this.projectService.getProjectMembers(projectId).subscribe({
      next: (response) => {
        if (this.membersProject()?.id !== projectId) {
          return;
        }

        this.projectMembers.set(response.members);
        this.membersLoading.set(false);
      },
      error: (error: unknown) => {
        if (this.membersProject()?.id !== projectId) {
          return;
        }

        this.membersLoading.set(false);
        this.membersError.set(
          this.getErrorMessage(error, 'Unable to load project members.'),
        );
      },
    });
  }

  // Load active organization Team Members who are not yet project members.
  private loadAvailableProjectMembers(projectId: string): void {
    this.availableMembersLoading.set(true);
    this.membersError.set('');

    this.projectService.getAvailableProjectMembers(projectId).subscribe({
      next: (response) => {
        if (this.membersProject()?.id !== projectId) {
          return;
        }

        this.availableMembers.set(response.users);
        this.availableMembersLoading.set(false);
      },
      error: (error: unknown) => {
        if (this.membersProject()?.id !== projectId) {
          return;
        }

        this.availableMembersLoading.set(false);
        this.membersError.set(
          this.getErrorMessage(
            error,
            'Unable to load available Team Members.',
          ),
        );
      },
    });
  }

  // Add the selected active Team Member to the project.
  addSelectedProjectMember(): void {
    const project = this.membersProject();
    const userId = this.selectedMemberId();

    if (!project || !userId || this.addingMember()) {
      return;
    }

    this.addingMember.set(true);
    this.membersError.set('');
    this.membersSuccess.set('');

    this.projectService.addProjectMember(project.id, userId).subscribe({
      next: (response) => {
        this.addingMember.set(false);
        this.selectedMemberId.set('');
        this.membersSuccess.set(
          response.message || 'Team Member added to the project.',
        );

        this.loadProjectMembers(project.id);
        this.loadAvailableProjectMembers(project.id);
      },
      error: (error: unknown) => {
        this.addingMember.set(false);
        this.membersError.set(
          this.getErrorMessage(error, 'Unable to add this Team Member.'),
        );
      },
    });
  }

  // Remove a Team Member from the selected project.
  removeProjectMember(member: ProjectMember): void {
    const project = this.membersProject();

    if (
      !project ||
      member.user_id === project.manager_id ||
      this.removingMemberId()
    ) {
      return;
    }

    const confirmed = window.confirm(
      `Remove ${member.full_name} from ${project.name}?`,
    );

    if (!confirmed) {
      return;
    }

    this.removingMemberId.set(member.user_id);
    this.membersError.set('');
    this.membersSuccess.set('');

    this.projectService
      .removeProjectMember(project.id, member.user_id)
      .subscribe({
        next: (response) => {
          this.removingMemberId.set(null);
          this.membersSuccess.set(
            response.message || 'Team Member removed from the project.',
          );

          this.loadProjectMembers(project.id);
          this.loadAvailableProjectMembers(project.id);
        },
        error: (error: unknown) => {
          this.removingMemberId.set(null);
          this.membersError.set(
            this.getErrorMessage(
              error,
              'Unable to remove this Team Member. Reassign their project tasks first.',
            ),
          );
        },
      });
  }

  // Ask for confirmation before deleting a project.
  askDeleteConfirmation(project: Project): void {
    this.errorMessage.set('');
    this.deleteTarget.set(project);
  }

  // Cancel project deletion.
  cancelDelete(): void {
    if (this.deleting()) {
      return;
    }

    this.deleteTarget.set(null);
  }

  // Delete the selected project.
  confirmDelete(): void {
    const project = this.deleteTarget();

    if (!project) {
      return;
    }

    this.deleting.set(true);
    this.errorMessage.set('');

    this.projectService.deleteProject(project.id).subscribe({
      next: () => {
        this.deleting.set(false);
        this.deleteTarget.set(null);
        this.successMessage.set('Project deleted successfully.');

        if (this.projects().length === 1 && this.page() > 1) {
          this.page.update((currentPage) => currentPage - 1);
        }

        this.loadProjects();
      },

      error: (error: unknown) => {
        this.deleting.set(false);

        this.errorMessage.set(
          this.getErrorMessage(
            error,
            'Unable to delete this project.',
          ),
        );

        this.deleteTarget.set(null);
      },
    });
  }

  // Extract a readable message from the backend error response.
  private getErrorMessage(
    error: unknown,
    fallback: string,
  ): string {
    if (error instanceof HttpErrorResponse) {
      const body = error.error as {
        error?: {
          message?: string;
        };
        message?: string;
      } | null;

      return (
        body?.error?.message ??
        body?.message ??
        fallback
      );
    }

    return fallback;
  }
}
