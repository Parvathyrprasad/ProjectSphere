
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
  AddProjectMemberRequest,
  CreateProjectRequest,
  Project,
  ProjectMember,
  ProjectPriority,
  ProjectStatus,
  UpdateProjectRequest,
} from '../../../core/models/project.model';
import { AuthService } from '../../../core/services/auth.service';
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

  // --------------------------------------------------
  // PROJECT DATA
  // --------------------------------------------------

  readonly projects = signal<Project[]>([]);
  readonly managers = signal<OrganizationUser[]>([]);

  readonly loading = signal(false);
  readonly saving = signal(false);
  readonly deleting = signal(false);

  readonly errorMessage = signal('');
  readonly successMessage = signal('');

  readonly showFormModal = signal(false);
  readonly deleteTarget = signal<Project | null>(null);
  readonly editingProjectId = signal<string | null>(null);

  // --------------------------------------------------
  // PROJECT MEMBER MANAGEMENT
  // --------------------------------------------------

  readonly showMembersModal = signal(false);
  readonly selectedProjectForMembers = signal<Project | null>(null);

  readonly projectMembers = signal<ProjectMember[]>([]);
  readonly teamMembers = signal<OrganizationUser[]>([]);

  readonly membersLoading = signal(false);
  readonly teamMembersLoading = signal(false);
  readonly addingMember = signal(false);

  readonly removingMemberId = signal<string | null>(null);

  readonly memberErrorMessage = signal('');
  readonly memberSuccessMessage = signal('');

  selectedMemberId = '';

  // Return active Team Members who are not already assigned.
  readonly availableMembers = computed(() => {
    const existingUserIds = new Set(
      this.projectMembers().map((member) => member.user_id),
    );

    return this.teamMembers().filter(
      (user) => !existingUserIds.has(user.id),
    );
  });

  // --------------------------------------------------
  // PAGINATION
  // --------------------------------------------------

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

  // --------------------------------------------------
  // USER ROLES AND PERMISSIONS
  // --------------------------------------------------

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

  // --------------------------------------------------
  // FILTER OPTIONS
  // --------------------------------------------------

  readonly statusOptions: ProjectStatus[] = [
    'PLANNED',
    'ACTIVE',
    'COMPLETED',
    'ON_HOLD',
  ];

  readonly priorityOptions: ProjectPriority[] = [
    'LOW',
    'MEDIUM',
    'HIGH',
  ];

  searchTerm = '';
  statusFilter: ProjectStatus | '' = '';
  priorityFilter: ProjectPriority | '' = '';
  sortBy: 'name' | 'created_at' = 'created_at';
  sortOrder: 'asc' | 'desc' = 'desc';

  // --------------------------------------------------
  // PROJECT FORM
  // --------------------------------------------------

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

  // --------------------------------------------------
  // INITIALIZATION
  // --------------------------------------------------

  ngOnInit(): void {
    this.loadProjects();

    if (this.isOrgAdmin()) {
      this.loadProjectManagers();
    }
  }

  // --------------------------------------------------
  // PROJECT FORM HELPERS
  // --------------------------------------------------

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

  // --------------------------------------------------
  // PROJECT LIST
  // --------------------------------------------------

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

  // Load active Project Managers for Org Admin project assignment.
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

  managerName(project: Project): string {
    if (project.manager_name?.trim()) {
      return project.manager_name;
    }

    const manager = this.managers().find(
      (user) => user.id === project.manager_id,
    );

    return manager?.full_name ?? 'Manager unavailable';
  }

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

  onFiltersChanged(): void {
    this.page.set(1);
    this.loadProjects();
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
    this.loadProjects();
  }

  // --------------------------------------------------
  // CREATE AND EDIT PROJECT
  // --------------------------------------------------

  openCreateModal(): void {
    this.editingProjectId.set(null);

    let managerId = '';

    if (this.isProjectManager()) {
      managerId = this.auth.user()?.id ?? '';
    } else if (this.managers().length === 1) {
      managerId = this.managers()[0].id;
    }

    this.resetProjectForm(managerId);

    this.errorMessage.set('');
    this.showFormModal.set(true);
  }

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

  closeFormModal(): void {
    if (this.saving()) {
      return;
    }

    this.showFormModal.set(false);
    this.editingProjectId.set(null);
    this.resetProjectForm();
  }

  private toISOStringDate(value: string): string | null {
    return value ? `${value}T00:00:00.000Z` : null;
  }

  submitProject(): void {
    this.errorMessage.set('');
    this.successMessage.set('');

    if (this.projectForm.invalid) {
      this.projectForm.markAllAsTouched();
      return;
    }

    const values = this.projectForm.getRawValue();

    const request: CreateProjectRequest = {
      manager_id: values.manager_id,
      name: values.name.trim(),
      description: values.description.trim(),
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

  private finishSaving(message: string): void {
    this.saving.set(false);
    this.showFormModal.set(false);
    this.editingProjectId.set(null);
    this.resetProjectForm();

    this.successMessage.set(message);
    this.page.set(1);
    this.loadProjects();
  }

  private handleSaveError(error: unknown): void {
    this.saving.set(false);

    this.errorMessage.set(
      this.getErrorMessage(
        error,
        'Unable to save the project.',
      ),
    );
  }

  // --------------------------------------------------
  // DELETE PROJECT
  // --------------------------------------------------

  askDeleteConfirmation(project: Project): void {
    this.errorMessage.set('');
    this.deleteTarget.set(project);
  }

  cancelDelete(): void {
    if (this.deleting()) {
      return;
    }

    this.deleteTarget.set(null);
  }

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

  // --------------------------------------------------
  // PROJECT MEMBER MANAGEMENT
  // --------------------------------------------------

  // Open the member-management modal for the selected project.
  openMembersModal(project: Project): void {
    if (!this.canManageProjects()) {
      return;
    }

    this.selectedProjectForMembers.set(project);
    this.projectMembers.set([]);
    this.teamMembers.set([]);

    this.selectedMemberId = '';

    this.memberErrorMessage.set('');
    this.memberSuccessMessage.set('');

    this.showMembersModal.set(true);

    this.loadProjectMembers(project.id);
    this.loadEligibleTeamMembers();
  }

  // Load existing members of the selected project.
  private loadProjectMembers(projectId: string): void {
    this.membersLoading.set(true);
    this.memberErrorMessage.set('');

    this.projectService.getProjectMembers(projectId).subscribe({
      next: (response) => {
        this.projectMembers.set(response.members ?? []);
        this.membersLoading.set(false);
      },

      error: (error: unknown) => {
        this.memberErrorMessage.set(
          this.getErrorMessage(
            error,
            'Unable to load project members.',
          ),
        );

        this.membersLoading.set(false);
      },
    });
  }

  // Retrieve active Team Members belonging to the same organization.
  private loadEligibleTeamMembers(): void {
    this.teamMembersLoading.set(true);

    this.userService
      .getUsers({
        role: 'TEAM_MEMBER',
        is_active: true,
        sort_by: 'full_name',
        sort_order: 'asc',
        page: 1,
        page_size: 100,
      })
      .subscribe({
        next: (response) => {
          this.teamMembers.set(response.users);
          this.teamMembersLoading.set(false);
        },

        error: (error: unknown) => {
          this.teamMembers.set([]);

          this.memberErrorMessage.set(
            this.getErrorMessage(
              error,
              'Unable to load available Team Members.',
            ),
          );

          this.teamMembersLoading.set(false);
        },
      });
  }

  // Add the selected Team Member to the project.
  addProjectMember(): void {
    const project = this.selectedProjectForMembers();
    const userId = this.selectedMemberId;

    if (!project || !userId || !this.canManageProjects()) {
      this.memberErrorMessage.set(
        'Please select a Team Member.',
      );
      return;
    }

    this.memberErrorMessage.set('');
    this.memberSuccessMessage.set('');
    this.addingMember.set(true);

    const request: AddProjectMemberRequest = {
      user_id: userId,
    };

    this.projectService
      .addProjectMember(project.id, request)
      .subscribe({
        next: () => {
          this.addingMember.set(false);
          this.selectedMemberId = '';

          this.memberSuccessMessage.set(
            'Team Member added successfully.',
          );

          this.loadProjectMembers(project.id);
        },

        error: (error: unknown) => {
          this.addingMember.set(false);

          this.memberErrorMessage.set(
            this.getErrorMessage(
              error,
              'Unable to add this Team Member.',
            ),
          );
        },
      });
  }

  // Remove a Team Member after confirmation.
  removeProjectMember(member: ProjectMember): void {
    const project = this.selectedProjectForMembers();

    if (!project || !this.canManageProjects()) {
      return;
    }

    const memberName =
      member.user?.full_name ?? 'this Team Member';

    const confirmed = window.confirm(
      `Remove ${memberName} from ${project.name}?`,
    );

    if (!confirmed) {
      return;
    }

    this.memberErrorMessage.set('');
    this.memberSuccessMessage.set('');
    this.removingMemberId.set(member.user_id);

    this.projectService
      .removeProjectMember(project.id, member.user_id)
      .subscribe({
        next: () => {
          this.removingMemberId.set(null);

          this.memberSuccessMessage.set(
            `${memberName} was removed from the project.`,
          );

          this.loadProjectMembers(project.id);
        },

        error: (error: unknown) => {
          this.removingMemberId.set(null);

          this.memberErrorMessage.set(
            this.getErrorMessage(
              error,
              'Unable to remove this Team Member.',
            ),
          );
        },
      });
  }

  // Close the member-management modal.
  closeMembersModal(): void {
    if (
      this.addingMember() ||
      this.removingMemberId() !== null
    ) {
      return;
    }

    this.showMembersModal.set(false);
    this.selectedProjectForMembers.set(null);

    this.projectMembers.set([]);
    this.teamMembers.set([]);

    this.selectedMemberId = '';

    this.memberErrorMessage.set('');
    this.memberSuccessMessage.set('');
  }

  // --------------------------------------------------
  // ERROR HANDLING
  // --------------------------------------------------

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
