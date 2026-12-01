import {
  type APIRequestContext,
  expect,
  type Page,
  request,
  test,
} from '@playwright/test';
import { admin, baseUrl } from './server';

// Each viewport project runs these tests against the same server, so the
// accounts they create carry the project's initial to stay unique.
function suffix(projectName: string): string {
  return projectName.charAt(0);
}

async function adminApi(): Promise<APIRequestContext> {
  const api = await request.newContext({ baseURL: baseUrl });
  const res = await api.post('/api/v1/auth/login', { data: admin });
  expect(res.ok()).toBe(true);
  return api;
}

async function signIn(page: Page, username: string, password: string) {
  await page.goto('/login');
  await page.getByLabel('Username').fill(username);
  await page.getByLabel('Password').fill(password);
  await page.getByRole('button', { name: 'Sign in' }).click();
  await expect(page).not.toHaveURL(/\/login/);
}

function agentsHeading(page: Page) {
  return page.getByRole('heading', { name: 'Agents', exact: true });
}

test('an admin opens sign-up and a visitor creates an account', async ({
  page,
}, testInfo) => {
  const api = await adminApi();
  // Start from the deployment default (off), whatever an earlier run left.
  expect((await api.delete('/api/v1/settings/signup')).ok()).toBe(true);

  await page.goto('/signup');
  await expect(page.getByText(/Self sign-up is turned off/)).toBeVisible();

  await signIn(page, admin.username, admin.password);
  await page.goto('/users');
  await expect(
    page.getByText('Following the deployment default (off).'),
  ).toBeVisible();
  await page.getByText('Allow self sign-up').click();
  await expect(page.getByText(/Turned on by root/)).toBeVisible();
  await page.screenshot({
    path: testInfo.outputPath('signup-setting.png'),
    fullPage: true,
  });

  await page.context().clearCookies();
  await page.goto('/login');
  await page.getByRole('link', { name: 'Create an account' }).click();
  // Both forms have a Username field; wait for the sign-up form to replace
  // the sign-in form before typing.
  await expect(
    page.getByRole('heading', { name: 'Create an account' }),
  ).toBeVisible();
  const username = `Carol${suffix(testInfo.project.name)}`;
  await page.getByLabel('Username').fill(username);
  await expect(page.getByText(/cannot be changed later/)).toBeVisible();
  await expect(
    page.getByText(`${username.toLowerCase()}/agent`, { exact: true }),
  ).toBeVisible();
  await page.getByLabel('Password', { exact: true }).fill('carol-pw1');
  await page.getByLabel('Confirm password').fill('carol-pw1');
  await page.screenshot({
    path: testInfo.outputPath('signup-form.png'),
    fullPage: true,
  });
  await page.getByRole('button', { name: 'Create account' }).click();

  await expect(agentsHeading(page)).toBeVisible();
  const me = await page.request.get('/api/v1/auth/me');
  expect(
    ((await me.json()) as { user: { username: string } }).user.username,
  ).toBe(username.toLowerCase());

  expect((await api.delete('/api/v1/settings/signup')).ok()).toBe(true);
  await api.dispose();
});

test('a user an admin created may decline to change the password', async ({
  page,
}, testInfo) => {
  const api = await adminApi();
  const username = `dave${suffix(testInfo.project.name)}`;
  const password = 'from-admin1';
  const created = await api.post('/api/v1/users', {
    data: { username, password },
  });
  expect(created.ok()).toBe(true);
  await api.dispose();

  await signIn(page, username, password);
  const dialog = page.getByRole('dialog', { name: 'Change your password?' });
  await expect(dialog).toBeVisible();
  // Let the dialog finish fading in so the screenshot shows it settled.
  await page.evaluate(() =>
    Promise.all(document.getAnimations().map((a) => a.finished)),
  );
  await page.screenshot({
    path: testInfo.outputPath('password-suggestion.png'),
    fullPage: true,
  });
  await dialog.getByRole('button', { name: 'Not now' }).click();
  await expect(dialog).toBeHidden();

  // The suggestion was declined for good: the next sign-in goes straight in.
  await page.context().clearCookies();
  await signIn(page, username, password);
  await expect(agentsHeading(page)).toBeVisible();
  await expect(dialog).toBeHidden();
});
