import { test, expect } from '@playwright/test';
import AxeBuilder from '@axe-core/playwright';
import { randomBytes } from 'node:crypto';
import fs from 'node:fs/promises';
import { networkInterfaces } from 'node:os';
import { createServer } from 'node:net';

const testPassword = 'GoWatch-E2E-Only-Password-2026!';

test.setTimeout(90_000);

test('create, run, pause, filter and remove a real local monitor', async ({ page }) => {
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  const fixtureAddress = Object.values(networkInterfaces()).flat().find(item => item && item.family === 'IPv4' && !item.internal && !item.address.startsWith('169.254.'))?.address;
  test.skip(!fixtureAddress, 'No local IPv4 interface for isolated fixture');
  const fixture = createServer(socket => socket.end());
  await new Promise(resolve => fixture.listen(0, fixtureAddress, resolve));
  const fixturePort = fixture.address().port;

  await page.goto('/login');
  const specResponse = await page.request.get('/openapi.yaml');
  expect(specResponse.status()).toBe(200);
  expect(await specResponse.text()).toContain('openapi: 3.1.0');
  const setupRequired = await page.request.get('/api/v1/auth/status').then(response => response.json()).then(status => status.setup_required);
  await expect(page.getByRole('heading', { name: setupRequired ? 'Set up administrator' : 'Sign in' })).toBeVisible();
  await page.getByLabel('Username').fill('e2e-operator');
  await page.getByLabel('Password', { exact: true }).fill(testPassword);
  if (setupRequired) {
    await page.getByLabel('Confirm password').fill(testPassword);
    await page.getByRole('button', { name: 'Create administrator' }).click();
  } else {
    await page.getByRole('button', { name: 'Sign in' }).click();
  }
  await expect(page.getByRole('heading', { name: 'Know when it breaks.' })).toBeVisible();
  const accessibility = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa']).analyze();
  expect(accessibility.violations, JSON.stringify(accessibility.violations.map(v => ({ id: v.id, impact: v.impact, nodes: v.nodes.map(n => n.target) })), null, 2)).toEqual([]);
  const monitorName = `Local docs ${Date.now()}`;
  await page.getByRole('button', { name: 'Add monitor' }).click();
  await page.getByLabel('Display name').fill(monitorName);
  await page.getByLabel('Target URL or host:port').fill(`${fixtureAddress}:${fixturePort}`);
  await page.getByLabel('Monitor type').selectOption('tcp');
  await page.getByRole('button', { name: 'Create monitor' }).click();
  const row = page.getByRole('row').filter({ hasText: monitorName });
  await expect(row).toBeVisible();
  const csrf = (await page.context().cookies()).find(cookie => cookie.name === 'gowatch_csrf')?.value;
  const headers = { 'X-CSRF-Token': csrf, Origin: 'http://127.0.0.1:8087' };
  const monitorResponse = await page.request.get('/api/v1/monitors');
  const monitor = (await monitorResponse.json()).find(item => item.name === monitorName);
  await expect(monitor).toBeTruthy();
  const beforeChecks = await (await page.request.get(`/api/v1/monitors/${monitor.id}/checks`)).json();
  await row.getByRole('button', { name: 'Check', exact: true }).click();
  await expect.poll(async () => (await page.request.get(`/api/v1/monitors/${monitor.id}/checks`)).json().then(rows => rows.length)).toBeGreaterThan(beforeChecks.length);
  await expect.poll(async () => (await page.request.get(`/api/v1/monitors/${monitor.id}/checks`)).json()).toEqual(expect.arrayContaining([expect.objectContaining({ ok: true })]));
  await page.getByRole('button', { name: 'Refresh', exact: true }).click();
  await expect(row.getByText('UP', { exact: true })).toBeVisible();
  await row.getByRole('button', { name: 'Edit' }).click();
  await expect(page.getByRole('heading', { name: 'Edit monitor' })).toBeVisible();
  await page.getByLabel('Interval (seconds)').fill('120');
  await page.getByRole('button', { name: 'Save changes' }).click();
  await expect(row.getByText('120s', { exact: true })).toBeVisible();
  await row.getByRole('button', { name: 'Pause' }).click();
  await expect(row.getByText('PAUSED', { exact: true })).toBeVisible();
  await page.getByRole('searchbox', { name: 'Search monitors' }).fill('not found');
  await expect(page.getByText('No monitors match your search.')).toBeVisible();
  await page.getByRole('searchbox', { name: 'Search monitors' }).fill('Local docs');
  page.once('dialog', dialog => dialog.accept());
  await row.getByRole('button', { name: 'Delete' }).click();
  await expect(page.getByText('No monitors yet. Add an endpoint to begin.')).toBeVisible();
  await page.getByRole('searchbox', { name: 'Search monitors' }).fill('');
  await page.getByRole('button', { name: 'Refresh', exact: true }).click();
  await expect(page.getByText('No monitors yet. Add an endpoint to begin.')).toBeVisible();
  const invalidLogin = await page.request.post('/api/v1/auth/login', { headers: { Origin: 'http://127.0.0.1:8087' }, data: { username: 'e2e-operator', password: 'wrong-test-password' } });
  expect(invalidLogin.status()).toBe(401);
  await page.getByRole('button', { name: 'Sign out' }).click();
  await expect(page).toHaveURL(/\/login$/);
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible();
  const loginAccessibility = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa']).analyze();
  expect(loginAccessibility.violations, JSON.stringify(loginAccessibility.violations.map(v => ({ id: v.id, impact: v.impact, nodes: v.nodes.map(n => n.target) })), null, 2)).toEqual([]);
  await page.getByLabel('Username').fill('e2e-operator');
  await page.getByLabel('Password', { exact: true }).fill('wrong-test-password');
  await page.getByRole('button', { name: 'Sign in' }).click();
  await expect(page.getByRole('alert')).toContainText('invalid credentials');
  await page.getByLabel('Password', { exact: true }).fill(testPassword);
  await page.getByRole('button', { name: 'Sign in' }).click();
  await expect(page).toHaveURL('/');
  await page.getByRole('button', { name: 'Sign out' }).click();
  await expect(page).toHaveURL(/\/login$/);
  expect((await page.request.get('/api/v1/monitors')).status()).toBe(401);
  await page.getByLabel('Username').fill('e2e-operator');
  await page.getByLabel('Password', { exact: true }).fill(testPassword);
  await page.getByRole('button', { name: 'Sign in' }).click();
  await expect(page).toHaveURL('/');
  await expect(page.getByText('No monitors yet. Add an endpoint to begin.')).toBeVisible();

  const closedFixture = createServer();
  await new Promise(resolve => closedFixture.listen(0, fixtureAddress, resolve));
  const closedPort = closedFixture.address().port;
  await new Promise((resolve, reject) => closedFixture.close(error => error ? reject(error) : resolve()));

  async function addTCPMonitor(name, port) {
    await page.getByRole('button', { name: 'Add monitor' }).click();
    await page.getByLabel('Display name').fill(name);
    await page.getByLabel('Target URL or host:port').fill(`${fixtureAddress}:${port}`);
    await page.getByLabel('Monitor type').selectOption('tcp');
    await page.getByRole('button', { name: 'Create monitor' }).click();
    return page.getByRole('row').filter({ hasText: name });
  }

  const healthyName = 'Demo · healthy TCP fixture';
  const healthyRow = await addTCPMonitor(healthyName, fixturePort);
  await healthyRow.getByRole('button', { name: 'Check', exact: true }).click();
  await expect.poll(async () => (await page.request.get('/api/v1/monitors')).json().then(rows => rows.find(item => item.name === healthyName)?.status)).toBe('UP');
  await page.getByRole('button', { name: 'Refresh', exact: true }).click();
  await expect(healthyRow.getByText('UP', { exact: true })).toBeVisible();

  const downName = 'Demo · unavailable TCP fixture';
  const downRow = await addTCPMonitor(downName, closedPort);
  await downRow.getByRole('button', { name: 'Check', exact: true }).click();
  await expect.poll(async () => (await page.request.get('/api/v1/monitors')).json().then(rows => rows.find(item => item.name === downName)?.status)).toBe('DOWN');
  await page.getByRole('button', { name: 'Refresh', exact: true }).click();
  await expect(downRow.getByText('DOWN', { exact: true })).toBeVisible();

  const pausedRow = await addTCPMonitor('Demo · paused TCP fixture', fixturePort);
  await pausedRow.getByRole('button', { name: 'Pause' }).click();
  await expect(pausedRow.getByText('PAUSED', { exact: true })).toBeVisible();
  await pausedRow.getByRole('button', { name: 'Resume' }).click();
  await expect(pausedRow.getByRole('button', { name: 'Pause' })).toBeVisible();
  await pausedRow.getByRole('button', { name: 'Pause' }).click();
  await expect(pausedRow.getByText('PAUSED', { exact: true })).toBeVisible();
  await page.getByRole('searchbox', { name: 'Search monitors' }).fill('');
  await page.setViewportSize({ width: 390, height: 844 });
  expect(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth)).toBeTruthy();
  const mobileAccessibility = await new AxeBuilder({ page }).withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa']).analyze();
  expect(mobileAccessibility.violations, JSON.stringify(mobileAccessibility.violations.map(v => ({ id: v.id, impact: v.impact, nodes: v.nodes.map(n => n.target) })), null, 2)).toEqual([]);
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.getByRole('searchbox', { name: 'Search monitors' }).focus();
  expect(await page.evaluate(() => document.activeElement?.id)).toBe('search');
  await page.getByRole('button', { name: 'Refresh', exact: true }).click();
  await expect(healthyRow.getByText('UP', { exact: true })).toBeVisible();
  await expect(downRow.getByText('DOWN', { exact: true })).toBeVisible();
  await expect(pausedRow.getByText('PAUSED', { exact: true })).toBeVisible();
  await expect(page.locator('#total')).toHaveText('3');
  await expect(page.locator('#up')).toHaveText('1');
  await expect(page.locator('#down')).toHaveText('1');
  await expect(page.locator('#pending')).toHaveText('1');
  await page.getByRole('searchbox', { name: 'Search monitors' }).fill('');

  expect(errors).toEqual([]);
  await fs.mkdir('docs/screenshots', { recursive: true });
  await page.locator('.table-scroll').evaluate(node => { node.style.maxHeight = 'none'; node.style.overflow = 'visible'; });
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.getByRole('searchbox', { name: 'Search monitors' }).fill('');
  await page.getByRole('button', { name: 'Refresh', exact: true }).click();
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.screenshot({ path: 'docs/screenshots/dashboard-dark.png', fullPage: true, mask: [page.locator('.target')], maskColor: '#475569' });
  await page.setViewportSize({ width: 390, height: 844 });
  await page.screenshot({ path: 'docs/screenshots/mobile-dashboard.png', fullPage: true, mask: [page.locator('.target')], maskColor: '#475569' });
  for (const name of [healthyName, downName, 'Demo · paused TCP fixture']) {
    const row = page.getByRole('row').filter({ hasText: name });
    page.once('dialog', dialog => dialog.accept());
    await row.getByRole('button', { name: 'Delete' }).click();
    await expect(row).toHaveCount(0);
  }
  await new Promise((resolve, reject) => fixture.close(error => error ? reject(error) : resolve()));
});
