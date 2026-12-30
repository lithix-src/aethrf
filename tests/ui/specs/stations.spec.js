const { test, expect, open, ready } = require('../fixture');

// Scenario BJ on the page: a second station, which is the program itself with a scripted radio.
test.use({ flags: ['-aircraft'], cabinFlags: ['-aircraft'] });

const known = (station, cabin) => station.call('PUT', '/v1/admin/stations/cabin', { name: 'Cabin', address: cabin.address, fingerprint: cabin.fingerprint, login: cabin.login.secret });
const read = async (station, id) => {
  await station.call('POST', '/v1/jobs', { profile_id: id, start_within_seconds: 60 }, { key: `read-${id}` });
  await expect.poll(async () => (await station.call('GET', `/v1/observations?profile_id=${id}`)).observations.length).toBe(1);
};

test('one station alone shows its name and no choice', async ({ page, station }) => {
  await open(page, station);
  await expect(page.locator('.top .station-name')).toHaveText('test-station');
  await expect(page.getByLabel('Station', { exact: true })).toHaveCount(0);
  await page.goto(`${station.url}/#/settings/stations`);
  await ready(page, 'settings');
  await expect(page.locator('main')).toContainText('No other station');
});

test('an owner adds one, looks at it and comes back', async ({ page, station, cabin, traffic }) => {
  await page.goto(station.link('settings/stations'));
  await ready(page, 'settings');
  const form = page.getByTestId('add-station');
  await form.getByLabel('Name').fill('Cabin');
  await form.getByLabel('Its address and port').fill(cabin.address);
  await form.getByLabel('Fingerprint').fill('0'.repeat(64));
  await form.getByLabel('Its login').fill(cabin.login.secret);
  await form.getByRole('button', { name: 'Add this station' }).click();
  await expect(page.getByRole('alert')).toContainText('certificate');
  await expect(page.getByTestId('one-station')).toHaveCount(0);
  await form.getByLabel('Fingerprint').fill(cabin.fingerprint);
  await form.getByRole('button', { name: 'Add this station' }).click();
  const card = page.getByTestId('one-station');
  await expect(card).toContainText('Answered');
  await expect(card).toContainText('cabin-1');
  await expect(page.locator('body')).not.toContainText(cabin.login.secret);

  traffic.requests.length = 0;
  await page.getByLabel('Station', { exact: true }).selectOption({ label: 'Cabin' });
  await expect(page.getByTestId('away')).toContainText('You are looking at Cabin');
  await ready(page, 'station');
  // Nothing there can be started, and the screens that only this station has are gone.
  await expect(page.getByRole('button', { name: 'Emergency stop' })).toHaveCount(0);
  await expect(page.locator('nav a[href="#/live"]')).toHaveCount(0);
  for (const view of ['find', 'map', 'history', 'queue', 'records', 'recipes', 'settings']) {
    await page.goto(`${station.url}/#/${view}`);
    await ready(page, view);
  }
  const asked = traffic.requests.filter((r) => r.url.includes('/v1/'));
  expect(asked.filter((r) => r.method !== 'GET')).toEqual([]);
  expect(asked.filter((r) => r.url.startsWith(station.url) && !/\/v1\/stations(\/cabin\/read\?|$)/.test(r.url))).toEqual([]);
  expect(asked.filter((r) => !r.url.startsWith(station.url))).toEqual([]);

  await page.getByRole('button', { name: 'Back to test-station' }).click();
  await ready(page, 'station');
  await expect(page.getByTestId('away')).toHaveCount(0);
  await expect(page.getByRole('button', { name: 'Emergency stop' })).toBeVisible();
});

test('a record of the other one opens, and is its own', async ({ page, station, cabin }) => {
  await known(station, cabin);
  await cabin.idle();
  const { observations: [newest] } = await cabin.call('GET', '/v1/observations?limit=1');
  await open(page, station);
  await page.getByLabel('Station', { exact: true }).selectOption({ label: 'Cabin' });
  await expect(page.getByTestId('away')).toBeVisible();
  await page.goto(`${station.url}/#/record/${newest.id}`);
  await ready(page, 'record');
  await expect(page.locator('main')).toContainText(newest.id);
});

test('when it goes away, the page says so and does not show the old as now', async ({ page, station, cabin }) => {
  await known(station, cabin);
  await open(page, station);
  await page.getByLabel('Station', { exact: true }).selectOption({ label: 'Cabin' });
  await expect(page.getByTestId('away')).toBeVisible();
  await ready(page, 'station');
  await cabin.stop();
  await expect(page.getByTestId('stale')).toContainText('Cabin cannot be read now');
  // Starting there anew is not possible, so the page is back at home and says why.
  await page.reload();
  await ready(page, 'settings');
  await expect(page.getByTestId('away')).toHaveCount(0);
  await expect(page.getByTestId('one-station')).toContainText('Not reached');
  await expect(page.getByTestId('stale')).toHaveCount(0);
});

test('the map shows who heard what, and a station that is away is not an empty sky', async ({ page, station, cabin }) => {
  await known(station, cabin);
  await cabin.idle();
  await read(cabin, 'find-aircraft-messages');
  await open(page, station, 'map');
  await expect(page.getByTestId('marker')).toHaveCount(0);
  await page.getByLabel('Heard by').selectOption('all');
  await expect(page.getByTestId('marker')).toHaveCount(1);
  await page.getByTestId('map').getByRole('button', { name: /KLM1023.*heard by Cabin/ }).click();
  await expect(page.getByTestId('chosen')).toContainText('Heard by Cabin');
  await expect(page.locator('main')).toContainText('Aircraft on the map, heard by Cabin');
  await page.getByRole('button', { name: 'Open the record there' }).click();
  await ready(page, 'record');
  await expect(page.getByTestId('away')).toContainText('Cabin');
  await page.getByRole('button', { name: 'Back to test-station' }).click();
  await ready(page, 'station');
  await cabin.stop();
  await page.goto(`${station.url}/#/map?from=all`);
  await ready(page, 'map');
  await expect(page.getByTestId('others-looked')).toContainText('Cabin');
  await expect(page.getByTestId('others-looked')).not.toContainText('Nobody looked');
});

test('a login that may only read sees them, and adds none', async ({ page, station, cabin }) => {
  await known(station, cabin);
  const guest = await station.call('POST', '/v1/admin/clients', { name: 'guest', kind: 'standalone', level: 'read' });
  await page.goto(`${station.url}/#sign-in=${guest.secret}&to=settings/stations`);
  await ready(page, 'settings');
  await expect(page.getByTestId('one-station')).toContainText('Cabin');
  await expect(page.getByTestId('add-station')).toHaveCount(0);
  await expect(page.locator('main')).not.toContainText(cabin.address);
});

test('on a phone the page fits, and the way back is there', async ({ page, station, cabin }) => {
  await page.setViewportSize({ width: 360, height: 740 });
  await known(station, cabin);
  await page.goto(station.link('settings/stations'));
  await ready(page, 'settings');
  const fits = () => page.evaluate(() => document.documentElement.scrollWidth <= innerWidth);
  expect(await fits()).toBe(true);
  await page.getByRole('button', { name: 'Look at it' }).click();
  await expect(page.getByTestId('away')).toBeVisible();
  expect(await fits()).toBe(true);
  await page.getByRole('button', { name: 'Back to test-station' }).click();
  await expect(page.getByTestId('away')).toHaveCount(0);
});

test.describe('with a model', () => {
  test.use({ flags: ['-model=agent'] });
  test('what the local agent read there never leads to a record here', async ({ page, station, cabin }) => {
    await known(station, cabin);
    await cabin.idle();
    await station.idle();
    await open(page, station);
    await page.getByLabel('Let it start scans itself').uncheck();
    await page.getByTestId('ask').getByRole('textbox').fill('What did Cabin record?');
    await page.keyboard.press('Enter');
    const turn = page.getByTestId('turn');
    await expect(turn).toHaveAttribute('data-state', 'answered');
    await expect(turn).toContainText('Cabin recorded FM radio');
    // The record is at the other station, so the answer cannot be kept with one of ours.
    await expect(page.getByTestId('keep')).toHaveCount(0);
    await turn.getByRole('button', { name: /^Source \d/ }).click();
    const source = page.getByRole('dialog');
    await expect(source).toContainText('Cabin');
    await expect(source.getByRole('link', { name: 'Open the record' })).toHaveCount(0);
    await expect(source.getByRole('link', { name: 'Open the other stations' })).toBeVisible();
  });
});
