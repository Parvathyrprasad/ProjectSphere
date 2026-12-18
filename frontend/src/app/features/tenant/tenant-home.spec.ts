import { TestBed } from '@angular/core/testing';
import { TenantHomeComponent } from './tenant-home';

describe('TenantHomeComponent', () => {
  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [TenantHomeComponent],
    }).compileComponents();
  });

  it('should create', () => {
    const fixture = TestBed.createComponent(TenantHomeComponent);
    expect(fixture.componentInstance).toBeTruthy();
  });
});