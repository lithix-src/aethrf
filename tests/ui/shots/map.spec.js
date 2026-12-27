const path = require('node:path');
const { test, expect, open, ready } = require('../fixture');

const shot = (page, name) => page.screenshot({ path: path.join(process.env.SHOTS_DIR || 'test-results/shots', `${name}.png`), fullPage: true });

test.use({ flags: ['-aircraft'] });

test('the map with aircraft and ships, and live', async ({ page, station }) => {
  await station.idle();
  for (const id of ['find-aircraft-messages', 'find-ship-messages']) {
    await station.call('POST', '/v1/jobs', { profile_id: id, start_within_seconds: 60 }, { key: `read-${id}` });
    await station.idle();
    await expect.poll(async () => (await station.call('GET', `/v1/observations?profile_id=${id}`)).observations.length).toBe(1);
  }
  await open(page, station, 'map');
  await expect(page.getByTestId('marker')).toHaveCount(2);
  await page.waitForTimeout(500);
  await shot(page, '36-map');
  await page.getByLabel('Show').selectOption('ships');
  await ready(page, 'map');
  await page.getByRole('button', { name: 'Read ships live' }).click();
  await page.getByTestId('marker').click({ timeout: 15_000 });
  await expect(page.getByTestId('live-bar')).toContainText('Reading ships live');
  await page.waitForTimeout(500);
  await shot(page, '37-map-live');
});
