import { Component, EventEmitter, Input, Output } from '@angular/core';

@Component({
  selector: 'app-confirm-dialog',
  standalone: true,
  imports: [],
  templateUrl: './confirm-dialog.html',
  styleUrl: './confirm-dialog.scss',
})
export class ConfirmDialogComponent {
  @Input() title = 'Confirm action';

  @Input() message = 'Are you sure you want to continue?';

  @Input() confirmText = 'Confirm';

  @Input() cancelText = 'Cancel';

  @Input() destructive = false;

  @Input() busy = false;

  @Output() confirmed = new EventEmitter<void>();

  @Output() cancelled = new EventEmitter<void>();

  onConfirm(): void {
    if (this.busy) {
      return;
    }

    this.confirmed.emit();
  }

  onCancel(): void {
    if (this.busy) {
      return;
    }

    this.cancelled.emit();
  }
}