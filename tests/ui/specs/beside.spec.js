const { test, expect, open, ready } = require('../fixture');

// BE: broadcasts that lie close together play at the same time, and one of them is heard.
test.use({ flags: ['-television'] });

const jobs = async (station, state) => (await station.call('GET', '/v1/jobs?limit=1000')).jobs.filter((j) => j.kind === 'commissioned' && (!state || j.state === state));

async function listen(page, mhz) {
  await page.getByTestId('tuner').getByLabel('Frequency in MHz').fill(mhz);
  await page.getByTestId('tuner').getByRole('button', { name: 'Listen' }).click();
  await expect(page.getByTestId('listening')).toContainText(`${mhz} MHz`);
}

async function add(page, mhz) {
  const card = page.getByTestId('at-once');
  await card.getByLabel('Add a frequency in MHz').fill(mhz);
  await card.getByRole('button', { name: 'Add', exact: true }).click();
  return card;
}

test('two stations play, one is heard, and each ends alone', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station, 'live');
  await listen(page, '98.5');
  await expect(page.getByTestId('at-once')).toContainText('Add a station between');
  expect(await jobs(station)).toHaveLength(1); // Showing the card starts nothing.
  const card = await add(page, '97.1');
  const other = card.getByTestId('beside');
  await expect(other).toContainText('97.1 MHz');
  await expect(other).toContainText(/Received|static/);
  const running = await jobs(station, 'running');
  expect(running).toHaveLength(2);
  expect(new Set(running.map((j) => j.reception_id)).size).toBe(1);
  expect(running[0].reception_id).toMatch(/^rcp_/);
  await expect(page.getByTestId('authority')).toContainText('Receiver at work');
  await expect(page.getByTestId('authority')).toContainText('2 broadcasts');

  // They change places, and neither is started again.
  await other.getByRole('button', { name: /^Hear this one/ }).click();
  await expect(page.getByTestId('listening')).toContainText('97.1 MHz');
  await expect(other).toContainText('98.5 MHz');
  await expect(page.getByTestId('live-bar')).toContainText('Live');
  expect(await jobs(station)).toHaveLength(2);

  // A page that is loaded again finds both.
  await page.reload();
  await ready(page, 'live');
  await expect(page.getByTestId('beside')).toHaveCount(1);
  expect(await jobs(station, 'running')).toHaveLength(2);

  await page.getByTestId('beside').getByRole('button', { name: /^Stop/ }).click();
  await expect(page.getByTestId('beside')).toHaveCount(0);
  await expect(page.getByTestId('listening')).toBeVisible();
  expect(await jobs(station, 'running')).toHaveLength(1);
  expect(traffic.requests.filter((r) => r.url.endsWith('/v1/jobs') && r.method === 'POST')).toHaveLength(2);
});

test('what does not fit says why, and disturbs nothing', async ({ page, station }) => {
  await station.idle();
  await open(page, station, 'live');
  await listen(page, '98.5');
  const card = page.getByTestId('at-once');
  const field = card.getByLabel('Add a frequency in MHz');
  await field.evaluate((el) => el.form.setAttribute('novalidate', ''));
  await add(page, '107.1');
  await expect(card.getByRole('alert')).not.toBeEmpty();
  await expect(page.getByTestId('beside')).toHaveCount(0);
  expect(await jobs(station)).toHaveLength(1);
  await expect(page.getByTestId('live-bar')).toContainText('Live');
});

test('when the main one is stopped, the other takes its place', async ({ page, station }) => {
  await station.idle();
  await open(page, station, 'live');
  await listen(page, '98.5');
  await add(page, '97.1');
  await expect(page.getByTestId('beside')).toContainText(/Received|static/);
  await page.getByTestId('live-bar').getByRole('button', { name: 'Stop' }).click();
  await expect(page.getByTestId('listening')).toContainText('97.1 MHz');
  await expect(page.getByTestId('at-once')).toContainText('saved under Records');
  await expect(page.getByTestId('beside')).toHaveCount(0);
  expect(await jobs(station, 'succeeded')).toHaveLength(1);
  await page.getByTestId('live-bar').getByRole('button', { name: 'Stop' }).click();
  await expect(page.getByTestId('live-over')).toBeVisible();
  await expect.poll(async () => (await jobs(station, 'running')).length).toBe(0);
});

test('another station far away replaces all of them', async ({ page, station }) => {
  await station.idle();
  await open(page, station, 'live');
  await listen(page, '98.5');
  await add(page, '97.1');
  await expect(page.getByTestId('beside')).toContainText(/Received|static/);
  await page.getByTestId('tuner').getByLabel('Frequency in MHz').fill('162.4');
  await page.getByTestId('tuner').getByRole('button', { name: 'Listen' }).click();
  await expect(page.getByTestId('listening')).toContainText('162.4 MHz');
  await expect(page.getByTestId('live-bar').getByRole('status')).toHaveText('Live');
  await expect(page.getByTestId('beside')).toHaveCount(0);
  expect(await jobs(station, 'running')).toHaveLength(1);
});

for (const [name, viewport] of [['a computer', { width: 1360, height: 900 }], ['a phone', { width: 360, height: 740 }]]) {
  test.describe(`on ${name}`, () => {
    test.use({ viewport });
    test('two programs of a channel, the small one without sound', async ({ page, station }) => {
      await station.idle();
      await open(page, station, 'live');
      await page.getByLabel('Television channel').fill('25');
      await page.getByTestId('screen-tuner').getByRole('button', { name: 'Watch' }).click();
      await page.getByTestId('at-once').getByRole('button', { name: '9.2 KIDS' }).click();
      const other = page.getByTestId('beside');
      await expect(other).toContainText('9.2 KIDS');
      const small = other.getByTestId('small-video');
      await expect.poll(() => small.evaluate((v) => v.currentTime), { timeout: 15_000 }).toBeGreaterThan(0.5);
      expect(await small.evaluate((v) => v.muted)).toBe(true);
      expect(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth)).toBe(true);
      await other.getByRole('button', { name: /^Make it large/ }).click();
      await expect(page.getByTestId('watching').locator('.big')).toHaveText('9.2 KIDS');
      await expect(other).toContainText('9.1 MADE-UP');
      const large = page.getByTestId('live-video');
      await expect.poll(() => large.evaluate((v) => v.currentTime), { timeout: 15_000 }).toBeGreaterThan(0.5);
      expect(await large.evaluate((v) => v.muted)).toBe(false);
      expect(await jobs(station, 'running')).toHaveLength(2);
    });
  });
}

async function watch25(page, station) {
  await station.idle();
  await open(page, station, 'live');
  await page.getByLabel('Television channel').fill('25');
  await page.getByTestId('screen-tuner').getByRole('button', { name: 'Watch' }).click();
  await expect(page.getByTestId('watching')).toContainText('Station received');
}

test('the channel beside it, and the moment that it costs', async ({ page, station }) => {
  await watch25(page, station);
  const card = page.getByTestId('at-once');
  await expect(card).toContainText('stops for about a second');
  await expect(card.getByRole('button', { name: 'Channel 24' })).toBeVisible();
  await card.getByRole('button', { name: 'Channel 26' }).click();
  const other = page.getByTestId('beside');
  await expect(other).toContainText('Channel 26');
  await expect(page.getByTestId('watching')).toContainText('The radio was tuned anew once');
  await expect(card).not.toContainText('Add the channel beside it'); // Two are all that fit.
  expect((await jobs(station, 'running')).map((j) => Boolean(j.make_room)).sort()).toEqual([false, true]);
  await card.getByRole('button', { name: /9\.2 KIDS/ }).click();
  await expect(other).toHaveCount(2);
  expect(await jobs(station, 'running')).toHaveLength(3);
});

test.describe('a computer that is too slow for two', () => {
  test.use({ flags: ['-television', '-behind'] });
  test('names the one that was added last, and stops it on request', async ({ page, station }) => {
    await station.idle();
    await open(page, station, 'live');
    await page.getByLabel('Television channel').fill('25');
    await page.getByTestId('screen-tuner').getByRole('button', { name: 'Watch' }).click();
    const card = page.getByTestId('at-once');
    await card.getByRole('button', { name: 'Channel 26' }).click();
    await expect(card).toContainText('This computer cannot keep up with all of them');
    await card.getByRole('button', { name: 'Stop Channel 26, added last' }).click();
    await expect(page.getByTestId('beside')).toHaveCount(0);
    await expect(card).not.toContainText('with all of them');
    expect(await jobs(station, 'running')).toHaveLength(1);
  });
});
