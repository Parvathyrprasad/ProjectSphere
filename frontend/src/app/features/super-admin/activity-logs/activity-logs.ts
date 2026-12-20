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
} from '@angular/forms';

import { AuditService } from '../../../core/services/audit.service';

import type {
  AuditLog,
  AuditLogListParams,
} from '../../../core/models/audit.model';

import { DataTableComponent } from '../../../shared/components/data-table/data-table';

import type {
  DataTableColumn,
} from '../../../shared/components/data-table/data-table';

@Component({
  selector: 'app-activity-logs',
  standalone: true,
  imports: [
    ReactiveFormsModule,
    DataTableComponent,
  ],
  templateUrl: './activity-logs.html',
  styleUrl: './activity-logs.scss',
})
export class ActivityLogsComponent implements OnInit {
  private readonly auditService = inject(AuditService);
  private readonly fb = inject(FormBuilder);

  // Data
  readonly logs = signal<AuditLog[]>([]);
  readonly loading = signal(false);
  readonly errorMessage = signal<string | null>(null);

  // Pagination
  readonly total = signal(0);
  readonly page = signal(1);
  readonly pageSize = signal(10);

  readonly totalPages = computed(() =>
    Math.max(1, Math.ceil(this.total() / this.pageSize())),
  );

  // Filters
  readonly filters = this.fb.nonNullable.group({
    actor_id: [''],
    action: [''],
    entity_type: [''],
    entity_id: [''],
    from: [''],
    to: [''],
  });

  // Table columns
  readonly columns: readonly DataTableColumn<AuditLog>[] = [
    {
      key: 'created_at',
      label: 'Date and time',
      sortable: false,
      searchable: false,
      format: (value) => {
        if (typeof value !== 'string') {
          return '—';
        }

        const date = new Date(value);

        return Number.isNaN(date.getTime())
          ? value
          : date.toLocaleString('en-IN');
      },
    },
    {
      key: 'actor_id',
      label: 'Actor ID',
      sortable: false,
      searchable: false,
    },
    {
      key: 'action',
      label: 'Action',
      sortable: false,
      searchable: false,
    },
    {
      key: 'entity_type',
      label: 'Entity',
      sortable: false,
      searchable: false,
    },
    {
      key: 'entity_id',
      label: 'Entity ID',
      sortable: false,
      searchable: false,
    },
    {
      key: 'tenant_id',
      label: 'Tenant ID',
      sortable: false,
      searchable: false,
    },
    {
      key: 'metadata',
      label: 'Metadata',
      sortable: false,
      searchable: false,
      format: (value) => {
        if (value === null || value === undefined) {
          return '—';
        }

        try {
          return JSON.stringify(value);
        } catch {
          return '—';
        }
      },
    },
  ];

  ngOnInit(): void {
    this.loadLogs();
  }

  // Retrieve platform-wide audit logs
  loadLogs(): void {
    this.loading.set(true);
    this.errorMessage.set(null);

    const values = this.filters.getRawValue();

    const params: AuditLogListParams = {
      actor_id: values.actor_id.trim() || undefined,
      action: values.action.trim() || undefined,
      entity_type: values.entity_type.trim() || undefined,
      entity_id: values.entity_id.trim() || undefined,

      from: values.from
        ? new Date(`${values.from}T00:00:00`).toISOString()
        : undefined,

      to: values.to
        ? new Date(`${values.to}T23:59:59.999`).toISOString()
        : undefined,

      page: this.page(),
      page_size: this.pageSize(),
    };

    this.auditService.getPlatformAuditLogs(params).subscribe({
      next: (response) => {
        this.logs.set(response.audit_logs ?? []);
        this.total.set(response.total);
        this.page.set(response.page);
        this.pageSize.set(response.page_size);
        this.loading.set(false);
      },

      error: (error: unknown) => {
        this.logs.set([]);
        this.total.set(0);
        this.errorMessage.set(this.getErrorMessage(error));
        this.loading.set(false);
      },
    });
  }

  // Apply filters
  applyFilters(): void {
    const { from, to } = this.filters.getRawValue();

    if (from && to && from > to) {
      this.errorMessage.set(
        'Start date cannot be after end date.',
      );
      return;
    }

    this.page.set(1);
    this.loadLogs();
  }

  // Clear all filters
  clearFilters(): void {
    this.filters.reset({
      actor_id: '',
      action: '',
      entity_type: '',
      entity_id: '',
      from: '',
      to: '',
    });

    this.errorMessage.set(null);
    this.page.set(1);
    this.loadLogs();
  }

  // Change page
  changePage(nextPage: number): void {
    if (
      this.loading() ||
      nextPage < 1 ||
      nextPage > this.totalPages()
    ) {
      return;
    }

    this.page.set(nextPage);
    this.loadLogs();
  }

  // Change page size
  changePageSize(size: number): void {
    if (
      this.loading() ||
      ![2, 5, 10, 25, 50].includes(size)
    ) {
      return;
    }

    this.pageSize.set(size);
    this.page.set(1);
    this.loadLogs();
  }

  // Error handling
  private getErrorMessage(error: unknown): string {
    if (
      typeof error === 'object' &&
      error !== null &&
      'apiMessage' in error &&
      typeof error.apiMessage === 'string'
    ) {
      return error.apiMessage;
    }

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

    return 'Unable to load activity logs. Please try again.';
  }
}