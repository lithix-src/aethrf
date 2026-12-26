const path = require('node:path');
const { test, expect, open, ready } = require('../fixture');

const shot = (page, name) => page.screenshot({ path: path.join(process.env.SHOTS_DIR || 'test-results/shots', `${name}.png`), fullPage: true });

test.use({ flags: ['-aircraft'] });

test('reading ships, live and as a record', async ({ page, station }) => {
  await station.idle();
  await open(page, station, 'find');
  await page.goto(`${station.url}/#/find/ship-positions`);
  await page.getByRole('button', { name: 'Read ships for 2 min' }).click();
  await expect(page.getByTestId('reception')).toContainText('2 ships');
  await page.getByRole('link', { name: 'Open the record' }).click();
  await ready(page, 'record');
  await page.getByText('What the values mean').click();
  await shot(page, '32-ship-record');
  await page.goto(`${station.url}/#/records?holds=ships`);
  await expect(page.getByTestId('newest')).toBeVisible();
  await shot(page, '33-ship-records');
});
