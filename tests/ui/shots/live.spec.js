const path = require('node:path');
const { test, expect, open, go, ready } = require('../fixture');

const shot = (page, name) => page.screenshot({ path: path.join(process.env.SHOTS_DIR || 'test-results/shots', `${name}.png`), fullPage: true });

test('going live, listening and the record of it', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  await page.getByRole('button', { name: 'Go live' }).click();
  await page.getByTestId('live-signals').getByRole('button', { name: /^98\.5 MHz/ }).click();
  await page.waitForTimeout(8000); // For the waterfall to show something.
  await shot(page, '14-live');
  await page.getByRole('button', { name: 'Listen to 98.5 MHz' }).click();
  await expect(page.getByTestId('listening')).toContainText('Station heard, in stereo');
  await page.getByRole('button', { name: 'Record' }).click();
  await page.waitForTimeout(5000);
  await shot(page, '15-listening');
  await page.getByTestId('live-bar').getByRole('button', { name: 'Stop' }).click();
  await page.getByRole('link', { name: 'Open the record' }).click();
  await ready(page, 'record');
  await page.getByRole('button', { name: /^Play/ }).click();
  await shot(page, '16-recording');
  await go(page, 'records');
  await shot(page, '17-records');
  await page.getByTestId('record').nth(2).click();
  await ready(page, 'record');
  await shot(page, '18-scan');
  await go(page, 'live');
  await shot(page, '19-choose');
});

test('live on a phone', async ({ page, station }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await station.idle();
  await open(page, station);
  await page.getByRole('button', { name: 'Go live' }).click();
  await expect(page.getByTestId('live-bar').getByRole('status')).toHaveText('Live');
  await page.waitForTimeout(3000);
  await shot(page, '20-live-phone');
});
