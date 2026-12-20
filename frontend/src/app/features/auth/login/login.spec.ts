import { TestBed } from '@angular/core/testing';
import { Router } from '@angular/router';
import { of, throwError } from 'rxjs';

import { AuthService } from '../../../core/services/auth.service';
import { LoginComponent } from './login';

describe('LoginComponent', () => {
  let authServiceMock: { login: ReturnType<typeof vi.fn> };
  let routerMock: { navigateByUrl: ReturnType<typeof vi.fn> };

  beforeEach(async () => {
    authServiceMock = {
      login: vi.fn(),
    };

    routerMock = {
      navigateByUrl: vi.fn(),
    };

    await TestBed.configureTestingModule({
      imports: [LoginComponent],
      providers: [
        { provide: AuthService, useValue: authServiceMock },
        { provide: Router, useValue: routerMock },
      ],
    }).compileComponents();
  });

  it('should create the component', () => {
    const fixture = TestBed.createComponent(LoginComponent);
    expect(fixture.componentInstance).toBeTruthy();
  });

  it('should start with an invalid form', () => {
    const fixture = TestBed.createComponent(LoginComponent);
    expect(fixture.componentInstance.form.invalid).toBe(true);
  });

  it('should reject an empty email and password', () => {
    const fixture = TestBed.createComponent(LoginComponent);
    const form = fixture.componentInstance.form;

    expect(form.controls.email.hasError('required')).toBe(true);
    expect(form.controls.password.hasError('required')).toBe(true);
  });

  it('should reject an invalid email format', () => {
    const fixture = TestBed.createComponent(LoginComponent);
    const email = fixture.componentInstance.form.controls.email;

    email.setValue('not-an-email');

    expect(email.hasError('email')).toBe(true);
  });

  it('should accept valid email and password values', () => {
    const fixture = TestBed.createComponent(LoginComponent);
    const form = fixture.componentInstance.form;

    form.setValue({
      email: 'user@example.com',
      password: 'secret123',
    });

    expect(form.valid).toBe(true);
  });

  it('should mark controls as touched and not call login for invalid form', () => {
    const fixture = TestBed.createComponent(LoginComponent);
    const component = fixture.componentInstance;

    component.onSubmit();

    expect(component.form.controls.email.touched).toBe(true);
    expect(component.form.controls.password.touched).toBe(true);
    expect(authServiceMock.login).not.toHaveBeenCalled();
  });

  it('should log in a Super Admin and navigate to /admin', () => {
    authServiceMock.login.mockReturnValue(
      of({ user: { role: 'SUPER_ADMIN' } }),
    );

    const fixture = TestBed.createComponent(LoginComponent);
    const component = fixture.componentInstance;

    component.form.setValue({
      email: 'super@projectsphere.local',
      password: 'Admin@123',
    });

    component.onSubmit();

    expect(authServiceMock.login).toHaveBeenCalledWith({
      email: 'super@projectsphere.local',
      password: 'Admin@123',
    });
    expect(routerMock.navigateByUrl).toHaveBeenCalledWith('/admin');
  });

  it('should navigate tenant users to /app/dashboard', () => {
    authServiceMock.login.mockReturnValue(
      of({ user: { role: 'ORG_ADMIN' } }),
    );

    const fixture = TestBed.createComponent(LoginComponent);
    const component = fixture.componentInstance;

    component.form.setValue({
      email: 'admin@acme.local',
      password: 'Password@123',
    });

    component.onSubmit();

    expect(routerMock.navigateByUrl).toHaveBeenCalledWith('/app/dashboard');
  });

  it('should display the API error message when login fails', () => {
    authServiceMock.login.mockReturnValue(
      throwError(() => ({ apiMessage: 'Invalid credentials' })),
    );

    const fixture = TestBed.createComponent(LoginComponent);
    const component = fixture.componentInstance;

    component.form.setValue({
      email: 'user@example.com',
      password: 'wrong-password',
    });

    component.onSubmit();

    expect(component.errorMessage()).toBe('Invalid credentials');
  });
});
