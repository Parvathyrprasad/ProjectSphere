import { Component, Input } from '@angular/core';
import { TaskStatus } from '../../../core/models/task.model';

@Component({
  selector: 'app-status-badge',
  standalone: true,
  imports: [],
  templateUrl: './status-badge.html',
  styleUrl: './status-badge.scss',
})
export class StatusBadgeComponent {
  @Input() status: TaskStatus = 'TODO';

  get statusLabel(): string {
    return this.status.replace(/_/g, ' ');
  }
}