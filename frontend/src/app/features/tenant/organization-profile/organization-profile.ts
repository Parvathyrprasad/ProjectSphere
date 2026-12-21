
import { CommonModule } from '@angular/common';
import { Component, OnInit, inject, signal } from '@angular/core';
import {
  FormBuilder,
  ReactiveFormsModule,
  Validators,
} from '@angular/forms';
import { finalize } from 'rxjs';

import { Tenant } from '../../../core/models/tenant.model';
import { TenantService } from '../../../core/services/tenant.service';

@Component({
  selector: 'app-organization-profile',
  standalone: true,
  imports: [CommonModule, ReactiveFormsModule],
  templateUrl: './organization-profile.html',
  styleUrl: './organization-profile.scss',
})
export class OrganizationProfileComponent implements OnInit {
  private readonly formBuilder = inject(FormBuilder);
  private readonly tenantService = inject(TenantService);

  readonly organization = signal<Tenant | null>(null);
  readonly loading = signal(true);
  readonly saving = signal(false);
  readonly errorMessage = signal('');
  readonly successMessage = signal('');

  readonly profileForm = this.formBuilder.nonNullable.group({
    name: ['', Validators.required],
    contact_email: ['', [Validators.required, Validators.email]],
  });

  ngOnInit(): void {
    this.loadProfile();
  }

  loadProfile(): void {
    this.loading.set(true);
    this.errorMessage.set('');

    this.tenantService
      .getMyOrganizationProfile()
      .pipe(finalize(() => this.loading.set(false)))
      .subscribe({
        next: (response) => {
          this.organization.set(response.tenant);

          this.profileForm.patchValue({
            name: response.tenant.name,
            contact_email: response.tenant.contact_email,
          });

          this.profileForm.markAsPristine();
        },
        error: () => {
          this.errorMessage.set(
            'Unable to load the organization profile. Please try again.',
          );
        },
      });
  }

  saveProfile(): void {
    if (this.profileForm.invalid || this.saving()) {
      this.profileForm.markAllAsTouched();
      return;
    }

    const request = {
      name: this.profileForm.controls.name.value.trim(),
      contact_email:
        this.profileForm.controls.contact_email.value.trim(),
    };

    if (!request.name || !request.contact_email) {
      this.profileForm.markAllAsTouched();
      return;
    }

    this.saving.set(true);
    this.errorMessage.set('');
    this.successMessage.set('');

    this.tenantService
      .updateMyOrganizationProfile(request)
      .pipe(finalize(() => this.saving.set(false)))
      .subscribe({
        next: (response) => {
          this.organization.set(response.tenant);

          this.profileForm.patchValue({
            name: response.tenant.name,
            contact_email: response.tenant.contact_email,
          });

          this.profileForm.markAsPristine();
          this.successMessage.set(response.message);
        },
        error: (error) => {
          this.errorMessage.set(
            error?.error?.message ??
              'Unable to update the organization profile. Please try again.',
          );
        },
      });
  }

  resetForm(): void {
    const currentOrganization = this.organization();

    if (!currentOrganization) {
      return;
    }

    this.profileForm.patchValue({
      name: currentOrganization.name,
      contact_email: currentOrganization.contact_email,
    });

    this.profileForm.markAsPristine();
    this.errorMessage.set('');
    this.successMessage.set('');
  }
}
