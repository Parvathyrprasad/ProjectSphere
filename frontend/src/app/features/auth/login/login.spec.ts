import { TestBed } from '@angular/core/testing';
import { ReactiveFormsModule } from '@angular/forms';
import { LoginComponent } from './login';

describe('LoginComponent', () => {
  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [LoginComponent, ReactiveFormsModule],
    }).compileComponents();
  });

  it('should create', () => {
    const fixture = TestBed.createComponent(LoginComponent);
    expect(fixture.componentInstance).toBeTruthy();
  });

  it('form should be invalid initially', () => {
    const fixture = TestBed.createComponent(LoginComponent);
    const comp = fixture.componentInstance;
    expect(comp.form.valid).toBeFalsy();
  });

  it('email required + email format + password required', () => {
    const fixture = TestBed.createComponent(LoginComponent);
    const comp = fixture.componentInstance;

    comp.form.controls['email'].setValue('');
    comp.form.controls['password'].setValue('');
    expect(comp.form.controls['email'].hasError('required')).toBeTruthy();
    expect(comp.form.controls['password'].hasError('required')).toBeTruthy();

    comp.form.controls['email'].setValue('not-an-email');
    expect(comp.form.controls['email'].hasError('email')).toBeTruthy();

    comp.form.controls['email'].setValue('user@example.com');
    comp.form.controls['password'].setValue('secret123');
    expect(comp.form.valid).toBeTruthy();
  });
});