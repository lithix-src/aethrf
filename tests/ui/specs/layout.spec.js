const { test, expect, open, ready } = require('../fixture');
const { faults } = require('../layout');

// Scenario AC: whatever the width of the window and of a panel, nothing lies on something else, nothing runs out of
// the window, and no text is squeezed into a column of words. Zooming in makes a window narrower in the same way.
const widths = [360, 480, 700, 820, 1001, 1100, 1280, 1536, 1920];
// With the scrollbars of a computer, which take room that a phone does not need.
test.use({ launchOptions: { ignoreDefaultArgs: ['--hide-scrollbars'] } });

const news = [
  { kind: 'fm_radio', state: 'new', title: '96.5 MHz', why: 'It stands 8 dB above the noise in the newest look, and was in neither of the two before.', frequency_hz: 96.5e6, actions: ['listen', 'open_record'] },
  { kind: 'everything', state: 'changed', title: 'Unknown signal at 1230.514413 MHz', why: 'New, on a frequency that the band table does not know. The station cannot tell what it is.', frequency_hz: 1230514413, actions: ['look_closer', 'open_record'] },
  { kind: 'television', state: 'new', title: 'Channel 25', why: 'It stands 30 dB above the noise in the newest look, and was in neither of the two before.', frequency_hz: 539e6, actions: ['watch', 'open_record'] },
];
async function withNews(page) {
  await page.route('**/v1/refresh', async (route) => {
    if (route.request().method() !== 'GET') return route.fallback();
    const answer = await (await route.fetch()).json();
    return route.fulfill({ json: { ...answer, news: news.map((n) => ({ ...n, seen_at: new Date().toISOString(), observation_id: 'obs_1' })) } });
  });
}

// everywhere measures what is on the page at each width.
async function everywhere(page, what, all = widths) {
  const wrong = [];
  for (const width of all) {
    await page.setViewportSize({ width, height: 900 });
    let now = [];
    await expect.poll(async () => { now = await faults(page); return now.length; }, { timeout: 1500 }).toBe(0).catch(() => {});
    if (now.length) wrong.push({ what, width, now });
  }
  return wrong;
}

test('the first page, with news and a busy receiver', async ({ page, station }) => {
  test.setTimeout(90_000);
  await station.idle();
  await withNews(page);
  await open(page, station);
  await expect(page.getByTestId('news')).toHaveCount(3);
  await page.getByTestId('refresh').locator('summary', { hasText: 'more' }).click();
  await page.getByTestId('refresh').locator('summary', { hasText: 'Each kind' }).click();
  expect(await everywhere(page, 'free')).toEqual([]);
  await page.getByRole('button', { name: 'Go live' }).click(); // Now the other buttons say that they would wait.
  await ready(page, 'live');
  await page.goto(`${station.url}/#/station`);
  await ready(page, 'station');
  await expect(page.getByTestId('refresh')).toContainText('This would wait its turn.');
  expect(await everywhere(page, 'busy')).toEqual([]);
});

test.describe('panels of every kind', () => {
  test.use({ flags: ['-model=agent', '-aircraft'] });
  const kinds = [{ panel: 'spectrum_focus' }, { panel: 'waterfall_slice' }, { panel: 'live_tuner', frequency_hz: 98500000 }, { panel: 'geo_map' }, { panel: 'band_context' }, { panel: 'situation_board' }];

  for (const [name, wide] of [['as narrow as they get', 3], ['of a third', 4], ['of a half', 6], ['of the whole width', 12]]) {
    test(name, async ({ page, station }) => {
      test.setTimeout(90_000);
      await station.idle();
      await station.call('POST', '/v1/jobs', { profile_id: 'find-aircraft-messages', start_within_seconds: 60 }, { key: 'planes-0001' });
      await expect.poll(async () => (await station.call('GET', '/v1/observations?profile_id=find-aircraft-messages')).observations.length).toBe(1);
      await station.call('PUT', '/v1/dashboard/view', { layout: 'free', panels: kinds.map((k) => ({ ...k, width: wide, height: 6 })) });
      await open(page, station);
      await expect(page.getByTestId('tile')).toHaveCount(6);
      await expect(page.locator('[data-tile="geo_map"]').getByRole('button', { name: /KLM/ }).first()).toBeAttached();
      expect(await everywhere(page, name, [360, 1001, 1100, 1280, 1536, 1920])).toEqual([]);
    });
  }

  test('and what the agent shows in the chat', async ({ page, station }) => {
    test.setTimeout(90_000);
    await station.idle();
    await open(page, station);
    for (const question of ['Show me the spectrum of 98.5 MHz', 'Show me the level of 98.5 for the last 6 hours', 'play 98.5']) {
      await page.getByRole('textbox', { name: 'Your question' }).fill(question);
      await page.getByRole('button', { name: 'Ask', exact: true }).click();
      await expect(page.getByTestId('turn').last()).toHaveAttribute('data-state', 'answered');
      await expect(page.getByTestId('turn').last().getByTestId('in-chat')).toBeVisible();
      expect(await everywhere(page, question, [360, 820, 1001, 1280, 1920])).toEqual([]);
    }
  });
});

const screens = ['signals', 'find', 'live', 'map', 'history', 'queue', 'records', 'recipes', 'agents', 'settings', 'settings/access', 'settings/models', 'settings/limits', 'settings/voice',
  'settings/remotes', 'settings/phone', 'settings/root', 'setup', 'health', 'plan', 'look?visual=map', 'look?frequency_hz=94900000', 'look?visual=activity&frequency_hz=98500000'];
for (const part of [0, 1, 2]) {
  test(`every other page, part ${part + 1}`, async ({ page, station }) => {
    test.setTimeout(120_000);
    await station.idle();
    await station.agent('run-1');
    await withNews(page);
    await open(page, station);
    const wrong = [];
    for (const where of screens.filter((_, i) => i % 3 === part)) {
      await page.goto(`${station.url}/#/${where}`);
      await ready(page, where.split(/[/?]/)[0]);
      wrong.push(...await everywhere(page, where));
    }
    expect(wrong).toEqual([]);
  });
}
