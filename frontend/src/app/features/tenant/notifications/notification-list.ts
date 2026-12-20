
import { DatePipe } from '@angular/common';
import { HttpErrorResponse } from '@angular/common/http';
import { Component, computed, inject, OnInit, signal } from '@angular/core';

import { Notification } from '../../../core/models/notification.model';
import { NotificationService } from '../../../core/services/notification.service';

type NotificationFilter = 'all' | 'unread' | 'read';

@Component({
  selector: 'app-notification-list',
  standalone: true,
  imports: [DatePipe],
  templateUrl: './notification-list.html',
  styleUrl: './notification-list.scss',
})
export class NotificationListComponent implements OnInit {
  private readonly notificationService = inject(NotificationService);

  readonly notifications = signal<Notification[]>([]);
  readonly loading = signal(false);
  readonly markingAll = signal(false);
  readonly markingId = signal<string | null>(null);

  readonly errorMessage = signal('');
  readonly successMessage = signal('');

  readonly filter = signal<NotificationFilter>('all');
  readonly unreadCount = signal(0);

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

  ngOnInit(): void {
    this.loadUnreadCount();
    this.loadNotifications();
  }

  // Load notifications using the selected read-status filter.
  loadNotifications(): void {
    this.loading.set(true);
    this.errorMessage.set('');

    const selectedFilter = this.filter();

    const isRead =
      selectedFilter === 'unread'
        ? false
        : selectedFilter === 'read'
          ? true
          : undefined;

    this.notificationService
      .getNotifications({
        is_read: isRead,
        page: this.page(),
        page_size: this.pageSize,
      })
      .subscribe({
        next: (response) => {
          this.notifications.set(response.notifications);
          this.total.set(response.total);
          this.page.set(response.page);
          this.loading.set(false);
        },
        error: (error: unknown) => {
          this.errorMessage.set(
            this.getErrorMessage(
              error,
              'Unable to load notifications.',
            ),
          );
          this.loading.set(false);
        },
      });
  }

  // Retrieve the authenticated user's unread count.
  loadUnreadCount(): void {
    this.notificationService.getUnreadCount().subscribe({
      next: (response) => {
        this.unreadCount.set(response.unread_count);
      },
      error: () => {
        // The notification list remains usable if this count fails.
      },
    });
  }

  // Change notification filter and reset pagination.
  setFilter(nextFilter: NotificationFilter): void {
    if (this.filter() === nextFilter) {
      return;
    }

    this.filter.set(nextFilter);
    this.page.set(1);
    this.loadNotifications();
  }

  // Mark one notification as read.
  markAsRead(notification: Notification): void {
    if (notification.is_read || this.markingId()) {
      return;
    }

    this.markingId.set(notification.id);
    this.errorMessage.set('');
    this.successMessage.set('');

    this.notificationService.markAsRead(notification.id).subscribe({
      next: () => {
        this.notifications.update((items) =>
          items.map((item) =>
            item.id === notification.id
              ? { ...item, is_read: true }
              : item,
          ),
        );

        this.unreadCount.update((count) =>
          Math.max(0, count - 1),
        );

        this.markingId.set(null);
        this.successMessage.set('Notification marked as read.');

        // Remove the item from the unread-only list.
        if (this.filter() === 'unread') {
          this.loadNotifications();
        }
      },
      error: (error: unknown) => {
        this.markingId.set(null);
        this.errorMessage.set(
          this.getErrorMessage(
            error,
            'Unable to mark notification as read.',
          ),
        );
      },
    });
  }

  // Mark every unread notification as read.
  markAllAsRead(): void {
    if (this.unreadCount() === 0 || this.markingAll()) {
      return;
    }

    this.markingAll.set(true);
    this.errorMessage.set('');
    this.successMessage.set('');

    this.notificationService.markAllAsRead().subscribe({
      next: () => {
        this.notifications.update((items) =>
          items.map((item) => ({ ...item, is_read: true })),
        );

        this.unreadCount.set(0);
        this.markingAll.set(false);
        this.successMessage.set('All notifications marked as read.');

        if (this.filter() === 'unread') {
          this.page.set(1);
          this.loadNotifications();
        }
      },
      error: (error: unknown) => {
        this.markingAll.set(false);
        this.errorMessage.set(
          this.getErrorMessage(
            error,
            'Unable to mark all notifications as read.',
          ),
        );
      },
    });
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
    this.loadNotifications();
  }

  // Refresh the current notification view.
  refresh(): void {
    this.loadUnreadCount();
    this.loadNotifications();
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
