const { test, expect, open, ready } = require('../fixture');

// WP15: sound opens in a player with the controls that everybody knows.
const lock = (page) => page.evaluate(() => { const m = navigator.mediaSession; return m.metadata && { title: m.metadata.title, artist: m.metadata.artist, state: m.playbackState }; });
const sounds = (traffic) => traffic.requests.filter((r) => /\/recordings\/.*\/audio$/.test(r.url));

// record keeps some seconds of 103.7 MHz, over the API.
async function record(station, seconds = 5) {
  await station.idle();
  const job = await station.call('POST', '/v1/jobs', { profile_id: 'listen', tune: { frequency_hz: 103_700_000, seconds }, start_within_seconds: 60 }, { key: `rec-${Date.now()}` });
  let done;
  await expect.poll(async () => { done = await station.call('GET', `/v1/jobs/${job.id}`); return done.state; }, { timeout: 25_000 }).toBe('succeeded');
  return done.observation_id;
}

const openRecord = async (page, station, id) => {
  await page.goto(station.link(`record/${id}`));
  await ready(page, 'record');
};

const listen = async (page, station) => {
  await open(page, station, 'live');
  await page.getByTestId('tuner').getByRole('button', { name: '103.7' }).click();
  const card = page.getByTestId('listening');
  await expect(card.getByRole('button', { name: 'Sound off' })).toBeVisible();
  return card;
};

test('a recording has play and pause, a timeline, the volume and a file to save', async ({ page, station, traffic }) => {
  const id = await record(station);
  await openRecord(page, station, id);
  const player = page.getByTestId('recording');
  const at = player.getByLabel('Position');
  await expect(player).toContainText('0:00');
  await expect(player).toContainText('0:05');
  expect(sounds(traffic)).toHaveLength(0); // Nothing is fetched before someone wants it.

  // A place chosen before it plays is where it starts.
  await at.fill('3');
  await expect(player).toContainText('0:03');
  await player.getByRole('button', { name: 'Play' }).click();
  await expect(player.getByRole('button', { name: 'Pause' })).toBeVisible();
  const audio = player.locator('audio');
  await expect.poll(() => audio.evaluate((a) => a.currentTime)).toBeGreaterThan(3);
  await expect.poll(() => lock(page)).toMatchObject({ title: 'KEXP-FM', state: 'playing' });
  await player.getByRole('button', { name: 'Pause' }).click();
  expect(await audio.evaluate((a) => a.paused)).toBe(true);
  await expect.poll(() => lock(page)).toMatchObject({ state: 'paused' });

  await player.getByLabel('Volume').fill('30');
  expect(await audio.evaluate((a) => a.volume)).toBeCloseTo(0.3);
  // At its end it starts over with the next click.
  await at.fill('4.8');
  await player.getByRole('button', { name: 'Play' }).click();
  await expect.poll(() => audio.evaluate((a) => a.ended)).toBe(true);
  await player.getByRole('button', { name: 'Play' }).click();
  await expect.poll(() => audio.evaluate((a) => a.currentTime)).toBeLessThan(3);

  const saved = page.waitForEvent('download');
  await player.getByRole('button', { name: 'Save' }).click();
  expect((await saved).suggestedFilename()).toMatch(/\.wav$/);
  expect(sounds(traffic)).toHaveLength(1);
});

test('live sound can be paused while the station goes on, and names the station and the song', async ({ page, station }) => {
  await station.idle();
  const card = await listen(page, station);
  await expect(card).toContainText('Live');
  await expect.poll(() => lock(page)).toMatchObject({ title: 'KEXP-FM', artist: 'Blue Train by John Coltrane', state: 'playing' });
  await card.getByRole('button', { name: 'Sound off' }).click();
  await expect(card.getByRole('button', { name: 'Turn sound on' })).toBeVisible();
  await expect(card).toContainText('The station goes on listening');
  await expect.poll(() => lock(page)).toMatchObject({ state: 'paused' });
  await expect(page.getByTestId('live-bar')).toContainText('Live');
  await card.getByRole('button', { name: 'Turn sound on' }).click();
  await expect(card.getByRole('button', { name: 'Sound off' })).toBeVisible();

  // Recording counts seconds, which must not take the volume out of someone's hand.
  const volume = await card.getByLabel('Volume').elementHandle();
  await card.getByRole('button', { name: 'Record' }).click();
  const button = await card.getByRole('button', { name: 'Stop recording' }).elementHandle();
  await expect(card.getByTestId('recorded')).toContainText('3 s recorded');
  expect(await volume.evaluate((el) => el.isConnected)).toBe(true);
  expect(await button.evaluate((el) => el.isConnected)).toBe(true);
});

test('only one thing plays at a time', async ({ page, station }) => {
  const id = await record(station);
  await listen(page, station);
  await page.evaluate((to) => { location.hash = to; }, `#/record/${id}`);
  await ready(page, 'record');
  await page.getByTestId('recording').getByRole('button', { name: 'Play' }).click();
  await expect(page.getByTestId('recording').getByRole('button', { name: 'Pause' })).toBeVisible();
  await page.evaluate(() => { location.hash = '#/live'; });
  await ready(page, 'live');
  await expect(page.getByTestId('listening').getByRole('button', { name: 'Turn sound on' })).toBeVisible();
  await expect.poll(() => lock(page)).toBeNull(); // Leaving a page ends its recording.
});

test('a recording is not cut off by live sound that only just began', async ({ page, station }) => {
  const id = await record(station);
  let arrives;
  const held = new Promise((done) => { arrives = done; });
  await page.route('**/v1/jobs/*/live', async (route) => { await held; await route.continue(); });
  await listen(page, station); // The sound is on, and the station has not said anything yet.
  await page.evaluate((to) => { location.hash = to; }, `#/record/${id}`);
  await ready(page, 'record');
  const player = page.getByTestId('recording');
  await player.getByRole('button', { name: 'Play' }).click();
  await expect(player.getByRole('button', { name: 'Pause' })).toBeVisible();
  arrives();
  await page.evaluate(() => { location.hash = '#/live'; });
  await ready(page, 'live');
  await expect(page.getByTestId('listening')).toContainText('Station heard');
  await expect(page.getByTestId('listening').getByRole('button', { name: 'Turn sound on' })).toBeVisible();
});

test('one link opens the player for a frequency: to listen now, then live, then the recording', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station);
  const go = async (query) => { await page.goto(`${station.url}/#/look?${query}`); await ready(page, 'look'); };
  await go('visual=sound&frequency_hz=103700000');
  const look = page.getByTestId('look');
  expect(traffic.requests.filter((r) => r.method !== 'GET')).toEqual([]); // The link alone starts nothing.
  await look.getByRole('button', { name: 'Listen live' }).click();
  await ready(page, 'live');
  await expect(page.getByTestId('listening')).toContainText('Station heard');
  await go('visual=sound&frequency_hz=103700000');
  await expect(look.getByTestId('listening').getByRole('button', { name: 'Sound off' })).toBeVisible();
  await look.getByTestId('listening').getByRole('button', { name: 'Record' }).click();
  await expect(look.getByTestId('recorded')).toContainText('2 s recorded');
  await page.goto(`${station.url}/#/live`);
  await page.getByTestId('live-bar').getByRole('button', { name: 'Stop' }).click();
  await expect(page.getByTestId('live-over')).toBeVisible();
  await go('visual=sound&frequency_hz=103700000');
  await expect(look.getByTestId('recording').getByRole('button', { name: 'Play' })).toBeVisible();
  await expect(look.getByRole('button', { name: 'Listen live' })).toBeVisible();
});

test.describe('on a phone', () => {
  test.use({ viewport: { width: 360, height: 740 }, hasTouch: true, isMobile: true });

  test('the player fits, and a finger can hit its button', async ({ page, station }) => {
    const id = await record(station);
    for (const visit of [() => openRecord(page, station, id), () => open(page, station, 'records')]) {
      await visit();
      const player = page.getByTestId('recording').first();
      const box = await player.getByRole('button', { name: 'Play' }).boundingBox();
      expect(Math.min(box.width, box.height)).toBeGreaterThanOrEqual(44);
      expect(await page.evaluate(() => document.documentElement.scrollWidth - innerWidth)).toBeLessThanOrEqual(0);
    }
    await page.getByTestId('recording').first().getByRole('button', { name: 'Play' }).tap();
    await expect(page.getByTestId('recording').first().getByRole('button', { name: 'Pause' })).toBeVisible();
    await expect(page).toHaveURL(/records/);
  });
});
