
import {
  Component,
  computed,
  inject,
  OnInit,
  signal,
} from '@angular/core';
import { HttpErrorResponse } from '@angular/common/http';

import { DashboardService } from '../../core/services/dashboard.service';
import { SuperAdminDashboardStats } from '../../core/models/dashboard.model';

@Component({
  selector: 'app-super-admin-home',
  standalone: true,
  templateUrl: './super-admin-home.html',
  styleUrl: './super-admin-home.scss',
})
export class SuperAdminHomeComponent implements OnInit {
  private readonly dashboardService = inject(DashboardService);

  readonly dashboard = signal<SuperAdminDashboardStats | null>(null);
  readonly loading = signal(true);
  readonly errorMessage = signal<string | null>(null);

  readonly tenantActivePercentage = computed(() => {
    const stats = this.dashboard();
    if (!stats || stats.total_tenants === 0) return 0;

    return Math.round(
      (stats.active_tenants / stats.total_tenants) * 100,
    );
  });

  readonly userActivePercentage = computed(() => {
    const stats = this.dashboard();
    if (!stats || stats.total_users === 0) return 0;

    return Math.round(
      (stats.active_users / stats.total_users) * 100,
    );
  });

  ngOnInit(): void {
    this.loadDashboard();
  }

  loadDashboard(): void {
    this.loading.set(true);
    this.errorMessage.set(null);

    this.dashboardService.getSuperAdminDashboard().subscribe({
      next: (response) => {
        this.dashboard.set(response.dashboard);
        this.loading.set(false);
      },

      error: (error: unknown) => {
        let message = 'Unable to load the platform dashboard.';

        if (
          error instanceof HttpErrorResponse &&
          typeof error.error?.error?.message === 'string'
        ) {
          message = error.error.error.message;
        } else if (error instanceof HttpErrorResponse && error.status === 0) {
          message = 'Cannot connect to the backend. Check that the Go server is running.';
        }

        this.errorMessage.set(message);
        this.loading.set(false);
      },
    });
  }
}
