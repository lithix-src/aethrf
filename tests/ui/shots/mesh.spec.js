const path = require('node:path');
const { part, test, expect, open } = require('../fixture');

const shot = (page, name) => page.screenshot({ path: path.join(process.env.SHOTS_DIR || 'test-results/shots', `${name}.png`), fullPage: true });

// The observatory of Greenwich, and nobody's home.
test.use({ geolocation: { latitude: 51.4779, longitude: 0, accuracy: 20 }, permissions: ['geolocation'] });

test('a phone among the sources', async ({ page, station }) => {
  const report = (id, latitude, longitude, findings) => station.call('POST', `/v1/mesh/sources/${id}/reports`,
    { found_at: new Date().toISOString(), place: { latitude, longitude, accuracy_m: 800 }, findings });
  await station.call('PUT', '/v1/mesh/sources/garden', { name: 'Garden receiver', kind: 'receiver' });
  await report('garden', 51.5, 0.05, [{ kind: 'signal', state: 'found', basis: 'measured', frequency_hz: 98_500_000, above_noise_db: 21 }]);
  await report('garden', 51.46, 0.04, [{ kind: 'connection', state: 'nothing', basis: 'device' }]);
  await report('garden', 51.52, -0.03, [{ kind: 'connection', state: 'found', basis: 'measured', via: 'cellular', delay_ms: 90 }]);
  await open(page, station, 'map');
  await part(page, 'Sources');
  const card = page.getByTestId('mesh');
  await card.getByRole('button', { name: /^Take part/ }).click();
  await expect(card.getByTestId('sources')).toContainText('This computer');
  await card.getByLabel('Frequency in MHz').fill('98.5');
  await card.getByRole('button', { name: 'It comes in' }).click();
  await expect(card.getByTestId('compared')).toContainText('This computer');
  await page.getByRole('button', { name: 'Show all' }).click();
  await page.getByTestId('map').getByRole('button', { name: /98\.5.*This computer|works.*This computer/ }).first().click();
  await shot(page, '90-mesh');
  await page.setViewportSize({ width: 390, height: 844 });
  await shot(page, '91-mesh-phone');
});
