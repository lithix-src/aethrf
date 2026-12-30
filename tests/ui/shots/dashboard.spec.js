const { test, expect, open } = require('../fixture');

test.use({ flags: ['-model=agent', '-aircraft'], deviceScaleFactor: 2 });

const shot = (page, name) => page.screenshot({ path: `test-results/shots/${name}.png` });

test('an arranged first page, on a computer and a phone', async ({ page, station }) => {
  await station.idle();
  await station.call('POST', '/v1/jobs', { profile_id: 'find-aircraft-messages', start_within_seconds: 60 }, { key: 'planes-0001' });
  await expect.poll(async () => (await station.call('GET', '/v1/observations?holds=aircraft&limit=1')).observations.length, { timeout: 30_000 }).toBe(1);
  await open(page, station);
  await station.call('PUT', '/v1/dashboard/view', { panels: [{ panel: 'spectrum_focus', frequency_hz: 98500000 }, { panel: 'live_tuner', frequency_hz: 98500000 }, { panel: 'geo_map', kind: 'aircraft' }] });
  await expect(page.getByTestId('panel')).toHaveCount(3);
  await expect(page.getByTestId('panel').nth(2)).toContainText('KLM');
  await shot(page, 'dashboard-panels');
  await page.setViewportSize({ width: 390, height: 844 });
  await page.waitForTimeout(500); // The charts take their new width a moment later.
  await shot(page, 'dashboard-panels-phone');
  await page.setViewportSize({ width: 1360, height: 900 });
  await page.getByRole('button', { name: 'Situation board' }).click();
  await expect(page.getByTestId('panel').getByRole('listitem')).toHaveCount(5);
  await shot(page, 'dashboard-situation');
  await page.setViewportSize({ width: 390, height: 844 });
  await shot(page, 'dashboard-situation-phone');
});
