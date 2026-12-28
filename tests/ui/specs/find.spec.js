const { test, expect, open, go, ready } = require('../fixture');

const jobs = async (station) => (await station.call('GET', '/v1/jobs?limit=1000')).jobs.filter((j) => j.kind === 'commissioned');
const entry = (page, id) => page.locator(`[data-testid="entry"][data-id="${id}"]`);

// Someone knows what they want to hear, and not where it is.
test('finding FM radio, looking at it, and its records', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station);
  await go(page, 'find');
  await expect(page.getByRole('heading', { name: 'On the air now' })).toBeVisible(); // The past has FM.
  await page.getByLabel('Search').fill('music');
  await expect(page.getByTestId('entry')).toHaveCount(1);
  await entry(page, 'fm-radio').getByRole('link').first().click();
  await ready(page, 'find');
  await expect(page.getByTestId('expect')).toContainText('Rounded hills');
  await expect(page.getByTestId('expect')).toContainText('The station can play it');
  await expect(page.getByRole('button', { name: /^Listen to/ })).toBeEnabled();
  expect(await jobs(station)).toHaveLength(0); // Reading and searching start nothing.

  await page.getByRole('button', { name: 'Scan once' }).click();
  await expect(page.getByTestId('outcome')).toContainText('Observation saved.');
  expect((await jobs(station)).map((j) => j.profile_id)).toEqual(['find-fm-radio']);
  await page.getByRole('link', { name: 'Past records' }).click();
  await ready(page, 'records');
  await expect(page.getByLabel('Known kind')).toHaveValue('fm-radio');
  await expect(page.getByTestId('record').first()).toContainText('FM radio');
});

test('searching by frequency, and a kind without a decoder', async ({ page, station, traffic }) => {
  await open(page, station, 'find');
  await page.getByLabel('Search').fill('1090');
  await expect(page.getByTestId('entry')).toHaveCount(1);
  await entry(page, 'aircraft-positions').getByRole('link').first().click();
  await expect(page.getByTestId('expect')).toContainText('no decoder');
  await page.getByRole('button', { name: 'Go live' }).click();
  await ready(page, 'live');
  await expect(page.getByRole('heading', { level: 1 })).toContainText('Aircraft positions');
  await page.getByTestId('live-bar').getByRole('button', { name: 'Stop' }).click();
  await expect(page.getByTestId('live-over')).toBeVisible();
  await go(page, 'find');
  await page.getByLabel('Search').fill('submarine sandwich');
  await expect(page.locator('main')).toContainText('Nothing fits');
});

test('the reception check starts on a click, and says what was received', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station, 'find');
  const check = page.getByTestId('check');
  await expect(check).toContainText('No reception check');
  expect(await jobs(station)).toHaveLength(0);
  await check.getByRole('button', { name: 'Check what I can receive' }).click();
  await expect(check).toContainText(/Something stood out in \d+ of \d+ ranges/);
  expect((await jobs(station)).map((j) => j.profile_id)).toEqual(['reception-check']);
  await expect(entry(page, 'fm-radio')).toContainText('Active now');
  await page.getByTestId('more').click();
  await expect(entry(page, 'gps')).toContainText('Nothing received');
});

test('naming another antenna', async ({ page, station, traffic }) => {
  await open(page, station, 'find');
  const card = page.getByTestId('antenna');
  await expect(card).toContainText('ANT500');
  await expect(card).toContainText('cannot recognize');
  await card.getByRole('button', { name: 'Change' }).click();
  const box = page.getByRole('dialog');
  await box.getByLabel('Name').fill('Discone');
  await box.getByLabel('From, MHz').fill('25');
  await box.getByLabel('To, MHz').fill('1300');
  await box.getByRole('button', { name: 'Save' }).click();
  await expect(card).toContainText('Discone');
  await expect(entry(page, 'fm-radio')).toContainText('Not checked');
  expect(await jobs(station)).toHaveLength(0);
});

test('a login without the finder sees it and cannot start it', async ({ page, station, traffic }) => {
  const reader = await station.call('POST', '/v1/admin/clients', { name: 'reader', kind: 'standalone', scopes: ['observe', 'submit'], profiles: ['fm_baseline'] });
  await page.goto(`${station.url}/#sign-in=${reader.secret}&to=find`);
  await ready(page, 'find');
  await expect(page.getByRole('button', { name: 'Check what I can receive' })).toBeDisabled();
  await expect(page.getByTestId('antenna').getByRole('button')).toHaveCount(0);
});

test('an antenna of fixed length, of which nobody knows the range', async ({ page, station }) => {
  await open(page, station, 'find');
  const mine = page.getByTestId('with-antenna');
  await page.getByLabel('Search').fill('AIS');
  await entry(page, 'ship-positions').getByRole('link').first().click();
  await expect(mine).toContainText('about 45 cm');
  await page.getByRole('link', { name: 'All kinds' }).click();
  const card = page.getByTestId('antenna');
  await card.getByRole('button', { name: 'Change' }).click();
  const box = page.getByRole('dialog');
  await box.getByLabel('Kind').selectOption('coiled');
  // Another kind is another antenna, so nothing of the old one is left to be saved by accident.
  await expect(box.getByLabel('Name')).toHaveValue('');
  await expect(box.getByLabel('From, MHz')).toHaveValue('');
  await box.getByLabel('Name').fill('Short coiled antenna');
  await box.getByRole('button', { name: 'Save' }).click();
  await expect(card).toContainText('Short coiled antenna');
  await expect(card).toContainText('Not known');
  await expect(card).toContainText('fixed length');
  await entry(page, 'ship-positions').getByRole('link').first().click();
  await expect(mine).toContainText('not known');
  await expect(mine).not.toContainText(' cm');
});

test('a general scan: what the check could not name, and any range of your own', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station, 'find');
  const card = page.getByTestId('anywhere');
  await expect(card).toContainText('Check first');
  await card.getByLabel('From, MHz').fill('380');
  await card.getByLabel('To, MHz').fill('700');
  await card.getByRole('button', { name: 'Look at this range' }).click();
  await expect(card).toContainText('At most 200 MHz');
  expect(await jobs(station)).toHaveLength(0);
  await card.getByLabel('To, MHz').fill('390');
  await card.getByRole('button', { name: 'Look at this range' }).click();
  await expect(card.getByRole('link', { name: 'Open the record' })).toBeVisible();
  await page.getByTestId('check').getByRole('button', { name: 'Check what I can receive' }).click();
  await expect(page.getByTestId('check')).toContainText(/Something stood out in/);
  await expect(card).not.toContainText('Check first');
  const [first, second] = (await jobs(station)).reverse();
  expect([first.profile_id, first.range, second.profile_id]).toEqual(['look-closer', { from_hz: 380e6, to_hz: 390e6 }, 'reception-check']);
});

test('looking closer at what the check could not name', async ({ page, station, traffic }) => {
  await station.idle();
  // The made-up air of the test station has a name for everything, so one signal loses its name here.
  await page.route(/\/v1\/observations\/[^/?]+$/, async (route) => {
    const answer = await route.fetch();
    const record = await answer.json();
    record.signals = [{ frequency_hz: 385_040_000, level_db: -40, above_noise_db: 31, type: 'unknown', title: 'Unknown signal', basis: 'band_plan' }, ...(record.signals || [])];
    await route.fulfill({ response: answer, json: record });
  });
  await open(page, station, 'find');
  await page.getByTestId('check').getByRole('button', { name: 'Check what I can receive' }).click();
  const card = page.getByTestId('anywhere');
  await expect(card).toContainText('1 signal without a name');
  await expect(card).toContainText('385.0 MHz');
  await card.getByRole('button', { name: 'Look closer' }).click();
  await expect(card.getByRole('link', { name: 'Open the record' })).toBeVisible();
  expect((await jobs(station))[0].range).toEqual({ from_hz: 380e6, to_hz: 390e6 });
});
