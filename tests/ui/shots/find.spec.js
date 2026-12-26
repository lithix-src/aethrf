const path = require('node:path');
const { test, expect, open, ready } = require('../fixture');

const shot = (page, name) => page.screenshot({ path: path.join(process.env.SHOTS_DIR || 'test-results/shots', `${name}.png`), fullPage: true });

test('the finder', async ({ page, station }) => {
  await station.idle();
  await open(page, station, 'find');
  await page.getByRole('button', { name: 'Check what I can receive' }).click();
  await expect(page.getByTestId('check')).toContainText('Something stood out');
  await shot(page, '23-find');
  await page.locator('[data-id="fm-radio"] a').click();
  await ready(page, 'find');
  await expect(page.getByTestId('expect')).toBeVisible();
  await shot(page, '24-find-fm');
  await page.setViewportSize({ width: 390, height: 844 });
  await page.goto(`${station.url}/#/find`);
  await expect(page.getByTestId('entry').first()).toBeVisible();
  await shot(page, '25-find-phone');
});

test('the record of a reception check', async ({ page, station }) => {
  await station.idle();
  await open(page, station, 'find');
  await page.getByRole('button', { name: 'Check what I can receive' }).click();
  await page.getByRole('link', { name: 'Open its record' }).click();
  await ready(page, 'record');
  await shot(page, '26-check-record');
  await page.goto(`${station.url}/#/records?type=fm_broadcast`);
  await ready(page, 'records');
  await shot(page, '27-records-listen');
});
