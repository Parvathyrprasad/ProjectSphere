import {
  Component,
  computed,
  inject,
  OnInit,
  signal,
} from '@angular/core';
import { HttpErrorResponse } from '@angular/common/http';

import { AuthService } from '../../core/services/auth.service';
import { DashboardService } from '../../core/services/dashboard.service';
import { TenantDashboardStats } from '../../core/models/dashboard.model';

@Component({
  selector: 'app-tenant-home',
  standalone: true,
  templateUrl: './tenant-home.html',
  styleUrl: './tenant-home.scss',
})
export class TenantHomeComponent implements OnInit {
  private readonly dashboardService = inject(DashboardService);
  private readonly authService = inject(AuthService);

  readonly dashboard = signal<TenantDashboardStats | null>(null);
  readonly loading = signal(true);
  readonly errorMessage = signal<string | null>(null);

  // Identify the currently authenticated user's role.
  readonly role = this.authService.role;

  readonly isOrgAdmin = computed(
    () => this.role() === 'ORG_ADMIN',
  );

  readonly isProjectManager = computed(
    () => this.role() === 'PROJECT_MANAGER',
  );

  readonly isTeamMember = computed(
    () => this.role() === 'TEAM_MEMBER',
  );

  // Calculate task distribution from the dashboard data.
  readonly taskStatuses = computed(() => {
    const stats = this.dashboard();

    if (!stats) {
      return [];
    }

    return [
      {
        label: 'To Do',
        value: stats.todo_tasks,
        className: 'todo',
      },
      {
        label: 'In Progress',
        value: stats.in_progress_tasks,
        className: 'progress',
      },
      {
        label: 'In Review',
        value: stats.review_tasks,
        className: 'review',
      },
      {
        label: 'Done',
        value: stats.done_tasks,
        className: 'done',
      },
    ];
  });

  ngOnInit(): void {
    this.loadDashboard();
  }

  loadDashboard(): void {
    this.loading.set(true);
    this.errorMessage.set(null);

    // Allow organization admins, project managers,
    // and team members to access the dashboard.
    if (
      !this.isOrgAdmin() &&
      !this.isProjectManager() &&
      !this.isTeamMember()
    ) {
      this.errorMessage.set(
        'Your account does not have access to this dashboard.',
      );

      this.loading.set(false);
      return;
    }

    this.dashboardService.getTenantDashboard().subscribe({
      next: (response) => {
        this.dashboard.set(response.dashboard);
        this.loading.set(false);
      },

      error: (error: unknown) => {
        let message = 'Unable to load your dashboard.';

        if (
          error instanceof HttpErrorResponse &&
          typeof error.error?.error?.message === 'string'
        ) {
          message = error.error.error.message;
        } else if (
          error instanceof HttpErrorResponse &&
          error.status === 0
        ) {
          message =
            'Cannot connect to the backend. Check that the Go server is running.';
        }

        this.errorMessage.set(message);
        this.loading.set(false);
      },
    });
  }

  taskPercentage(value: number): number {
    const total = this.dashboard()?.total_tasks ?? 0;

    return total > 0
      ? Math.round((value / total) * 100)
      : 0;
  }
}