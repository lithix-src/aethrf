const { test, open, ready } = require('../fixture');

// The screens as a phone shows them, and the way in from Settings.
test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true, flags: ['-direct'], ignoreHTTPSErrors: true });
const dir = process.env.SHOTS_DIR || 'test-results/shots';

test('the station from a phone', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  await page.screenshot({ path: `${dir}/phone-station.png` });
  await page.getByRole('button', { name: 'Menu' }).tap();
  await page.screenshot({ path: `${dir}/phone-menu.png` });
  await page.goto(`${station.url}/#/records`);
  await ready(page, 'records');
  await page.screenshot({ path: `${dir}/phone-records.png` });
  await page.goto(`${station.phone}/#sign-in=${station.token}&to=settings/phone`);
  await ready(page, 'settings');
  await page.screenshot({ path: `${dir}/phone-settings.png`, fullPage: true });
  await page.setViewportSize({ width: 1360, height: 900 });
  await page.screenshot({ path: `${dir}/phone-settings-wide.png` });
});
