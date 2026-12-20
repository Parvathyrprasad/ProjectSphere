import { Component, EventEmitter, Input, Output } from '@angular/core';

export type ToastType = 'success' | 'error' | 'info';

@Component({
  selector: 'app-toast-notification',
  standalone: true,
  imports: [],
  templateUrl: './toast-notification.html',
  styleUrl: './toast-notification.scss',
})
export class ToastNotificationComponent {
  @Input() message = '';
  @Input() type: ToastType = 'info';

  @Output() dismissed = new EventEmitter<void>();

  get icon(): string {
    switch (this.type) {
      case 'success':
        return '✓';
      case 'error':
        return '!';
      default:
        return 'i';
    }
  }

  get title(): string {
    switch (this.type) {
      case 'success':
        return 'Success';
      case 'error':
        return 'Error';
      default:
        return 'Information';
    }
  }

  dismiss(): void {
    this.dismissed.emit();
  }
}