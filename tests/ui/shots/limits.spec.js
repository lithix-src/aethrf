const path = require('node:path');
const { test, open, ready } = require('../fixture');

const shot = (page, name) => page.screenshot({ path: path.join(process.env.SHOTS_DIR || 'test-results/shots', `${name}.png`), fullPage: true });

test('the limits, also on a phone', async ({ page, station }) => {
  await open(page, station);
  await page.goto(`${station.url}/#/settings/limits`);
  await ready(page, 'settings');
  await page.getByTestId('suggestion').locator('summary').click();
  await page.getByRole('radio', { name: 'Large' }).check();
  await shot(page, '65-limits');
  await page.setViewportSize({ width: 390, height: 844 });
  await shot(page, '64-limits-phone');
});
