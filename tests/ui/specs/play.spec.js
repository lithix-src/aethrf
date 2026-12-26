const { test, expect, open, go, ready } = require('../fixture');

const jobs = async (station) => (await station.call('GET', '/v1/jobs?limit=1000')).jobs.filter((j) => j.kind === 'commissioned');
const entry = (page, id) => page.locator(`[data-testid="entry"][data-id="${id}"]`);
const openEntry = async (page, station, id) => {
  await page.goto(station.link(`find/${id}`));
  await ready(page, 'find');
};
const heard = async (page, mhz) => {
  await ready(page, 'live');
  await expect(page.getByTestId('listening')).toContainText(`${mhz} MHz`);
  await expect(page.getByTestId('listening').getByRole('button', { name: 'Sound off' })).toBeVisible(); // So it is on.
};

test('one click in the finder plays the strongest station', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station, 'find');
  await expect(entry(page, 'sensors-433').getByRole('button')).toHaveCount(0);
  expect(await jobs(station)).toHaveLength(0);
  await entry(page, 'fm-radio').getByRole('button', { name: 'Listen to 94.9 MHz' }).click();
  await heard(page, 94.9);
  expect(await jobs(station)).toHaveLength(1);
});

test('the finder looks for a station first when none is known', async ({ page, station, traffic }) => {
  await station.idle();
  await station.call('PUT', '/v1/admin/antenna', { name: 'Discone', from_hz: 25e6, to_hz: 1300e6 }); // So nothing counts as received.
  await openEntry(page, station, 'fm-radio');
  await expect(page.getByRole('button', { name: /^Listen to/ })).toHaveCount(0);
  await page.getByRole('button', { name: 'Find a station and play it' }).click();
  await heard(page, 94.9);
  expect((await jobs(station)).map((j) => j.profile_id).sort()).toEqual(['find-fm-radio', 'listen']);
});

test('no station found plays nothing, and says so', async ({ page, station, traffic }) => {
  await station.idle();
  await openEntry(page, station, 'weather-radio'); // The made-up past has none.
  await page.getByRole('button', { name: 'Find a station and play it' }).click();
  await expect(page.getByTestId('nothing-to-play')).toContainText('No station stood out');
  expect((await jobs(station)).map((j) => j.profile_id)).toEqual(['find-weather-radio']);
});

test('leaving while it looks plays nothing', async ({ page, station, traffic }) => {
  await station.idle();
  await station.call('PUT', '/v1/admin/antenna', { name: 'Discone', from_hz: 25e6, to_hz: 1300e6 });
  await openEntry(page, station, 'fm-radio');
  await page.getByRole('button', { name: 'Find a station and play it' }).click();
  await go(page, 'records');
  await expect.poll(async () => (await jobs(station)).map((j) => j.state)).toEqual(['succeeded']);
  await page.waitForTimeout(1500); // The page asks every second how a scan went.
  expect(await jobs(station)).toHaveLength(1);
});

test('a record plays each of its broadcasts now, and says why others stay silent', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station, 'records');
  await page.getByLabel('Type of signal').selectOption('wireless_sensor');
  await page.getByTestId('record').first().click();
  await ready(page, 'record');
  const list = page.getByTestId('signal-list');
  await expect(list).toContainText('no sound');
  await expect(list.getByRole('button', { name: /Listen/ })).toHaveCount(0);

  await go(page, 'records');
  await page.getByLabel('Type of signal').selectOption('fm_broadcast');
  await expect(page.getByTestId('record').first().getByRole('button', { name: 'Listen to 94.9 MHz now' })).toBeEnabled();
  await page.getByTestId('record').first().click();
  await ready(page, 'record');
  expect(await jobs(station)).toHaveLength(0);
  await list.getByRole('button', { name: 'Listen to 103.7 MHz now' }).click();
  await heard(page, 103.7);
});

test.describe('without a listening recipe', () => {
  test.use({ flags: ['--mute'] });
  test('the first click adds it and plays', async ({ page, station, traffic }) => {
    await station.idle();
    await openEntry(page, station, 'fm-radio');
    await expect(page.locator('main')).toContainText('adds a listening recipe');
    await page.getByRole('button', { name: 'Listen to 94.9 MHz' }).click();
    await heard(page, 94.9);
    const { profiles } = await station.call('GET', '/v1/profiles');
    expect(profiles.map((p) => p.id)).toContain('listen');
  });
});

// A grey button without a reason leaves people stuck, so this one always answers.
test('when it cannot listen, a click says why and what to do', async ({ page, station, traffic }) => {
  await station.idle();
  await station.call('POST', '/v1/admin/emergency-stop');
  await open(page, station, 'records');
  await page.getByLabel('Type of signal').selectOption('fm_broadcast');
  await page.getByTestId('record').first().getByRole('button', { name: /^Listen to/ }).click();
  await expect(page.getByTestId('cannot-listen')).toContainText('emergency stop is in force');
  await expect(page.getByTestId('cannot-listen')).toContainText('Release');
  await openEntry(page, station, 'fm-radio');
  await expect(page.locator('main')).toContainText('emergency stop is in force'); // Without a click.
  expect(await jobs(station)).toHaveLength(0);

  const reader = await station.call('POST', '/v1/admin/clients', { name: 'reader', kind: 'standalone', level: 'read' });
  await page.goto(`${station.url}/#sign-in=${reader.secret}&to=find/fm-radio`);
  await expect(page.locator('main')).toContainText('may not go live');
  await expect(page.locator('main')).toContainText('task ui');
});

test('after a fault, Listen tries again and says what is wrong', async ({ page, station, traffic }) => {
  await station.idle();
  await station.fail('device_not_found');
  await station.call('POST', '/v1/jobs', { profile_id: 'fm_baseline', start_within_seconds: 60 }, { key: 'break-it-01' });
  await expect.poll(async () => (await station.call('GET', '/v1/station')).receiver.state).toBe('error');
  await openEntry(page, station, 'fm-radio');
  await expect(page.locator('main')).toContainText('last attempt failed');
  await page.getByRole('button', { name: 'Listen to 94.9 MHz' }).click();
  await ready(page, 'live');
  await expect(page.locator('main')).toContainText('No HackRF found');
  await expect(page.locator('main')).toContainText('usb:attach');
  await station.heal();
  await openEntry(page, station, 'fm-radio');
  await page.getByRole('button', { name: 'Listen to 94.9 MHz' }).click();
  await heard(page, 94.9);
});
