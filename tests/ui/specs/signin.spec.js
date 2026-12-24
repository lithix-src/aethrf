const { test, expect, open, ready } = require('../fixture');

test('the link signs in and leaves no credential in the address', async ({ page, station, traffic }) => {
  await open(page, station);
  expect(page.url()).toBe(`${station.url}/#/station`);
  expect(traffic.requests.some((r) => r.url.includes(station.token))).toBe(false);
  await page.reload();
  await ready(page, 'station');
});

test('nothing is shown without a login, and a wrong one is refused', async ({ page, station, traffic }) => {
  await page.goto(station.url);
  await expect(page.getByRole('heading', { name: 'Sign in to this station' })).toBeVisible();
  await expect(page.locator('body')).not.toContainText('test-station');
  await page.getByLabel('Login secret').fill('rfc_wrong');
  await page.getByRole('button', { name: 'Sign in' }).click();
  await expect(page.getByRole('alert')).toContainText('not accept');
  await page.getByLabel('Login secret').fill(station.token);
  await page.getByRole('button', { name: 'Sign in' }).click();
  await ready(page, 'station');
});

test('a revoked login ends at the sign-in page', async ({ page, station, traffic }) => {
  const viewer = await station.call('POST', '/v1/admin/clients', { name: 'viewer', kind: 'standalone', level: 'read' });
  await page.goto(`${station.url}/#sign-in=${viewer.secret}`);
  await ready(page, 'station');
  // A reader sees everything it may, and is told what it may not do.
  await page.goto(`${station.url}/#/plan`);
  await ready(page, 'plan');
  await expect(page.getByRole('button', { name: 'Start scan' })).toBeDisabled();
  await expect(page.locator('main')).toContainText('This login cannot request scans');
  await expect(page.getByRole('button', { name: 'Emergency stop' })).toHaveCount(0);
  await station.call('POST', `/v1/admin/clients/${viewer.id}/revoke`);
  await expect(page.getByRole('heading', { name: 'Sign in to this station' })).toBeVisible();
});
