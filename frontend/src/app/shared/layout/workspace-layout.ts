
import { Component, computed, inject, signal } from '@angular/core';

import {
  RouterLink,
  RouterLinkActive,
  RouterOutlet,
} from '@angular/router';

import { AuthService } from '../../core/services/auth.service';

@Component({
  selector: 'app-workspace-layout',
  standalone: true,
  imports: [
    RouterOutlet,
    RouterLink,
    RouterLinkActive,
  ],
  templateUrl: './workspace-layout.html',
  styleUrl: './workspace-layout.scss',
})
export class WorkspaceLayoutComponent {
  readonly auth = inject(AuthService);

  // Sidebar state
  readonly sidebarOpen = signal(false);

  // Authenticated user
  readonly user = this.auth.user;

  // Check whether the logged-in user is Super Admin
  readonly isSuperAdmin = computed(
    () => this.user()?.role === 'SUPER_ADMIN',
  );

  // Check whether the logged-in user is Organization Admin
  readonly isOrgAdmin = computed(
    () => this.user()?.role === 'ORG_ADMIN',
  );

  // Workspace heading
  readonly workspaceName = computed(() =>
    this.isSuperAdmin()
      ? 'Platform Administration'
      : 'Organization Workspace',
  );

  // Dashboard route based on user role
  readonly dashboardLink = computed(() =>
    this.isSuperAdmin()
      ? '/admin'
      : '/app/dashboard',
  );

  // Generate initials for the profile avatar
  readonly userInitials = computed(() => {
    const name = this.user()?.full_name ?? 'User';

    return name
      .split(' ')
      .filter(Boolean)
      .slice(0, 2)
      .map((part) => part[0].toUpperCase())
      .join('');
  });

  // Close the mobile sidebar
  closeSidebar(): void {
    this.sidebarOpen.set(false);
  }

  // Open or close the mobile sidebar
  toggleSidebar(): void {
    this.sidebarOpen.update((open) => !open);
  }

  // Sign out the authenticated user
  logout(): void {
    this.auth.logout();
  }
}
