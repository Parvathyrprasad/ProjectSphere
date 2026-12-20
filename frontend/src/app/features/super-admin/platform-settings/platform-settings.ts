import { Component, inject, OnInit, signal } from '@angular/core';
import { DatePipe } from '@angular/common';
import { HttpErrorResponse } from '@angular/common/http';
import {
  FormBuilder,
  ReactiveFormsModule,
  Validators,
} from '@angular/forms';

import { PlatformSettingsService } from '../../../core/services/platform-settings.service';
import { PlatformSettings } from '../../../core/models/platform-settings.model';

@Component({
  selector: 'app-platform-settings',
  standalone: true,
  imports: [ReactiveFormsModule, DatePipe],
  templateUrl: './platform-settings.html',
  styleUrl: './platform-settings.scss',
})
export class PlatformSettingsComponent implements OnInit {
  private readonly formBuilder = inject(FormBuilder);
  private readonly settingsService = inject(PlatformSettingsService);

  readonly settings = signal<PlatformSettings | null>(null);
  readonly loading = signal(true);
  readonly saving = signal(false);

  readonly errorMessage = signal<string | null>(null);
  readonly successMessage = signal<string | null>(null);

  readonly form = this.formBuilder.nonNullable.group({
    platform_name: [
      '',
      [Validators.required, Validators.maxLength(120)],
    ],
    support_email: [
      '',
      [Validators.email, Validators.maxLength(255)],
    ],
    default_timezone: [
      'Asia/Kolkata',
      [Validators.required],
    ],
    maintenance_mode: [false],
    allow_new_organizations: [true],
  });

  ngOnInit(): void {
    this.loadSettings();
  }

  loadSettings(): void {
    this.loading.set(true);
    this.errorMessage.set(null);
    this.successMessage.set(null);

    this.settingsService.getSettings().subscribe({
      next: (response) => {
        this.settings.set(response.settings);

        this.form.patchValue({
          platform_name: response.settings.platform_name,
          support_email: response.settings.support_email,
          default_timezone: response.settings.default_timezone,
          maintenance_mode: response.settings.maintenance_mode,
          allow_new_organizations:
            response.settings.allow_new_organizations,
        });

        this.form.markAsPristine();
        this.loading.set(false);
      },

      error: (error: unknown) => {
        this.errorMessage.set(this.getErrorMessage(error));
        this.loading.set(false);
      },
    });
  }

  saveSettings(): void {
    this.errorMessage.set(null);
    this.successMessage.set(null);

    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }

    if (this.saving()) {
      return;
    }

    this.saving.set(true);

    const request = this.form.getRawValue();

    this.settingsService.updateSettings(request).subscribe({
      next: (response) => {
        this.settings.set(response.settings);

        this.form.patchValue({
          platform_name: response.settings.platform_name,
          support_email: response.settings.support_email,
          default_timezone: response.settings.default_timezone,
          maintenance_mode: response.settings.maintenance_mode,
          allow_new_organizations:
            response.settings.allow_new_organizations,
        });

        this.form.markAsPristine();
        this.successMessage.set(response.message);
        this.saving.set(false);
      },

      error: (error: unknown) => {
        this.errorMessage.set(this.getErrorMessage(error));
        this.saving.set(false);
      },
    });
  }

  private getErrorMessage(error: unknown): string {
    if (error instanceof HttpErrorResponse) {
      const apiMessage = error.error?.error?.message;

      if (typeof apiMessage === 'string') {
        return apiMessage;
      }

      if (error.status === 0) {
        return 'Cannot connect to the backend. Check that the Go server is running.';
      }

      if (error.status === 401) {
        return 'Your session has expired. Please sign in again.';
      }

      if (error.status === 403) {
        return 'You do not have permission to manage platform settings.';
      }
    }

    return 'Something went wrong while processing platform settings.';
  }
}