const { part, test, expect, open, ready } = require('../fixture');

// Scenario BV: other sources report. The place is the Royal Observatory in Greenwich, and nobody's home.
const greenwich = { latitude: 51.4779, longitude: 0, accuracy: 20 };
const exact = /51\.4779/;
test.use({ geolocation: greenwich, permissions: ['geolocation'] });

const card = (page) => page.getByTestId('mesh');
const mesh = (station) => station.call('GET', '/v1/mesh');
const join = (page) => card(page).getByRole('button', { name: /^Take part with this/ }).click();
const marks = (page, name) => page.getByTestId('map').getByRole('button', { name });

test('nothing takes part until someone presses, and stopping ends it', async ({ page, station, traffic }) => {
  const bodies = [];
  page.on('request', (r) => bodies.push(r.postData() || ''));
  await open(page, station, 'map');
  await part(page, 'Sources');
  await expect(card(page).getByTestId('no-sources')).toBeVisible();
  expect(traffic.requests.filter((r) => r.method !== 'GET')).toEqual([]);
  expect((await mesh(station)).sources).toEqual([]);

  await card(page).getByLabel('Call it').fill('Test phone');
  await join(page);
  await expect(card(page).getByTestId('taking-part')).toContainText('Test phone takes part');
  await expect(card(page).getByTestId('sources')).toContainText('Reports');
  await expect(card(page).getByTestId('found-kinds')).toBeVisible();
  await expect(marks(page, /works.*Test phone/)).toBeVisible();
  // The browser rounds the place to about 1 km before anything is sent.
  const now = await mesh(station);
  expect(now.places[0]).toMatchObject({ latitude: 51.48, longitude: 0 });
  expect(bodies.join()).not.toMatch(exact);
  expect(traffic.requests.filter((r) => !r.url.startsWith(station.url))).toEqual([]);

  await marks(page, /works.*Test phone/).click();
  await expect(page.getByTestId('chosen')).toContainText('What sources found here');
  await expect(page.getByTestId('chosen')).toContainText('measured');

  // Every page says that it is on.
  await page.goto(`${station.url}/#/queue`);
  await ready(page, 'queue');
  await page.getByTestId('takes-part').click();
  await ready(page, 'map');
  await card(page).getByRole('button', { name: 'Stop', exact: true }).click();
  await expect(page.getByTestId('takes-part')).toHaveCount(0);
  await expect(card(page).getByRole('button', { name: /^Take part/ })).toBeVisible();

  // A page that is loaded again never begins by itself.
  await page.reload();
  await ready(page, 'map');
  await expect(card(page).getByTestId('sources')).toContainText('Test phone');
  await expect(page.getByTestId('takes-part')).toHaveCount(0);
  await card(page).getByRole('button', { name: 'Remove Test phone' }).click();
  await page.getByRole('button', { name: 'Remove it' }).click();
  await expect(card(page).getByTestId('no-sources')).toBeVisible();
  expect((await mesh(station)).places).toEqual([]);
});

test('a place without a network is reported later, with its own time', async ({ page, context, station }) => {
  await page.clock.install();
  await open(page, station, 'map');
  await part(page, 'Sources');
  await join(page);
  await expect(card(page).getByTestId('taking-part')).toContainText('Last report');
  await context.setOffline(true);
  await context.setGeolocation({ ...greenwich, latitude: 51.52 });
  await expect(async () => {
    await page.clock.runFor(61_000);
    await expect(card(page).getByTestId('taking-part')).toContainText('will be sent when there is a network', { timeout: 500 });
  }).toPass();
  // In a place with a network it can tell. There, the newest finding is the one that counts.
  await context.setGeolocation(greenwich);
  await context.setOffline(false);
  await page.clock.runFor(61_000);
  await expect.poll(async () => (await mesh(station)).places.flatMap((p) => p.findings.map((f) => f.finding.state)).sort()).toContain('nothing');
  const none = (await mesh(station)).places.find((p) => p.findings.some((f) => f.finding.state === 'nothing'));
  expect(none).toMatchObject({ latitude: 51.52 });
  expect(none.findings.find((f) => f.finding.state === 'nothing').finding.basis).toBe('device');
});

test('a station that does not answer is not called a place without a network', async ({ page, station }) => {
  await page.route('**/v1/health', (r) => r.abort());
  await open(page, station, 'map');
  await part(page, 'Sources');
  await join(page);
  await expect(card(page).getByTestId('taking-part')).toContainText('does not answer, although this device has a network');
  expect((await mesh(station)).places).toEqual([]);
});

test('what someone receives where they are is compared with the station', async ({ page, station }) => {
  await open(page, station, 'map');
  await part(page, 'Sources');
  await join(page);
  const receive = card(page).getByTestId('receive');
  await receive.getByRole('button', { name: 'It comes in' }).click();
  await expect(receive).toContainText('Choose a channel, or type a frequency');
  await receive.getByLabel('Frequency in MHz').fill('162.55');
  await receive.getByRole('button', { name: 'It comes in' }).click();
  await expect(receive).toContainText('Reported at');
  await expect(card(page).getByTestId('compared')).toContainText('comes in');
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(1360);
  const [signal] = (await mesh(station)).signals;
  expect(signal).toMatchObject({ frequency_hz: 162_550_000, sources: [{ state: 'found' }] });
});

test.describe('on a phone', () => {
  test.use({ viewport: { width: 360, height: 740 }, hasTouch: true, isMobile: true });
  test('it fits, and works without the location', async ({ page, context, station }) => {
    await context.clearPermissions();
    await open(page, station, 'map');
    await part(page, 'Sources');
    await expect(card(page).getByLabel('Call it')).toHaveValue('My phone');
    await join(page);
    await expect(card(page)).toContainText('reports without its place');
    await expect.poll(async () => (await mesh(station)).sources[0]?.kind).toBe('phone');
    expect((await mesh(station)).places).toEqual([]);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
  });
});
