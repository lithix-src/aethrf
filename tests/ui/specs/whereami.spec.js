const { test, expect, open, ready, part } = require('../fixture');
const { busy } = require('../traffic');

// Scenario CC: you and the station on the map. You are at the Royal Observatory in Greenwich, or walk near it.
const greenwich = { latitude: 51.4779, longitude: 0, accuracy: 12 };
test.use({ flags: ['-aircraft'], geolocation: greenwich, permissions: ['geolocation'] });

const line = (page) => page.getByTestId('where-am-i');
const marker = (page, name) => page.getByTestId('map').getByRole('button', { name });
const press = (page, name) => line(page).getByRole('button', { name, exact: true }).click();
const stands = async (station) => (await station.call('GET', '/v1/station/place')).place;

test.describe('on a phone', () => {
  test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true });

  test('one press shows you, one answer the station, and both stay in sight while you walk', async ({ page, context, station, traffic }) => {
    await station.idle();
    await open(page, station, 'map');
    await expect(marker(page, /^You/)).toHaveCount(0);
    await expect(line(page).getByRole('button', { name: 'Show where I am' })).toBeInViewport({ ratio: 1 });
    await press(page, 'Show where I am');
    await expect(marker(page, /^You, within/)).toBeInViewport();
    expect(traffic.requests.filter((r) => r.method !== 'GET')).toEqual([]);

    await expect(line(page)).toContainText('Where is the station?');
    await press(page, 'It is here with me');
    await expect(line(page)).toContainText(/You are within \d+ m \([\d,]+ feet\) of the station/);
    // To about 100 m is the usual choice, and the station never gets more.
    expect(await stands(station)).toMatchObject({ latitude: 51.478, longitude: 0, source: 'device', accuracy_m: 91 });

    await context.setGeolocation({ ...greenwich, latitude: 51.4959, longitude: 0.02 });
    await expect(line(page)).toContainText('You are 2.4 km (1.5 miles) northeast of the station');
    for (const el of [marker(page, /^You/), marker(page, /^The station/), line(page), page.getByTestId('map')]) await expect(el).toBeInViewport({ ratio: 1 });
    const [a, b] = [await marker(page, /^You/).boundingBox(), await marker(page, /^The station/).boundingBox()];
    expect(Math.hypot(a.x - b.x, a.y - b.y)).toBeGreaterThan(60);
    await expect(marker(page, /^You/).locator('text')).toBeVisible();
    // Neither is under the buttons of the map.
    const buttons = await page.getByRole('button', { name: 'Show all' }).boundingBox();
    expect(a.y).toBeGreaterThan(buttons.y + buttons.height - 12);
    // Where you are never left the page. Only where the station is did, once.
    expect(traffic.requests.filter((r) => r.method !== 'GET').map((r) => [r.method, new URL(r.url).pathname])).toEqual([['PUT', '/v1/station/place']]);
    expect((await station.call('GET', '/v1/place')).known).toBe(false);

    // The next time it is there by itself, and nobody is asked again.
    await page.goto(`${station.url}/#/queue`);
    await ready(page, 'queue');
    await page.goto(`${station.url}/#/map`);
    await ready(page, 'map');
    await expect(line(page)).toContainText('northeast of the station');

    await marker(page, /^You/).click();
    await page.getByTestId('chosen').getByRole('button', { name: 'Stop showing me' }).click();
    await expect(marker(page, /^You/)).toHaveCount(0);
    await expect(marker(page, /^The station/)).toBeVisible();
  });

  test('the newest aircraft is still on the first screen', async ({ page, station, traffic }) => {
    await station.idle();
    await station.call('PUT', '/v1/station/place', { latitude: 51.5, longitude: 0, accuracy_m: 90, source: 'map' });
    await busy(page);
    await open(page, station, 'map');
    await press(page, 'Show where I am');
    await expect(line(page)).toContainText('south of the station');
    await expect(page.getByTestId('heard-list').getByRole('listitem').first()).toBeInViewport({ ratio: 1 });
  });
});

test('the station is pointed at on the map, changed and removed', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station, 'map');
  await press(page, 'Where is the station?');
  await press(page, 'Point at it on the map');
  await press(page, 'It is here');
  await expect(line(page).getByRole('alert')).toContainText('Zoom in further');
  for (let i = 0; i < 11; i++) await page.getByRole('button', { name: 'Zoom in' }).click();
  await press(page, 'It is here');
  await expect(marker(page, /^The station/)).toBeVisible();
  expect((await stands(station)).source).toBe('map');
  await marker(page, /^The station/).click();
  await page.getByTestId('chosen').getByRole('button', { name: 'Change it' }).click();
  await expect(line(page)).toContainText('Where is the station?');
  await press(page, 'Not now');
  await page.getByTestId('chosen').getByRole('button', { name: 'Remove it' }).click();
  await expect(marker(page, /^The station/)).toHaveCount(0);
  expect(await stands(station)).toBeUndefined();
  // It was asked once. Now it waits behind a button.
  await press(page, 'Show where I am');
  await expect(marker(page, /^You/)).toBeVisible();
  await expect(line(page).getByRole('button', { name: 'Where is the station?' })).toBeVisible();
  await expect(line(page)).not.toContainText('Say it once');
});

test('what was shared is not a second marker for you, and a map that someone moved stays there', async ({ page, context, station, traffic }) => {
  await station.idle();
  await station.call('PUT', '/v1/place', { latitude: 51.48, longitude: 0, accuracy_m: 800, source: 'device' });
  await station.call('PUT', '/v1/station/place', { latitude: 51.5, longitude: 0, accuracy_m: 90, source: 'map' });
  await open(page, station, 'map');
  await expect(marker(page, /^We are here/)).toBeVisible();
  await press(page, 'Show where I am');
  await expect(marker(page, /^You/)).toBeVisible();
  await expect(marker(page, /^We are here/)).toHaveCount(0);
  const scale = page.getByTestId('scale');
  const first = await scale.textContent();
  await page.getByRole('button', { name: 'Zoom in' }).click();
  await expect(scale).not.toHaveText(first);
  const before = await scale.textContent();
  await context.setGeolocation({ ...greenwich, latitude: 51.3 });
  await expect(line(page)).toContainText('22 km');
  expect(await scale.textContent()).toBe(before);
  await press(page, 'Show both');
  await expect(marker(page, /^You/)).toBeInViewport();
});

test('a phone that reports only a square is an area, and not a point', async ({ page, station, traffic }) => {
  await station.idle();
  await station.call('PUT', '/v1/mesh/sources/device-01', { name: 'Whisper', kind: 'phone' });
  await station.call('POST', '/v1/mesh/sources/device-01/reports', { found_at: new Date().toISOString(), place: { latitude: 51.48, longitude: 0, accuracy_m: 820 }, findings: [{ kind: 'connection', state: 'found', basis: 'measured', delay_ms: 40 }] });
  await station.call('PUT', '/v1/station/place', { latitude: 51.49, longitude: 0.01, accuracy_m: 90, source: 'map' });
  await open(page, station, 'map');
  await press(page, 'Show where I am');
  const square = marker(page, /Whisper/);
  await expect(square).toHaveAttribute('data-area', '');
  await expect(square.locator('text')).toHaveText('Whisper');
  const box = await square.locator('.area').boundingBox();
  expect(box.width).toBeGreaterThan(40);
  await square.locator('.area').click({ position: { x: 5, y: 5 } });
  await expect(page.getByTestId('chosen')).toContainText('Somewhere in a square of about 1 km');
});

test('who may not know where we are still sees themselves, and learns nothing else', async ({ page, station, traffic }) => {
  await station.call('PUT', '/v1/station/place', { latitude: 51.5, longitude: 0, accuracy_m: 90, source: 'map' });
  const reader = await station.call('POST', '/v1/admin/clients', { name: 'reader', kind: 'standalone', level: 'read', profiles: ['fm_baseline'] });
  await page.goto(`${station.url}/#sign-in=${reader.secret}&to=map`);
  await ready(page, 'map');
  await press(page, 'Show where I am');
  await expect(marker(page, /^You/)).toBeVisible();
  await expect(line(page).getByRole('button', { name: 'Where is the station?' })).toHaveCount(0);
  expect(traffic.requests.filter((r) => r.url.includes('/place'))).toEqual([]);
});
