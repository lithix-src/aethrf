const { test, expect, open, go, ready } = require('../fixture');

test.use({ launchOptions: { args: ['--autoplay-policy=user-gesture-required'] } });

const jobs = async (station) => (await station.call('GET', '/v1/jobs?limit=1000')).jobs.filter((j) => j.kind === 'commissioned');
const newest = async (station) => (await station.call('GET', '/v1/observations?limit=1')).observations[0];

// One click starts it, it goes on by itself, and one click ends it and keeps it.
test('going live from the station screen, and stopping', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station);
  await page.getByRole('button', { name: 'Go live' }).click();
  await ready(page, 'live');
  const bar = page.getByTestId('live-bar');
  await expect(bar.getByRole('status')).toHaveText('Live');
  await expect(page.getByTestId('live-view').getByTestId('spectrum').locator('path.line.latest')).toBeVisible();
  await expect(page.getByTestId('authority')).toContainText('Live: FM baseline');
  await expect(page.getByTestId('band')).toContainText('FM radio');

  // The line moves, and what was selected stays selected.
  const line = page.getByTestId('live-view').locator('path.line.latest');
  const first = await line.getAttribute('d');
  await expect.poll(() => line.getAttribute('d')).not.toBe(first);
  await page.getByTestId('live-signals').getByRole('button', { name: /^98\.5 MHz/ }).click();
  await expect(page.getByTestId('place')).toContainText('Probably: FM radio');
  await expect(page.getByRole('button', { name: 'Listen to 98.5 MHz' })).toBeEnabled();

  // It goes on while another screen is open, and there is a way back.
  await go(page, 'records');
  await page.getByRole('link', { name: 'Live: FM baseline' }).click();
  await ready(page, 'live');
  await expect(bar.getByRole('status')).toHaveText('Live');

  await bar.getByRole('button', { name: 'Stop' }).click();
  await expect(page.getByTestId('live-over')).toContainText('It was stopped, and what it measured is kept.');
  await page.getByRole('link', { name: 'Open the record' }).click();
  await expect(page.getByTestId('description')).toContainText('A live look at');
  await expect(page.getByTestId('provenance')).toContainText('Live view, until it was stopped');
  expect(await jobs(station)).toHaveLength(1);
});

test('listening, recording and playing it again', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station, 'live');
  expect(await jobs(station)).toHaveLength(0); // Opening the screen starts nothing.
  await page.getByTestId('tuner').getByRole('button', { name: '103.7' }).click();
  const card = page.getByTestId('listening');
  await expect(card).toContainText('103.7 MHz');
  await expect(card).toContainText('Station heard, in stereo');
  await expect(card.getByRole('button', { name: 'Sound off' })).toBeVisible(); // So it is on.

  await card.getByRole('button', { name: 'Record' }).click();
  await expect(card.getByTestId('recorded')).toContainText('2 s recorded');
  await page.getByTestId('live-bar').getByRole('button', { name: 'Stop' }).click();
  await page.getByRole('link', { name: 'Open the record' }).click();
  await ready(page, 'record');
  await expect(page.getByTestId('description')).toContainText('A recording of 103.7 MHz (FM radio)');

  const before = traffic.requests.length;
  await page.getByTestId('contents').getByRole('button', { name: /^Play/ }).click();
  const sound = page.getByTestId('recording').locator('audio');
  await expect.poll(() => sound.evaluate((a) => a.currentTime)).toBeGreaterThan(0.2);
  expect(await sound.evaluate((a) => a.duration)).toBeGreaterThan(1.5);
  expect(traffic.requests.slice(before).filter((r) => r.method !== 'GET')).toEqual([]);

  await go(page, 'records');
  await page.getByLabel('Contents').selectOption('audio');
  await expect(page.getByTestId('record')).toHaveCount(1);
  await expect(page.getByTestId('record')).toContainText('Sound of');
});

test('moving to another station keeps nothing that was not recorded', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station, 'live');
  const tuner = page.getByTestId('tuner');
  await tuner.getByRole('button', { name: '103.7' }).click();
  await expect(page.getByTestId('listening')).toContainText('Station heard');
  await tuner.getByLabel('Frequency in MHz').fill('162.55');
  await tuner.getByRole('button', { name: 'Listen' }).click();
  await expect(page.getByTestId('listening')).toContainText('162.55 MHz');
  await expect(page.getByTestId('listening')).toContainText('NOAA weather radio');
  // What is not public is refused before anything is asked.
  await tuner.getByLabel('Frequency in MHz').fill('121.5');
  await tuner.getByRole('button', { name: 'Listen' }).click();
  await expect(tuner).toContainText('Only FM radio');
  expect((await jobs(station)).map((j) => j.state).sort()).toEqual(['cancelled', 'running']);
});

test('a scan can only be looked at, and says why', async ({ page, station, traffic }) => {
  await open(page, station, 'records');
  await page.getByLabel('Type of signal').selectOption('fm_broadcast');
  await expect(page.getByTestId('record').first()).toContainText('FM radio');
  await expect(page.getByTestId('record').filter({ hasText: '433 MHz' })).toHaveCount(0);
  await page.getByTestId('record').first().click();
  await ready(page, 'record');
  const contents = page.getByTestId('contents');
  await expect(contents.getByTestId('description')).toContainText('A scan of the band');
  await expect(contents).toContainText('no sound');
  await expect(contents.getByTestId('signal-list')).toContainText('Likely, from the frequency alone');
  await expect(contents.getByTestId('offer').getByRole('button', { name: 'Listen to 94.9 MHz' })).toBeEnabled();
  expect(await jobs(station)).toHaveLength(0);

  await go(page, 'records');
  await page.getByLabel('Type of signal').selectOption('wireless_sensor');
  await page.getByTestId('record').first().click();
  await ready(page, 'record');
  await expect(contents.getByTestId('signal-list')).toContainText('can read its messages');
  await expect(contents.getByTestId('offer')).toHaveCount(0);
});

test.describe('with a short patience', () => {
  test.use({ flags: ['--unattended', '1s'] });
  test('closing the page ends the session, and the station keeps it', async ({ page, station, traffic }) => {
    await station.idle();
    await open(page, station);
    await page.getByRole('button', { name: 'Go live' }).click();
    await expect(page.getByTestId('live-bar').getByRole('status')).toHaveText('Live');
    await page.close();
    await expect.poll(async () => (await jobs(station))[0].reason).toBe('live_unattended');
    expect((await newest(station)).capture).toBe('live');
  });
});

test.describe('without a listening recipe', () => {
  test.use({ flags: ['--mute'] });
  test('the page offers to add one', async ({ page, station, traffic }) => {
    await open(page, station, 'live');
    await page.getByRole('button', { name: 'Add a listening recipe' }).click();
    await expect(page.getByTestId('tuner')).toBeVisible();
    await go(page, 'recipes');
    await expect(page.getByTestId('recipe').filter({ hasText: 'Listen to a broadcast' })).toContainText('Listen live');
    expect(await jobs(station)).toHaveLength(0);
  });
});
