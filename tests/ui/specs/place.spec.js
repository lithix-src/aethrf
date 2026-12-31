const { part, test, expect, open, ready } = require('../fixture');

// Scenario BR: where we are. The place is the Royal Observatory in Greenwich, and nobody's home.
const greenwich = { latitude: 51.4779, longitude: 0, accuracy: 20 };
test.use({ flags: ['-aircraft'], geolocation: greenwich, permissions: ['geolocation'] });

const card = (page) => page.getByTestId('us');
const press = (page, name) => card(page).getByRole('button', { name, exact: true }).click();
const place = async (station) => (await station.call('GET', '/v1/place')).place;

test('opening the map asks nobody, and sharing once shows us and what is near', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station, 'map');
  await part(page, 'Us');
  await expect(card(page)).toContainText('does not know where we are');
  await expect(card(page).getByTestId('around')).toHaveCount(0);
  expect(traffic.requests.filter((r) => r.method !== 'GET')).toEqual([]);

  await press(page, 'Use my location');
  await expect(page.getByTestId('map').getByRole('button', { name: /^We are here/ })).toBeVisible();
  const around = card(page).getByTestId('around');
  await expect(around).toContainText('London');
  await expect(around).toContainText(/km \([\d.,]+ miles\) (north|south|east|west)/);
  // To about 1 km is the usual choice, and the station never gets more.
  expect(await place(station)).toMatchObject({ latitude: 51.48, longitude: 0, source: 'device', accuracy_m: 810 });

  // The way there is handed over on a click, with the destination only.
  const way = around.getByRole('link', { name: 'Directions to the town London' });
  const url = new URL(await way.getAttribute('href'));
  expect([url.origin, [...url.searchParams.keys()]]).toEqual(['https://www.google.com', ['api', 'destination']]);
  expect(url.searchParams.get('destination')).not.toMatch(/^51\.4[78]/);
  expect(traffic.requests.filter((r) => !r.url.startsWith(station.url))).toEqual([]);

  await press(page, 'Forget it');
  await expect(card(page)).toContainText('does not know where we are');
  await expect(page.getByTestId('map').getByRole('button', { name: /^We are here/ })).toHaveCount(0);
  expect(await place(station)).toBeUndefined();
});

test('it follows a move on every screen until someone stops it', async ({ page, context, station, traffic }) => {
  await open(page, station, 'map');
  await part(page, 'Us');
  await card(page).getByLabel('How exact').selectOption('exact');
  await page.clock.install();
  await press(page, 'Keep sharing');
  await expect.poll(async () => (await place(station))?.latitude).toBe(51.4779);
  await page.goto(`${station.url}/#/queue`);
  await ready(page, 'queue');
  await expect(page.getByTestId('following')).toBeVisible();
  await page.clock.fastForward(20_000);
  await context.setGeolocation({ ...greenwich, latitude: 51.5 });
  await expect.poll(async () => (await place(station)).latitude).toBe(51.5);
  await page.getByTestId('following').click();
  await ready(page, 'map');
  await press(page, 'Stop');
  await expect(page.getByTestId('following')).toHaveCount(0);
  await page.clock.fastForward(120_000);
  await context.setGeolocation(greenwich);
  await page.waitForTimeout(500);
  expect((await place(station)).latitude).toBe(51.5);
});

test('pointing at it on the map needs no device', async ({ page, station, traffic }) => {
  await open(page, station, 'map');
  await part(page, 'Us');
  await press(page, 'Point at it on the map');
  await expect(card(page)).toContainText('until the cross is where we are');
  await page.getByTestId('map').press('ArrowRight');
  await press(page, 'We are here');
  await expect(card(page)).toContainText('That is too far off to help');
  await press(page, 'Point at it on the map');
  for (let i = 0; i < 6; i++) await page.getByRole('button', { name: 'Zoom in' }).click();
  await press(page, 'We are here');
  await expect(card(page)).toContainText('Pointed at on the map');
  expect((await place(station)).source).toBe('map');
});

test('distances to a place that was asked for, and to an aircraft', async ({ page, station, traffic }) => {
  await station.idle();
  await station.call('PUT', '/v1/place', { latitude: 51.48, longitude: 0, accuracy_m: 800, source: 'map' });
  await station.call('POST', '/v1/jobs', { profile_id: 'find-aircraft-messages', start_within_seconds: 60 }, { key: 'read-aircraft' });
  await expect.poll(async () => (await station.call('GET', '/v1/observations?profile_id=find-aircraft-messages')).observations.length).toBe(1);
  await open(page, station);
  await page.goto(`${station.url}/#/map?near=Edinburgh`);
  await expect(card(page).getByTestId('around')).toContainText('540 km (336 miles) north');
  await expect(page.getByTestId('map').getByRole('button', { name: /^Edinburgh/ })).toBeVisible();
  await page.getByRole('button', { name: 'Show all' }).click();
  await page.getByTestId('map').getByRole('button', { name: /KLM1023/ }).click();
  await expect(page.getByTestId('from-us')).toContainText(/km \(.* miles\)/);
  await card(page).getByLabel('How far is it to').fill('Atlantis');
  await press(page, 'Look');
  await expect(card(page)).toContainText('Nothing here is called “Atlantis”');
});

test('a login without the permission sees nothing of it', async ({ page, station, traffic }) => {
  await station.call('PUT', '/v1/place', { latitude: 51.48, longitude: 0, accuracy_m: 800, source: 'map' });
  const reader = await station.call('POST', '/v1/admin/clients', { name: 'reader', kind: 'standalone', level: 'read', profiles: ['fm_baseline'] });
  await page.goto(`${station.url}/#sign-in=${reader.secret}&to=map`);
  await ready(page, 'map');
  await expect(card(page)).toHaveCount(0);
  await expect(page.getByTestId('marker')).toHaveCount(0);
  expect(traffic.requests.filter((r) => r.url.includes('/v1/place'))).toEqual([]);
});

test('a refusal of the browser says what to do', async ({ page, context, station, traffic }) => {
  await context.clearPermissions();
  await open(page, station, 'map');
  await part(page, 'Us');
  await press(page, 'Use my location');
  await expect(card(page).getByRole('alert')).toContainText('did not allow it');
  expect(await place(station)).toBeUndefined();
});
