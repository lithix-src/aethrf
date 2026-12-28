const { test, expect, open, ready } = require('../fixture');

// WP15: television opens in a player for video, live and recorded.
test.use({ flags: ['-television'], launchOptions: { args: ['--autoplay-policy=user-gesture-required'] } });

const jobs = async (station) => (await station.call('GET', '/v1/jobs?limit=1000')).jobs.filter((j) => j.kind === 'commissioned');
const files = (traffic) => traffic.requests.filter((r) => /\/videos\/.*\/file$/.test(r.url));
const moves = async (video) => {
  const at = () => video.evaluate((v) => v.currentTime);
  const before = await at();
  await expect.poll(at, { timeout: 15_000 }).toBeGreaterThan(before + 0.5);
};

async function watch(page, channel = '25') {
  await page.getByLabel('Television channel').fill(channel);
  await page.getByTestId('screen-tuner').getByRole('button', { name: 'Watch' }).click();
  return page.getByTestId('watching');
}

test('watching live, choosing a program, recording it and playing it again', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station, 'live');
  expect(await jobs(station)).toHaveLength(0); // Opening the screen starts nothing.
  const card = await watch(page);
  await expect(card).toContainText('Channel 25 · 539 MHz');
  await expect(card).toContainText('9.1 MADE-UP');
  await expect(card).toContainText('1 program encrypted, and stays closed');
  const picture = card.getByTestId('live-video');
  await moves(picture);
  expect(await picture.evaluate((v) => [v.videoWidth, v.videoHeight, v.muted])).toEqual([640, 360, false]);
  await expect.poll(() => page.evaluate(() => navigator.mediaSession.metadata?.title)).toBe('9.1 MADE-UP');

  // Pausing leaves the station at work, and Play is back at this moment.
  await card.getByRole('button', { name: 'Pause' }).click();
  await expect(card.getByRole('button', { name: 'Play' })).toBeVisible();
  await expect(page.getByTestId('live-bar')).toContainText('Live');
  await card.getByRole('button', { name: 'Play' }).click();
  await moves(picture);

  await card.getByLabel('Program').selectOption({ label: '9.2 KIDS' });
  await expect(card.locator('.big')).toHaveText('9.2 KIDS');
  await moves(picture);
  await card.getByRole('button', { name: 'Record' }).click();
  await expect(card.getByTestId('recorded')).toContainText('3 s recorded');
  await page.getByTestId('live-bar').getByRole('button', { name: 'Stop' }).click();
  await page.getByRole('link', { name: 'Open the record' }).click();
  await ready(page, 'record');

  const player = page.getByTestId('video');
  await expect(player).toContainText('9.2 KIDS');
  await expect(page.getByTestId('programs')).toContainText('9.1 MADE-UP');
  expect(files(traffic)).toHaveLength(0); // Nothing is fetched before someone wants it.
  await player.getByLabel('Position').fill('1');
  await player.getByRole('button', { name: 'Play' }).click();
  const video = player.locator('video');
  await moves(video);
  await expect(player.getByRole('button', { name: 'Full screen' })).toBeVisible();
  const saved = page.waitForEvent('download');
  await player.getByRole('button', { name: 'Save' }).click();
  expect((await saved).suggestedFilename()).toMatch(/\.mp4$/);
  expect(files(traffic)).toHaveLength(1);
});

test('one link opens the player for a channel, and an empty channel says so', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station);
  await page.goto(`${station.url}/#/look?frequency_hz=539000000`);
  await ready(page, 'look');
  const look = page.getByTestId('look');
  expect(traffic.requests.filter((r) => r.method !== 'GET')).toEqual([]); // The link alone starts nothing.
  await look.getByRole('button', { name: 'Watch live' }).click();
  await moves(look.getByTestId('live-video'));
  await page.evaluate(() => { location.hash = '#/live'; });
  await ready(page, 'live');
  await moves(page.getByTestId('watching').getByTestId('live-video')); // It goes on in another place.

  const tuner = page.getByTestId('screen-tuner');
  await tuner.getByLabel('Television channel').fill('26');
  await tuner.getByRole('button', { name: 'Watch' }).click();
  await expect(page.getByTestId('watching')).toContainText('Nothing could be read on this channel');
  await expect(page.getByTestId('watching')).toContainText('That does not mean that there is none');
});

test.describe('on a phone', () => {
  test.use({ viewport: { width: 360, height: 740 }, hasTouch: true, isMobile: true });

  test('the picture fits', async ({ page, station }) => {
    await station.idle();
    await open(page, station, 'live');
    const card = await watch(page);
    await moves(card.getByTestId('live-video'));
    const box = await card.getByTestId('live-video').boundingBox();
    expect(box.width).toBeGreaterThan(280);
    expect(await page.evaluate(() => document.documentElement.scrollWidth - innerWidth)).toBeLessThanOrEqual(0);
  });
});

test.describe('without a radio that can', () => {
  test.use({ flags: [] });

  test('the page says why', async ({ page, station }) => {
    await open(page, station, 'live');
    await expect(page.getByTestId('screen-tuner')).toContainText('No radio of this station can receive television now');
  });
});

test.describe('asked of the local agent', () => {
  test.use({ flags: ['-model=agent', '-television'] });

  test('“watch channel 25” plays above the chat, and a recording opens in its player', async ({ page, station }) => {
    const ask = async (question) => {
      await page.getByRole('textbox', { name: 'Your question' }).fill(question);
      await page.getByRole('button', { name: 'Ask', exact: true }).click();
      await expect(page.getByTestId('turn').last()).toHaveAttribute('data-state', 'answered');
    };
    await station.idle();
    await open(page, station);
    await ask('watch channel 25');
    const card = page.getByTestId('on-air').getByTestId('watching');
    await expect(card).toContainText('9.1 MADE-UP');
    await moves(card.getByTestId('live-video'));
    expect(await card.getByTestId('live-video').evaluate((v) => v.muted)).toBe(false);
    await expect(page.getByTestId('shown')).toContainText('Watch television channel 25');
    await card.getByLabel('Program').selectOption({ label: '9.2 KIDS' });
    await expect(card.locator('.big')).toHaveText('9.2 KIDS');
    await expect(page).toHaveURL(/station$/);
    await card.getByRole('button', { name: 'Record' }).click();
    await expect(card.getByTestId('recorded')).toContainText('3 s recorded');
    await ask('stop');
    await expect(page.getByTestId('live-over')).toBeVisible();
    await ask('play the last recording');
    const recorded = page.getByTestId('recorded-video');
    await expect(recorded).toContainText('9.2 KIDS');
    await moves(recorded.locator('video'));
  });
});
