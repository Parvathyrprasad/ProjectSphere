import { Component, Input } from '@angular/core';

@Component({
  selector: 'app-loading-skeleton',
  standalone: true,
  imports: [],
  templateUrl: './loading-skeleton.html',
  styleUrl: './loading-skeleton.scss',
})
export class LoadingSkeletonComponent {
  @Input() rows = 4;

  get skeletonRows(): number[] {
    const count = Math.max(1, Math.min(20, Math.floor(this.rows)));
    return Array.from({ length: count }, (_, index) => index);
  }
}