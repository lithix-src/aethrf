const path = require('node:path');
const { test, open, ready } = require('../fixture');

test.use({ flags: ['-jumps'] });

const shot = (page, name) => page.screenshot({ path: path.join(process.env.SHOTS_DIR || 'test-results/shots', `${name}.png`), fullPage: true });

test('what stands out, what is open, and a level that jumps', async ({ page, station }) => {
  await station.idle();
  await open(page, station, 'records');
  await page.getByTestId('to-review').getByRole('listitem').first().waitFor();
  await shot(page, '40-to-review');
  await page.getByTestId('record').filter({ hasText: 'FM' }).first().click();
  await ready(page, 'record');
  await shot(page, '41-highlights');
  await page.goto(`${station.url}/#/history?recipe=fm_baseline&hz=94900000&span=24h`);
  await ready(page, 'history');
  await shot(page, '42-jumps');
  await page.setViewportSize({ width: 390, height: 844 });
  await open(page, station, 'records');
  await page.getByTestId('record').filter({ hasText: 'FM' }).first().click();
  await ready(page, 'record');
  await shot(page, '43-highlights-phone');
});
