const path = require('node:path');
const { test, expect, open } = require('../fixture');
const { busy } = require('../traffic');

const shot = (page, name) => page.screenshot({ path: path.join(process.env.SHOTS_DIR || 'test-results/shots', `${name}.png`) });
test.use({ flags: ['-aircraft'] });

// The place is a made-up one at sea.
test('the map page with a busy sky', async ({ page, station }) => {
  await station.idle();
  await station.call('PUT', '/v1/place', { latitude: 52.3, longitude: 2.4, accuracy_m: 800, source: 'map' });
  await busy(page);
  await open(page, station, 'map');
  await page.waitForTimeout(600);
  await shot(page, '92-map-side');
  await page.getByTestId('heard-list').getByRole('button').nth(3).click();
  await page.waitForTimeout(400);
  await shot(page, '93-map-picked');
  await page.keyboard.press('Escape');
  await page.getByRole('tab', { name: 'Us' }).click();
  await expect(page.getByTestId('around')).toBeVisible();
  await shot(page, '94-map-us');
  await page.getByRole('tab', { name: 'Heard' }).click();
  await page.setViewportSize({ width: 390, height: 844 });
  await page.waitForTimeout(400);
  await shot(page, '95-map-phone');
  await page.getByTestId('heard-list').getByRole('button').nth(1).click();
  await page.waitForTimeout(400);
  await shot(page, '96-map-phone-picked');
});

test('the map page while it reads live', async ({ page, station }) => {
  await station.idle();
  await busy(page, { planes: 7 });
  await open(page, station, 'map');
  await page.getByRole('button', { name: 'Read aircraft live' }).click();
  await expect(page.getByTestId('live-bar')).toContainText('Reading aircraft live');
  await expect(page.getByTestId('heard-list')).toContainText('KLM1023');
  await shot(page, '97-map-live');
  await page.setViewportSize({ width: 390, height: 844 });
  await page.waitForTimeout(300);
  await shot(page, '98-map-live-phone');
});
