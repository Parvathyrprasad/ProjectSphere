import { expect, test, type Page } from '@playwright/test';

type UserRole =
  | 'SUPER_ADMIN'
  | 'ORG_ADMIN'
  | 'PROJECT_MANAGER'
  | 'TEAM_MEMBER';

const API_URL = 'http://localhost:8080/api/v1';
const TOKEN_KEY = 'projectsphere_access_token';

function makeUser(role: UserRole) {
  return {
    id: 'e2e-user-001',
    email: 'e2e@example.test',
    full_name: 'E2E Test User',
    role,
    tenant_id: role === 'SUPER_ADMIN' ? '' : 'e2e-tenant-001',
    is_active: true,
  };
}

async function setupApiMocks(
  page: Page,
  role: UserRole = 'ORG_ADMIN',
  rejectLogin = false,
) {
  const user = makeUser(role);

  await page.route(`${API_URL}/**`, async (route) => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname;
    const method = request.method();

    // Login endpoint
    if (path === '/api/v1/auth/login' && method === 'POST') {
      if (rejectLogin) {
        await route.fulfill({
          status: 401,
          contentType: 'application/json',
          body: JSON.stringify({
            error: {
              code: 'INVALID_CREDENTIALS',
              message: 'Invalid email or password.',
            },
          }),
        });
        return;
      }

      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          token: 'e2e-mock-token',
          token_type: 'Bearer',
          expires_in: 3600,
          user,
        }),
      });
      return;
    }

    // Restore an authenticated browser session
    if (path === '/api/v1/auth/me' && method === 'GET') {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({ user }),
      });
      return;
    }

    // Tenant dashboard
    if (path === '/api/v1/dashboard' && method === 'GET') {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          dashboard: {
            total_users: 5,
            active_users: 4,
            total_projects: 3,
            active_projects: 2,
            total_tasks: 8,
            todo_tasks: 2,
            in_progress_tasks: 2,
            review_tasks: 1,
            done_tasks: 3,
            overdue_tasks: 1,
          },
        }),
      });
      return;
    }

    // Super Admin dashboard
    if (path === '/api/v1/admin/dashboard' && method === 'GET') {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          dashboard: {
            total_tenants: 10,
            active_tenants: 8,
            inactive_tenants: 2,
            total_users: 50,
            active_users: 45,
            inactive_users: 5,
            total_projects: 25,
            total_tasks: 100,
          },
        }),
      });
      return;
    }

    // Unexpected API requests must not reach the real backend.
    await route.fulfill({
      status: 404,
      contentType: 'application/json',
      body: JSON.stringify({
        error: {
          code: 'E2E_UNMOCKED_ENDPOINT',
          message: `No E2E mock configured for ${method} ${path}`,
        },
      }),
    });
  });
}

async function loginAs(page: Page, role: UserRole) {
  await setupApiMocks(page, role);
  await page.goto('/login');

  await page.getByLabel('Work email').fill('e2e@example.test');
  await page.getByLabel('Password').fill('E2E-test-password');

  await page
    .getByRole('button', { name: /sign in to projectsphere/i })
    .click();
}

test.describe('ProjectSphere authentication E2E', () => {
  test('redirects unauthenticated users away from protected admin routes', async ({
    page,
  }) => {
    await page.goto('/admin');

    await expect(page).toHaveURL(/\/login$/);

    await expect(
      page.getByRole('heading', { name: 'Welcome back' }),
    ).toBeVisible();
  });

  test('shows required-field validation errors', async ({ page }) => {
    await page.goto('/login');

    const email = page.getByLabel('Work email');
    const password = page.getByLabel('Password');

    await email.focus();
    await email.blur();

    await expect(
      page.getByText('Email address is required.'),
    ).toBeVisible();

    await password.focus();
    await password.blur();

    await expect(
      page.getByText('Password is required.'),
    ).toBeVisible();

    await expect(
      page.getByRole('button', { name: /sign in to projectsphere/i }),
    ).toBeDisabled();
  });

  test('rejects an invalid email address', async ({ page }) => {
    await page.goto('/login');

    await page.getByLabel('Work email').fill('not-an-email');
    await page.getByLabel('Work email').blur();

    await expect(
      page.getByText('Enter a valid email address.'),
    ).toBeVisible();

    await page.getByLabel('Password').fill('some-password');

    await expect(
      page.getByRole('button', { name: /sign in to projectsphere/i }),
    ).toBeDisabled();
  });

  test('shows an error when the login API rejects credentials', async ({
    page,
  }) => {
    await setupApiMocks(page, 'ORG_ADMIN', true);
    await page.goto('/login');

    await page.getByLabel('Work email').fill('wrong@example.test');
    await page.getByLabel('Password').fill('wrong-password');

    await page
      .getByRole('button', { name: /sign in to projectsphere/i })
      .click();

    await expect(page.getByRole('alert')).toContainText(
      'Invalid email or password.',
    );

    await expect(page).toHaveURL(/\/login$/);
  });

  test('logs in an Organization Admin and loads the tenant dashboard', async ({
    page,
  }) => {
    await loginAs(page, 'ORG_ADMIN');

    await expect(page).toHaveURL(/\/app\/dashboard$/);

    await expect(
      page.getByRole('heading', { name: 'Workspace Dashboard' }),
    ).toBeVisible();

    await expect(page.getByText('Total Users', { exact: true })).toBeVisible();
    await expect(page.getByText('Total Projects')).toBeVisible();

    const token = await page.evaluate(
      (key) => sessionStorage.getItem(key),
      TOKEN_KEY,
    );

    expect(token).toBe('e2e-mock-token');
  });

  test('logs in a Super Admin and loads the platform dashboard', async ({
    page,
  }) => {
    await loginAs(page, 'SUPER_ADMIN');

    await expect(page).toHaveURL(/\/admin$/);

    await expect(
      page.getByRole('heading', { name: 'Super Admin Dashboard' }),
    ).toBeVisible();

    await expect(
      page.getByText('Total Organizations', { exact: true }),
    ).toBeVisible();

    await expect(
      page.getByText('Total Users', { exact: true }),
    ).toBeVisible();
  });

  test('allows a Team Member to access the tenant dashboard but blocks admin-only user management', async ({
    page,
  }) => {
    await loginAs(page, 'TEAM_MEMBER');

    // Team Members are allowed to access the tenant dashboard.
    await expect(page).toHaveURL(/\/app\/dashboard$/);

    await expect(
      page.getByRole('heading', { name: 'My Task Dashboard' }),
    ).toBeVisible();

    // Admin-only user management must not appear in navigation.
    await expect(
      page.getByRole('link', { name: 'Users' }),
    ).toHaveCount(0);

    // Direct navigation to user management must also be blocked.
    await page.goto('/app/users');

    await expect(page).toHaveURL(/\/app\/dashboard$/);
  });

  test('signs out and clears the browser session token', async ({ page }) => {
    await loginAs(page, 'ORG_ADMIN');

    await expect(page).toHaveURL(/\/app\/dashboard$/);

    await page.getByRole('button', { name: 'Sign out' }).click();

    await expect(page).toHaveURL(/\/login$/);

    const token = await page.evaluate(
      (key) => sessionStorage.getItem(key),
      TOKEN_KEY,
    );

    expect(token).toBeNull();
  });
});