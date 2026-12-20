import { DatePipe } from '@angular/common';
import { HttpErrorResponse } from '@angular/common/http';
import { Component, computed, inject, OnInit, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';

import {
  AuditLog,
  AuditLogListParams,
} from '../../../core/models/audit.model';
import { AuditService } from '../../../core/services/audit.service';

@Component({
  selector: 'app-audit-logs',
  standalone: true,
  imports: [FormsModule, DatePipe],
  templateUrl: './audit-logs.html',
  styleUrl: './audit-logs.scss',
})
export class AuditLogsComponent implements OnInit {
  private readonly auditService = inject(AuditService);

  readonly logs = signal<AuditLog[]>([]);
  readonly loading = signal(false);
  readonly errorMessage = signal('');

  readonly total = signal(0);
  readonly page = signal(1);
  readonly pageSize = signal(10);

  readonly totalPages = computed(() =>
    Math.max(1, Math.ceil(this.total() / this.pageSize())),
  );

  readonly startRecord = computed(() =>
    this.total() === 0
      ? 0
      : (this.page() - 1) * this.pageSize() + 1,
  );

  readonly endRecord = computed(() =>
    Math.min(this.page() * this.pageSize(), this.total()),
  );

  // Filter values.
  actorId = '';
  actionFilter = '';
  entityTypeFilter = '';
  entityIdFilter = '';
  fromDate = '';
  toDate = '';

  readonly pageSizeOptions = [10, 25, 50, 100];

  ngOnInit(): void {
    this.loadLogs();
  }

  // Retrieve audit records belonging to the authenticated tenant.
  loadLogs(): void {
    this.loading.set(true);
    this.errorMessage.set('');

    const params: AuditLogListParams = {
      actor_id: this.actorId.trim() || undefined,
      action: this.actionFilter.trim() || undefined,
      entity_type: this.entityTypeFilter.trim() || undefined,
      entity_id: this.entityIdFilter.trim() || undefined,
      from: this.fromDate || undefined,
      to: this.toDate || undefined,
      page: this.page(),
      page_size: this.pageSize(),
    };

    this.auditService.getTenantAuditLogs(params).subscribe({
      next: (response) => {
        this.logs.set(response.audit_logs);
        this.total.set(response.total);
        this.page.set(response.page);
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

  // Apply filters and return to the first page.
  applyFilters(): void {
    this.errorMessage.set('');

    if (this.fromDate && this.toDate && this.fromDate > this.toDate) {
      this.errorMessage.set(
        'Start date cannot be later than end date.',
      );
      return;
    }

    this.page.set(1);
    this.loadLogs();
  }

  // Clear all filters.
  clearFilters(): void {
    this.actorId = '';
    this.actionFilter = '';
    this.entityTypeFilter = '';
    this.entityIdFilter = '';
    this.fromDate = '';
    this.toDate = '';

    this.page.set(1);
    this.loadLogs();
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
    this.loadLogs();
  }

  // Change the number of records displayed per page.
  changePageSize(nextPageSize: number): void {
    if (
      !this.pageSizeOptions.includes(nextPageSize) ||
      nextPageSize === this.pageSize()
    ) {
      return;
    }

    this.pageSize.set(nextPageSize);
    this.page.set(1);
    this.loadLogs();
  }

  // Convert an action identifier into readable text.
  formatAction(action: string): string {
    return action
      .split('_')
      .filter(Boolean)
      .map((word) => word.charAt(0).toUpperCase() + word.slice(1))
      .join(' ');
  }

  // Convert an entity type into readable text.
  formatEntityType(entityType: string): string {
    return entityType
      .replace(/_/g, ' ')
      .replace(/\b\w/g, (character) => character.toUpperCase());
  }

  // Display a short actor ID because the API returns actor_id, not the actor's name.
  formatActor(actorId: string): string {
    return actorId.length > 12
      ? `${actorId.slice(0, 8)}...${actorId.slice(-4)}`
      : actorId;
  }

  // Safely display audit metadata.
  formatMetadata(metadata?: Record<string, unknown>): string {
    if (!metadata || Object.keys(metadata).length === 0) {
      return '—';
    }

    try {
      return JSON.stringify(metadata);
    } catch {
      return 'Metadata unavailable';
    }
  }

  private getErrorMessage(error: unknown): string {
    if (error instanceof HttpErrorResponse) {
      const body = error.error as {
        error?: { message?: string };
        message?: string;
      } | null;

      if (body?.error?.message) {
        return body.error.message;
      }

      if (body?.message) {
        return body.message;
      }

      if (error.status === 0) {
        return 'Cannot connect to the backend. Check that the Go server is running.';
      }

      if (error.status === 401) {
        return 'Your session has expired. Please sign in again.';
      }

      if (error.status === 403) {
        return 'Only Organization Admins can access tenant audit logs.';
      }
    }

    return 'Unable to load audit logs. Please try again.';
  }
}