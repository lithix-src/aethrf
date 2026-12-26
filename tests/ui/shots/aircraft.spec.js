const path = require('node:path');
const { test, expect, open, ready } = require('../fixture');

const shot = (page, name) => page.screenshot({ path: path.join(process.env.SHOTS_DIR || 'test-results/shots', `${name}.png`), fullPage: true });

test.use({ flags: ['-aircraft'] });

test('reading aircraft, live and as a record', async ({ page, station }) => {
  await station.idle();
  await open(page, station, 'find');
  await page.goto(`${station.url}/#/find/aircraft-positions`);
  await page.getByRole('button', { name: 'Read aircraft for 30 s' }).click();
  await expect(page.getByTestId('reception')).toContainText('2 aircraft');
  await shot(page, '28-find-aircraft');
  await page.getByRole('link', { name: 'Open the record' }).click();
  await ready(page, 'record');
  await shot(page, '29-aircraft-record');
  await page.goto(`${station.url}/#/find/aircraft-positions`);
  await page.getByRole('button', { name: 'Read aircraft live' }).click();
  await expect(page.getByTestId('aircraft')).toContainText('KLM1023');
  await shot(page, '30-aircraft-live');
  await page.setViewportSize({ width: 390, height: 844 });
  await shot(page, '31-aircraft-phone');
});
