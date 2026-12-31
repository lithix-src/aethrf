const { test, expect, open } = require('../fixture');

// WP7: one button for everything that can be received here. Scenario BS proves what the station does.
test.use({ flags: ['-television'] });

const begun = (traffic) => traffic.requests.filter((r) => r.method !== 'GET' && !/discussions|speech/.test(r.url));

test('one press on the first page looks for every kind, and says what arrives', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station);
  const here = page.getByTestId('refresh');
  await expect(here).toContainText('Not everything was looked at yet');
  expect(begun(traffic)).toHaveLength(0); // Opening the page and reading start nothing.
  await here.getByRole('button', { name: 'Refresh', exact: true }).click();
  await expect(here.getByTestId('round')).toContainText(/\d of 9 done/);
  await expect(here.getByRole('progressbar', { name: 'Looks done' })).toBeVisible();
  await expect(here.getByRole('button', { name: 'Refresh', exact: true })).toBeVisible({ timeout: 40_000 });
  await expect(here).toContainText(/Looked .* ago/);
  await expect(here.locator('.here [data-kind="television"]')).toHaveText('TV3');
  expect(begun(traffic).map((r) => new URL(r.url).pathname)).toEqual(['/v1/refresh']);
  await here.locator('.here [data-kind="television"]').click();
  await expect(page.getByTestId('screen-tuner').locator('.signals button')).toHaveCount(3);
});

test('a refresh can be stopped, and makes way for a channel', async ({ page, station }) => {
  await station.idle();
  await open(page, station, 'live');
  const here = page.getByTestId('refresh');
  await here.getByRole('button', { name: 'Refresh', exact: true }).click();
  await here.getByRole('button', { name: 'Stop looking' }).click();
  await expect(here).toContainText('The last refresh ended early. It was stopped on request.');
  await here.getByRole('button', { name: 'Refresh', exact: true }).click();
  await page.getByLabel('Television channel').fill('25');
  await page.getByTestId('screen-tuner').getByRole('button', { name: 'Watch', exact: true }).click();
  await expect(page.getByTestId('watching')).toContainText('9.1 MADE-UP');
  expect((await station.call('GET', '/v1/refresh')).round.state).toBe('waiting');
  await page.getByTestId('live-bar').getByRole('button', { name: /Stop/ }).first().click();
  await expect.poll(async () => (await station.call('GET', '/v1/refresh')).round.state, { timeout: 40_000 }).toBe('done');
});

test('an owner says how often, and that the station is somewhere else', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  const here = page.getByTestId('refresh');
  await expect(here).toContainText('does not look by itself');
  await here.getByText('Each kind, and how often').click();
  await here.getByRole('radio', { name: '3 h' }).check({ force: true });
  await expect(here).toContainText('looks by itself every 3 h');
  expect((await station.call('GET', '/v1/refresh')).every_seconds).toBe(10800);
  await here.getByRole('button', { name: 'We are somewhere else now' }).click();
  await page.getByRole('dialog').getByRole('button', { name: 'Yes, we are somewhere else' }).click();
  await expect.poll(async () => Boolean((await station.call('GET', '/v1/refresh')).moved_at)).toBe(true);
});

// What the station calls news is proven in scenario BS. Here it is what the page makes of it.
test('what is new comes first, with its reason and what to do', async ({ page, station }) => {
  await station.idle();
  const seen = { seen_at: new Date().toISOString(), observation_id: 'obs_1' };
  await page.route('**/v1/refresh', async (route) => {
    const answer = await (await route.fetch()).json();
    answer.news = [
      { ...seen, kind: 'television', state: 'new', title: 'Channel 25', why: 'It stands 30 dB above the noise in the newest look, and was in neither of the two before.', frequency_hz: 539e6, actions: ['watch', 'open_record'] },
      { ...seen, kind: 'aircraft', state: 'busier', title: 'Aircraft', why: '14 were heard in the newest look, and usually it is 5 in the same time.', now: 14, usual: 5, actions: ['show_map', 'open_record'] },
      { ...seen, kind: 'everything', state: 'busier', title: 'Marine radio <b>', why: '7 signals in the newest look, and usually it is 2.', now: 7, usual: 2, from_hz: 156.1e6, to_hz: 157.4e6, actions: ['look_closer', 'open_record'] },
    ];
    await route.fulfill({ json: answer });
  });
  await open(page, station);
  const news = page.getByTestId('refresh').getByTestId('news');
  await expect(news).toHaveCount(3);
  await expect(news.nth(1)).toBeVisible();
  await expect(news.nth(2)).toBeHidden(); // The first two are in sight, so that the panels stay in reach.
  await page.getByTestId('refresh').getByText('1 more').click();
  await expect(news.nth(0)).toContainText('Channel 25 New');
  await expect(news.nth(0).getByRole('button', { name: 'Watch' })).toBeVisible();
  await expect(news.nth(1)).toContainText('usually it is 5');
  await expect(news.nth(1).getByRole('link', { name: 'Show the map' })).toHaveAttribute('href', '#/map');
  await expect(news.nth(2)).toContainText('Marine radio <b>');
  await expect(news.nth(2).getByRole('button', { name: /Watch|Listen/ })).toHaveCount(0);
  const asked = page.waitForRequest((r) => r.method() === 'POST' && r.url().endsWith('/v1/jobs'));
  await news.nth(2).getByRole('button', { name: 'Look closer' }).click();
  expect((await asked).postDataJSON().range).toEqual({ from_hz: 151e6, to_hz: 163e6 });
  await expect(news.nth(2).getByTestId('outcome')).toContainText('Observation saved', { timeout: 20_000 });
});

test('a login that may only read sees how current it is, and no button', async ({ page, station }) => {
  await station.idle();
  const reader = await station.call('POST', '/v1/admin/clients', { name: 'reader', kind: 'standalone', level: 'read' });
  await page.goto(`${station.url}/#sign-in=${reader.secret}`);
  const here = page.getByTestId('refresh');
  await expect(here).toContainText('Not everything was looked at yet');
  await here.getByText('Each kind, and how often').click();
  await expect(here.getByRole('button')).toHaveCount(0);
  await expect(here.getByRole('radio')).toHaveCount(0);
});

test.describe('on a phone', () => {
  test.use({ viewport: { width: 360, height: 780 }, hasTouch: true });
  test('it fits, and its button is there without scrolling', async ({ page, station }) => {
    await station.idle();
    await open(page, station);
    const here = page.getByTestId('refresh');
    await expect(here.getByRole('button', { name: 'Refresh', exact: true })).toBeInViewport();
    await here.getByText('Each kind, and how often').click();
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
  });
});

test.describe('asked in the chat', () => {
  test.use({ flags: ['-television', '-model=agent'] });
  const ask = async (page, question) => {
    const turns = page.getByTestId('turn');
    const n = await turns.count();
    await page.getByRole('textbox', { name: 'Your question' }).fill(question);
    await page.getByRole('button', { name: 'Ask', exact: true }).click();
    await expect(turns).toHaveCount(n + 1);
    await expect(turns.last()).toHaveAttribute('data-state', 'answered');
  };

  test('“refresh” does what the button does, and “stop” ends it, also after a reload', async ({ page, station, traffic }) => {
    await station.idle();
    await open(page, station);
    await ask(page, 'refresh');
    const here = page.getByTestId('refresh');
    await expect(here.getByTestId('round')).toContainText(/\d of 9 done/);
    await expect(page.getByTestId('action')).toContainText('Here now');
    expect(begun(traffic).map((r) => new URL(r.url).pathname)).toEqual(['/v1/refresh']);
    // Someone else holds the radio, so that the rest waits for as long as this test needs.
    await station.call('POST', '/v1/jobs', { profile_id: 'fm_baseline', live: true, start_within_seconds: 60 }, { key: 'hold-the-radio' });
    await page.reload();
    await expect(here.getByRole('button', { name: 'Stop looking' })).toBeVisible();
    await ask(page, 'stop');
    await expect(here).toContainText('The last refresh ended early. It was stopped on request.');
  });

  test('without permission a button waits for a click', async ({ page, station, traffic }) => {
    await station.idle();
    await open(page, station);
    await page.getByRole('checkbox', { name: 'Let it start scans itself' }).uncheck();
    await ask(page, 'look again at everything');
    expect(begun(traffic)).toHaveLength(0);
    await page.getByTestId('action').getByRole('button', { name: 'Look again at everything' }).click();
    await expect(page.getByTestId('refresh').getByTestId('round')).toContainText(/\d of 9 done/);
  });
});
