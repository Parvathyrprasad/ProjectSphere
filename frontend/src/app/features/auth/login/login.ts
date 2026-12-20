
import { Component, inject, signal } from '@angular/core';
import { ReactiveFormsModule, FormBuilder, Validators } from '@angular/forms';
import { Router } from '@angular/router';

import { AuthService } from '../../../core/services/auth.service';

@Component({
  selector: 'app-login',
  standalone: true,
  imports: [ReactiveFormsModule],
  templateUrl: './login.html',
  styleUrl: './login.scss',
})
export class LoginComponent {
  private readonly fb = inject(FormBuilder);
  private readonly router = inject(Router);

  readonly auth = inject(AuthService);
  readonly errorMessage = signal<string | null>(null);

  readonly form = this.fb.nonNullable.group({
    email: ['', [Validators.required, Validators.email]],
    password: ['', [Validators.required]],
  });

  onSubmit(): void {
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }

    this.errorMessage.set(null);

    this.auth.login(this.form.getRawValue()).subscribe({
      next: (response) => {
        const destination =
          response.user.role === 'SUPER_ADMIN'
            ? '/admin'
            : '/app/dashboard';

        void this.router.navigateByUrl(destination);
      },

      error: (error: unknown) => {
        const apiMessage =
          typeof error === 'object' &&
          error !== null &&
          'apiMessage' in error &&
          typeof error.apiMessage === 'string'
            ? error.apiMessage
            : 'Unable to sign in. Please try again.';

        this.errorMessage.set(apiMessage);
      },
    });
  }
}
