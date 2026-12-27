const path = require('node:path');
const { test, expect, open, ready } = require('../fixture');

const shot = (page, name) => page.screenshot({ path: path.join(process.env.SHOTS_DIR || 'test-results/shots', `${name}.png`), fullPage: true });

test.use({ flags: ['-aircraft'] });

test('sensors and remotes, and registering one', async ({ page, station }) => {
  await station.idle();
  await open(page, station, 'records');
  await page.goto(`${station.url}/#/settings/remotes?hz=433920000`);
  const guide = page.getByTestId('discovery');
  await guide.getByRole('button', { name: 'Start listening' }).click();
  await expect(guide).toContainText('2 of 3 heard');
  await shot(page, '34-register-press');
  await expect(guide).toContainText('This is what the station heard');
  await guide.getByLabel('Name').fill('Garden gate');
  await shot(page, '35-register-confirm');
  await guide.getByRole('button', { name: 'It is mine, register it' }).click();
  await expect(page.getByTestId('my-remote')).toBeVisible();
  await shot(page, '36-my-remotes');
  await page.goto(`${station.url}/#/find/sensors-433`);
  await page.getByRole('button', { name: 'Read sensors and remotes for 2 min' }).click();
  await page.getByRole('link', { name: 'Open the record' }).click();
  await ready(page, 'record');
  await shot(page, '37-devices-record');
});
