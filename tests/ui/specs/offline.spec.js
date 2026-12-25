const { test, expect, open, go, ready, views } = require('../fixture');

// Acceptance criterion 4: everything works with no agent system and no network but this one.
test('every view works alone, from the station itself', async ({ page, context, station, traffic }) => {
  await context.route((url) => url.origin !== station.url, (route) => route.abort());
  await open(page, station);
  for (const view of views) await go(page, view);
  expect(traffic.requests.filter((r) => !r.url.startsWith(station.url))).toEqual([]);
  for (const word of ['Mycelis', 'Soma']) await expect(page.locator('nav')).not.toContainText(word);
});

test('a lost receiver is explained and recovered', async ({ page, station, traffic }) => {
  await open(page, station);
  await station.fail('usb_disconnected');
  await station.call('POST', '/v1/jobs', { profile_id: 'fm_baseline', start_within_seconds: 60 }, { key: 'fails-now' });
  await expect(page.getByTestId('authority')).toContainText('Receiver disconnected');
  await go(page, 'health');
  await expect(page.getByRole('heading', { name: 'Receiver disconnected' })).toBeVisible();
  const recover = page.getByTestId('recover');
  await expect(recover).toContainText('testonly');
  await expect(recover).toContainText('1. Reconnect the original receiver');
  await expect(recover).toContainText('2. Verify the receiver');
  // Scans are blocked, but the past stays readable.
  await page.goto(`${station.url}/#/plan`);
  await ready(page, 'plan');
  await expect(page.getByRole('button', { name: 'Start scan' })).toBeDisabled();
  await go(page, 'records');
  await expect(page.getByTestId('record').first()).toBeVisible();

  await station.heal();
  await go(page, 'health');
  await page.getByRole('button', { name: 'Check receiver' }).click();
  await expect(page.getByRole('heading', { name: 'Receiver working' })).toBeVisible({ timeout: 15_000 });
  await go(page, 'history');
  await expect(page.getByTestId('coverage').locator('[data-state="hardware_fault"]')).not.toHaveCount(0);
});

test('a station that stops answering is not shown as live', async ({ page, station, traffic }) => {
  await open(page, station);
  await station.stop();
  await expect(page.getByTestId('stale')).toContainText('does not answer');
  await expect(page.getByTestId('spectrum')).toBeVisible();
});

test.describe('with nothing recorded yet', () => {
  test.use({ flags: ['--empty'] });
  test('every view says so in words', async ({ page, station, traffic }) => {
    await open(page, station);
    for (const view of views) await go(page, view);
    await page.goto(`${station.url}/#/setup`);
    await ready(page, 'setup');
    await expect(page.locator('main')).toContainText('Building a baseline');
  });
});
