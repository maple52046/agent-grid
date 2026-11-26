import { expect, test } from '@playwright/test';
import { user } from './server';

test('signs in, shows agents online, and gets a reply to a test message', async ({
  page,
}, testInfo) => {
  await page.goto('/');
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible();
  await page.getByLabel('Username').fill(user.username);
  await page.getByLabel('Password').fill(user.password);
  await page.getByRole('button', { name: 'Sign in' }).click();

  const shout = page.getByRole('link', { name: 'alice/shout' });
  await expect(shout).toBeVisible();
  await expect(page.getByText('Online', { exact: true }).first()).toBeVisible();
  await page.screenshot({
    path: testInfo.outputPath('agents.png'),
    fullPage: true,
  });

  await shout.click();
  await page.getByLabel('Message').fill('hello from playwright');
  await page.getByRole('button', { name: 'Send' }).click();
  await expect(page.getByLabel('Reply')).toHaveText('HELLO FROM PLAYWRIGHT');
  await page.screenshot({
    path: testInfo.outputPath('test-message.png'),
    fullPage: true,
  });
});

test('lists channels with their members', async ({ page }, testInfo) => {
  await page.goto('/channels');
  await page.getByLabel('Username').fill(user.username);
  await page.getByLabel('Password').fill(user.password);
  await page.getByRole('button', { name: 'Sign in' }).click();
  await expect(page.getByRole('link', { name: 'general' })).toBeVisible();
  await page.screenshot({
    path: testInfo.outputPath('channels.png'),
    fullPage: true,
  });
});
