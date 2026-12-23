
import {
  Component,
  computed,
  inject,
  OnInit,
  signal,
} from '@angular/core';

import { HttpErrorResponse } from '@angular/common/http';

import {
  FormBuilder,
  ReactiveFormsModule,
  Validators,
} from '@angular/forms';

import { DataTableComponent } from '../../../shared/components/data-table/data-table';

import type {
  DataTableAction,
  DataTableActionEvent,
  DataTableColumn,
} from '../../../shared/components/data-table/data-table';

import { TenantService } from '../../../core/services/tenant.service';

import type {
  CreateTenantRequest,
  Tenant,
  TenantStatus,
} from '../../../core/models/tenant.model';

@Component({
  selector: 'app-tenant-management',
  standalone: true,
  imports: [
    ReactiveFormsModule,
    DataTableComponent,
  ],
  templateUrl: './tenant-management.html',
  styleUrl: './tenant-management.scss',
})
export class TenantManagementComponent implements OnInit {
  private readonly tenantService = inject(TenantService);
  private readonly fb = inject(FormBuilder);

  // =====================================================
  // TENANT DATA
  // =====================================================

  readonly tenants = signal<Tenant[]>([]);

  readonly loading = signal(true);

  readonly errorMessage = signal<string | null>(null);

  readonly successMessage = signal<string | null>(null);

  readonly total = signal(0);

  // =====================================================
  // SEARCH AND FILTER STATE
  // =====================================================

  readonly searchTerm = signal('');

  readonly selectedStatus = signal<TenantStatus | ''>('');

  readonly page = signal(1);

  readonly pageSize = signal(10);

  // =====================================================
  // DATATABLE COLUMN CONFIGURATION
  // =====================================================

  readonly tenantColumns: readonly DataTableColumn<Tenant>[] = [
    {
      key: 'name',
      label: 'Organization',
      sortable: false,
      searchable: true,
      filterable: false,
    },
    {
      key: 'contact_email',
      label: 'Contact email',
      sortable: false,
      searchable: true,
      filterable: false,
    },
    {
      key: 'slug',
      label: 'Slug',
      sortable: false,
      searchable: true,
      filterable: false,
    },
    {
      key: 'status',
      label: 'Status',
      sortable: false,
      searchable: true,
      filterable: false,
      format: (value) =>
        value === 'ACTIVE' ? 'Active' : 'Inactive',
    },
    {
      key: 'created_at',
      label: 'Created',
      sortable: false,
      searchable: false,
      filterable: false,
      format: (value) => {
        if (typeof value !== 'string') {
          return '—';
        }

        const date = new Date(value);

        if (Number.isNaN(date.getTime())) {
          return value;
        }

        return date.toLocaleDateString('en-IN', {
          day: '2-digit',
          month: 'short',
          year: 'numeric',
        });
      },
    },
  ];

  // =====================================================
  // DATATABLE ROW ACTIONS
  // =====================================================

  readonly tenantActions: readonly DataTableAction<Tenant>[] = [
    {
      id: 'toggle-status',

      label: (tenant) =>
        tenant.status === 'ACTIVE'
          ? 'Deactivate'
          : 'Activate',

      className: (tenant) =>
        tenant.status === 'ACTIVE'
          ? 'danger'
          : 'success',
    },
  ];

  // =====================================================
  // PAGINATION
  // =====================================================

  readonly totalPages = computed(() =>
    Math.max(
      1,
      Math.ceil(this.total() / this.pageSize()),
    ),
  );

  readonly firstItem = computed(() =>
    this.total() === 0
      ? 0
      : (this.page() - 1) * this.pageSize() + 1,
  );

  readonly lastItem = computed(() =>
    Math.min(
      this.page() * this.pageSize(),
      this.total(),
    ),
  );

  // =====================================================
  // MODAL AND ACTION STATE
  // =====================================================

  readonly createModalOpen = signal(false);

  readonly pendingTenant = signal<Tenant | null>(null);

  readonly isCreating = signal(false);

  readonly isUpdating = signal(false);

  readonly formError = signal<string | null>(null);

  // =====================================================
  // CREATE ORGANIZATION AND FIRST ADMIN FORM
  // =====================================================

  readonly createForm = this.fb.nonNullable.group({
    // Organization details.
    name: [
      '',
      [
        Validators.required,
        Validators.maxLength(120),
      ],
    ],

    slug: [
      '',
      [
        Validators.required,
        Validators.pattern(/^[a-z0-9]+(?:-[a-z0-9]+)*$/),
      ],
    ],

    contact_email: [
      '',
      [
        Validators.required,
        Validators.email,
      ],
    ],

    // First organization administrator details.
    admin_full_name: [
      '',
      [
        Validators.required,
        Validators.maxLength(120),
      ],
    ],

    admin_email: [
      '',
      [
        Validators.required,
        Validators.email,
      ],
    ],

    admin_password: [
      '',
      [
        Validators.required,
        Validators.minLength(8),
        Validators.maxLength(72),
      ],
    ],
  });

  // =====================================================
  // INITIALIZATION
  // =====================================================

  ngOnInit(): void {
    this.loadTenants();
  }

  // =====================================================
  // FETCH TENANTS
  // =====================================================

  loadTenants(): void {
    this.loading.set(true);
    this.errorMessage.set(null);

    this.tenantService.getTenants({
      search: this.searchTerm(),
      status: this.selectedStatus(),
      page: this.page(),
      page_size: this.pageSize(),
    }).subscribe({
      next: (response) => {
        this.tenants.set(response.tenants);
        this.total.set(response.total);
        this.loading.set(false);
      },

      error: (error: unknown) => {
        this.errorMessage.set(
          this.getErrorMessage(error),
        );

        this.loading.set(false);
      },
    });
  }

  // =====================================================
  // DATATABLE SEARCH
  // =====================================================

  onSearchChange(value: string): void {
    this.searchTerm.set(value);
    this.page.set(1);
    this.loadTenants();
  }

  // =====================================================
  // STATUS FILTER
  // =====================================================

  onStatusChange(value: string): void {
    const status: TenantStatus | '' =
      value === 'ACTIVE' || value === 'INACTIVE'
        ? value
        : '';

    this.selectedStatus.set(status);
    this.page.set(1);
    this.loadTenants();
  }

  // =====================================================
  // DATATABLE PAGE CHANGE
  // =====================================================

  changePage(nextPage: number): void {
    if (
      this.loading() ||
      nextPage < 1 ||
      nextPage > this.totalPages()
    ) {
      return;
    }

    this.page.set(nextPage);
    this.loadTenants();
  }

  // =====================================================
  // DATATABLE PAGE SIZE CHANGE
  // =====================================================

  onPageSizeChange(size: number): void {
    const allowedPageSizes = [2, 5, 10, 25, 50];

    if (
      this.loading() ||
      !allowedPageSizes.includes(size)
    ) {
      return;
    }

    this.pageSize.set(size);
    this.page.set(1);
    this.loadTenants();
  }

  // =====================================================
  // DATATABLE ROW ACTION
  // =====================================================

  onTenantAction(
    event: DataTableActionEvent<Tenant>,
  ): void {
    if (event.actionId === 'toggle-status') {
      this.requestStatusChange(event.row);
    }
  }

  // =====================================================
  // CREATE ORGANIZATION MODAL
  // =====================================================

  openCreateModal(): void {
    this.formError.set(null);
    this.createModalOpen.set(true);
  }

  closeCreateModal(): void {
    if (this.isCreating()) {
      return;
    }

    this.createModalOpen.set(false);
    this.formError.set(null);

    this.resetCreateForm();
  }

  // Reset all organization and admin form fields.
  private resetCreateForm(): void {
    this.createForm.reset({
      name: '',
      slug: '',
      contact_email: '',
      admin_full_name: '',
      admin_email: '',
      admin_password: '',
    });
  }

  // =====================================================
  // CREATE ORGANIZATION AND FIRST ADMIN
  // =====================================================

  createTenant(): void {
    if (
      this.createForm.invalid ||
      this.isCreating()
    ) {
      this.createForm.markAllAsTouched();
      return;
    }

    const values = this.createForm.getRawValue();

    // Construct the complete request for the backend.
    const request: CreateTenantRequest = {
      name: values.name.trim(),
      slug: values.slug.trim().toLowerCase(),
      contact_email: values.contact_email.trim().toLowerCase(),
      admin_full_name: values.admin_full_name.trim(),
      admin_email: values.admin_email.trim().toLowerCase(),
      admin_password: values.admin_password,
    };

    this.isCreating.set(true);
    this.formError.set(null);

    this.tenantService.createTenant(request).subscribe({
      next: (response) => {
        this.isCreating.set(false);
        this.createModalOpen.set(false);

        this.successMessage.set(response.message);

        // Clear the password and all other form values.
        this.resetCreateForm();

        this.page.set(1);
        this.loadTenants();
      },

      error: (error: unknown) => {
        this.isCreating.set(false);

        this.formError.set(
          this.getErrorMessage(error),
        );
      },
    });
  }

  // =====================================================
  // REQUEST STATUS CHANGE
  // =====================================================

  requestStatusChange(tenant: Tenant): void {
    if (this.isUpdating()) {
      return;
    }

    this.pendingTenant.set(tenant);
  }

  cancelStatusChange(): void {
    if (!this.isUpdating()) {
      this.pendingTenant.set(null);
    }
  }

  // =====================================================
  // ACTIVATE / DEACTIVATE ORGANIZATION
  // =====================================================

  confirmStatusChange(): void {
    const tenant = this.pendingTenant();

    if (!tenant || this.isUpdating()) {
      return;
    }

    const newStatus: TenantStatus =
      tenant.status === 'ACTIVE'
        ? 'INACTIVE'
        : 'ACTIVE';

    this.isUpdating.set(true);

    this.tenantService
      .updateTenantStatus(tenant.id, newStatus)
      .subscribe({
        next: (response) => {
          this.isUpdating.set(false);
          this.pendingTenant.set(null);

          this.successMessage.set(response.message);

          this.loadTenants();
        },

        error: (error: unknown) => {
          this.isUpdating.set(false);
          this.pendingTenant.set(null);

          this.errorMessage.set(
            this.getErrorMessage(error),
          );
        },
      });
  }

  // =====================================================
  // DISMISS MESSAGES
  // =====================================================

  dismissMessages(): void {
    this.successMessage.set(null);
    this.errorMessage.set(null);
  }

  // =====================================================
  // ERROR HANDLING
  // =====================================================

  private getErrorMessage(error: unknown): string {
    if (error instanceof HttpErrorResponse) {
      const apiMessage = error.error?.error?.message;

      if (typeof apiMessage === 'string') {
        return apiMessage;
      }

      if (error.status === 409) {
        return 'The organization slug or administrator email is already in use.';
      }

      if (error.status === 0) {
        return 'Cannot connect to the backend. Check that the Go server is running.';
      }
    }

    return 'Something went wrong. Please try again.';
  }
}
