
import {
  Component,
  computed,
  inject,
  OnInit,
  signal,
} from '@angular/core';

import { DatePipe } from '@angular/common';
import { HttpErrorResponse } from '@angular/common/http';

import {
  FormBuilder,
  ReactiveFormsModule,
  Validators,
} from '@angular/forms';

import { AuthService } from '../../../core/services/auth.service';
import { UserService } from '../../../core/services/user.service';

import {
  CreateUserRequest,
  OrganizationUser,
  TenantUserRole,
  UpdateUserRequest,
  UserListParams,
} from '../../../core/models/user.model';

type UserStatusFilter = 'all' | 'active' | 'inactive';
type UserModalMode = 'create' | 'edit' | null;

@Component({
  selector: 'app-user-management',
  standalone: true,
  imports: [DatePipe, ReactiveFormsModule],
  templateUrl: './user-management.html',
  styleUrl: './user-management.scss',
})
export class UserManagementComponent implements OnInit {
  private readonly userService = inject(UserService);
  private readonly auth = inject(AuthService);
  private readonly fb = inject(FormBuilder);

  readonly currentUser = this.auth.user;

  // Table state
  readonly users = signal<OrganizationUser[]>([]);
  readonly total = signal(0);
  readonly loading = signal(true);

  // Feedback
  readonly errorMessage = signal<string | null>(null);
  readonly successMessage = signal<string | null>(null);

  // Search, filtering and sorting
  readonly searchTerm = signal('');
  readonly selectedRole = signal<TenantUserRole | ''>('');
  readonly selectedStatus = signal<UserStatusFilter>('all');

  readonly sortBy = signal<'full_name' | 'created_at'>('created_at');
  readonly sortOrder = signal<'asc' | 'desc'>('desc');

  // Pagination
  readonly page = signal(1);
  readonly pageSize = 10;

  readonly totalPages = computed(() =>
    Math.max(1, Math.ceil(this.total() / this.pageSize)),
  );

  readonly firstItem = computed(() =>
    this.total() === 0
      ? 0
      : (this.page() - 1) * this.pageSize + 1,
  );

  readonly lastItem = computed(() =>
    Math.min(this.page() * this.pageSize, this.total()),
  );

  // Modal and action state
  readonly modalMode = signal<UserModalMode>(null);
  readonly selectedUser = signal<OrganizationUser | null>(null);
  readonly pendingUser = signal<OrganizationUser | null>(null);

  readonly isSaving = signal(false);
  readonly isUpdatingStatus = signal(false);
  readonly formError = signal<string | null>(null);

  readonly userForm = this.fb.nonNullable.group({
    full_name: ['', [
      Validators.required,
      Validators.maxLength(150),
    ]],
    email: ['', [
      Validators.required,
      Validators.email,
      Validators.maxLength(254),
    ]],
    password: ['', [Validators.minLength(8)]],
    role: this.fb.nonNullable.control<TenantUserRole>(
      'TEAM_MEMBER',
      Validators.required,
    ),
  });

  ngOnInit(): void {
    this.loadUsers();
  }

  // Load users belonging to the authenticated organization.
  loadUsers(): void {
    this.loading.set(true);
    this.errorMessage.set(null);

    const status = this.selectedStatus();

    const params: UserListParams = {
      search: this.searchTerm(),
      role: this.selectedRole(),
      is_active:
        status === 'active'
          ? true
          : status === 'inactive'
            ? false
            : undefined,
      sort_by: this.sortBy(),
      sort_order: this.sortOrder(),
      page: this.page(),
      page_size: this.pageSize,
    };

    this.userService.getUsers(params).subscribe({
      next: (response) => {
        this.users.set(response.users);
        this.total.set(response.total);
        this.loading.set(false);
      },
      error: (error: unknown) => {
        this.errorMessage.set(this.getErrorMessage(error));
        this.loading.set(false);
      },
    });
  }

  // Search by name or email.
  onSearchChange(value: string): void {
    this.searchTerm.set(value);
    this.page.set(1);
    this.loadUsers();
  }

  onRoleChange(value: string): void {
    const roles: TenantUserRole[] = [
      'ORG_ADMIN',
      'PROJECT_MANAGER',
      'TEAM_MEMBER',
    ];

    this.selectedRole.set(
      roles.includes(value as TenantUserRole)
        ? value as TenantUserRole
        : '',
    );

    this.page.set(1);
    this.loadUsers();
  }

  onStatusChange(value: string): void {
    const status: UserStatusFilter =
      value === 'active' || value === 'inactive'
        ? value
        : 'all';

    this.selectedStatus.set(status);
    this.page.set(1);
    this.loadUsers();
  }

  onSortChange(value: string): void {
    if (value !== 'full_name' && value !== 'created_at') {
      return;
    }

    this.sortBy.set(value);
    this.page.set(1);
    this.loadUsers();
  }

  toggleSortOrder(): void {
    this.sortOrder.update((order) =>
      order === 'asc' ? 'desc' : 'asc',
    );

    this.loadUsers();
  }

  changePage(nextPage: number): void {
    if (
      nextPage < 1 ||
      nextPage > this.totalPages() ||
      this.loading()
    ) {
      return;
    }

    this.page.set(nextPage);
    this.loadUsers();
  }

  // Open the create-user form.
  openCreateModal(): void {
    this.selectedUser.set(null);
    this.formError.set(null);

    this.userForm.reset({
      full_name: '',
      email: '',
      password: '',
      role: 'TEAM_MEMBER',
    });

    this.userForm.controls.password.setValidators([
      Validators.required,
      Validators.minLength(8),
    ]);

    this.userForm.controls.password.updateValueAndValidity();

    this.modalMode.set('create');
  }

  // Open the edit-user form.
  openEditModal(user: OrganizationUser): void {
    this.selectedUser.set(user);
    this.formError.set(null);

    this.userForm.reset({
      full_name: user.full_name,
      email: user.email,
      password: '',
      role: user.role,
    });

    // Password is optional when editing.
    this.userForm.controls.password.setValidators([
      Validators.minLength(8),
    ]);

    this.userForm.controls.password.updateValueAndValidity();

    this.modalMode.set('edit');
  }

  closeUserModal(): void {
    if (this.isSaving()) return;

    this.modalMode.set(null);
    this.selectedUser.set(null);
    this.formError.set(null);

    this.userForm.reset({
      full_name: '',
      email: '',
      password: '',
      role: 'TEAM_MEMBER',
    });
  }

  // Create or update a user.
  saveUser(): void {
    if (this.userForm.invalid || this.isSaving()) {
      this.userForm.markAllAsTouched();
      return;
    }

    const value = this.userForm.getRawValue();

    this.isSaving.set(true);
    this.formError.set(null);

    if (this.modalMode() === 'create') {
      const request: CreateUserRequest = {
        full_name: value.full_name.trim(),
        email: value.email.trim(),
        password: value.password,
        role: value.role,
      };

      this.userService.createUser(request).subscribe({
        next: (response) => {
          this.isSaving.set(false);
          this.modalMode.set(null);
          this.successMessage.set(response.message);
          this.page.set(1);
          this.loadUsers();
        },
        error: (error: unknown) => {
          this.isSaving.set(false);
          this.formError.set(this.getErrorMessage(error));
        },
      });

      return;
    }

    const user = this.selectedUser();

    if (!user) {
      this.isSaving.set(false);
      return;
    }

    const request: UpdateUserRequest = {
      full_name: value.full_name.trim(),
      email: value.email.trim(),
      role: value.role,
    };

    if (value.password.trim()) {
      request.password = value.password;
    }

    this.userService.updateUser(user.id, request).subscribe({
      next: (response) => {
        this.isSaving.set(false);
        this.modalMode.set(null);
        this.successMessage.set(response.message);
        this.loadUsers();
      },
      error: (error: unknown) => {
        this.isSaving.set(false);
        this.formError.set(this.getErrorMessage(error));
      },
    });
  }

  // Check whether an action concerns the logged-in user.
  isCurrentUser(user: OrganizationUser): boolean {
    return this.currentUser()?.id === user.id;
  }

  // Open confirmation before changing account status.
  requestStatusChange(user: OrganizationUser): void {
    if (this.isCurrentUser(user) && user.is_active) {
      this.errorMessage.set(
        'You cannot deactivate your own account.',
      );
      return;
    }

    this.pendingUser.set(user);
  }

  cancelStatusChange(): void {
    if (!this.isUpdatingStatus()) {
      this.pendingUser.set(null);
    }
  }

  // Activate or deactivate the selected user.
  confirmStatusChange(): void {
    const user = this.pendingUser();

    if (!user || this.isUpdatingStatus()) return;

    if (this.isCurrentUser(user) && user.is_active) {
      this.pendingUser.set(null);
      this.errorMessage.set(
        'You cannot deactivate your own account.',
      );
      return;
    }

    this.isUpdatingStatus.set(true);

    const request$ = user.is_active
      ? this.userService.deactivateUser(user.id)
      : this.userService.updateUser(user.id, {
          full_name: user.full_name,
          email: user.email,
          role: user.role,
          is_active: true,
        });

    request$.subscribe({
      next: (response) => {
        this.isUpdatingStatus.set(false);
        this.pendingUser.set(null);
        this.successMessage.set(response.message);
        this.loadUsers();
      },
      error: (error: unknown) => {
        this.isUpdatingStatus.set(false);
        this.pendingUser.set(null);
        this.errorMessage.set(this.getErrorMessage(error));
      },
    });
  }

  dismissMessages(): void {
    this.successMessage.set(null);
    this.errorMessage.set(null);
  }

  private getErrorMessage(error: unknown): string {
    if (
      error instanceof HttpErrorResponse &&
      typeof error.error?.error?.message === 'string'
    ) {
      return error.error.error.message;
    }

    if (
      error instanceof HttpErrorResponse &&
      error.status === 0
    ) {
      return 'Cannot connect to the backend. Check that the Go server is running.';
    }

    return 'Something went wrong. Please try again.';
  }
}
