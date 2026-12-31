const { part, test, expect, open, ready } = require('../fixture');

// Scenario BU: did the station come along? The places are the observatory in Greenwich and the pier of
// Brighton, 74 km apart, and nobody's home.
const greenwich = { latitude: 51.4779, longitude: 0, accuracy: 20 };
const brighton = { latitude: 50.8169, longitude: -0.1367, accuracy: 20 };
test.use({ geolocation: greenwich, permissions: ['geolocation'] });

const card = (page) => page.getByTestId('us');
const question = (page) => card(page).getByTestId('along');
const press = (page, name) => card(page).getByRole('button', { name, exact: true }).click();
const moved = async (station) => Boolean((await station.call('GET', '/v1/refresh')).moved_at);
async function share(page, name = 'Update it') {
  const answer = page.waitForResponse((r) => r.url().endsWith('/v1/place') && r.request().method() === 'PUT');
  await press(page, name);
  await answer;
  await expect(card(page).getByRole('button', { name: 'Update it' })).toBeEnabled();
}

test('after a move it asks once, and no changes nothing', async ({ page, context, station, traffic }) => {
  await station.idle();
  await open(page, station, 'map');
  await part(page, 'Us');
  await share(page, 'Use my location');
  await expect(question(page)).toHaveCount(0);
  await context.setGeolocation(brighton);
  await share(page);
  await expect(question(page)).toContainText('Did the station come along?');
  await expect(question(page)).toContainText(/about \d+ km/);
  await press(page, 'No, it stayed');
  await expect(question(page)).toHaveCount(0);
  // Not again at the same place, also after the page was opened anew, and not back at the station.
  await page.reload();
  await ready(page, 'map');
  await share(page);
  await expect(question(page)).toHaveCount(0);
  await context.setGeolocation(greenwich);
  await share(page);
  await expect(question(page)).toHaveCount(0);
  expect(await moved(station)).toBe(false);
  expect(traffic.requests.filter((r) => r.method === 'POST' && r.url.includes('/v1/refresh'))).toEqual([]);
});

test('yes looks anew, and this device remembers it roughly and until it is forgotten', async ({ page, context, station, traffic }) => {
  await station.idle();
  await open(page, station, 'map');
  await part(page, 'Us');
  await card(page).getByLabel('How exact').selectOption('exact');
  await share(page, 'Use my location');
  await context.setGeolocation(brighton);
  await share(page);
  await press(page, 'Yes, look anew here');
  await expect.poll(() => moved(station)).toBe(true);
  await expect(question(page)).toHaveCount(0);
  await share(page);
  await expect(question(page)).toHaveCount(0);
  const kept = () => page.evaluate(() => localStorage.getItem('aetherrf.station-was') || '');
  expect(await kept()).toContain('50.8');
  expect(await kept()).not.toContain('50.81');
  await press(page, 'Forget it');
  await expect(card(page)).toContainText('does not know where we are');
  expect(await kept()).toBe('');
});

test('while someone travels it waits until they have arrived', async ({ page, context, station, traffic }) => {
  await station.idle();
  await open(page, station, 'map');
  await part(page, 'Us');
  await page.clock.install();
  await press(page, 'Keep sharing');
  const latitude = async () => (await station.call('GET', '/v1/place')).place?.latitude;
  await expect.poll(latitude).toBe(51.48);
  await page.clock.fastForward(20_000);
  await context.setGeolocation(brighton);
  await expect.poll(latitude).toBe(50.82);
  await page.clock.runFor(5_000);
  await expect(question(page)).toHaveCount(0);
  await page.clock.fastForward(11 * 60_000);
  await page.clock.runFor(5_000);
  await expect(question(page)).toBeVisible();
});

test('a login that may not say that the station moved is not asked', async ({ page, context, station, traffic }) => {
  const person = await station.call('POST', '/v1/admin/clients', { name: 'phone', kind: 'standalone', scopes: ['observe', 'submit', 'locate'], profiles: ['fm_baseline'] });
  await page.goto(`${station.url}/#sign-in=${person.secret}&to=map`);
  await ready(page, 'map');
  await part(page, 'Us');
  await share(page, 'Use my location');
  await context.setGeolocation(brighton);
  await share(page);
  await expect(question(page)).toHaveCount(0);
});
