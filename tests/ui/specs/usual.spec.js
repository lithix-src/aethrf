const { test, expect, open } = require('../fixture');

// Scenario BN on the page: the usual page shows what matters now, and someone changes it by hand.
test.use({ flags: ['-model=agent', '-aircraft'] });

const usual = (page) => page.getByTestId('usual-panel');
const panels = (page) => page.getByTestId('panel');
const names = (all) => all.evaluateAll((some) => some.map((p) => p.dataset.panel));
const editor = (page) => page.getByTestId('editor');
const layouts = (page) => editor(page).getByRole('radiogroup', { name: 'Layout' });
const place = (page, n) => editor(page).getByTestId('place-of').nth(n - 1);

test('the usual page opens with the band, the situation and what is worth a look', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station);
  await expect(usual(page)).toHaveCount(2);
  expect(await names(usual(page))).toEqual(['situation_board', 'live_tuner']);
  await expect(usual(page).nth(0).getByRole('listitem')).toHaveCount(5);
  await expect(usual(page).nth(1).getByRole('button', { name: 'Listen live' })).toBeVisible();
  const [chart, board] = await Promise.all([page.getByTestId('visuals').boundingBox(), usual(page).nth(0).boundingBox()]);
  expect(chart.x).toBeLessThan(board.x);
  expect(Math.abs(chart.y - board.y)).toBeLessThan(2);
  // Aircraft that said where they are come before the player, also on a page that is open.
  await station.call('POST', '/v1/jobs', { profile_id: 'find-aircraft-messages', start_within_seconds: 60 }, { key: 'planes-0001' });
  await expect.poll(() => names(usual(page)), { timeout: 30_000 }).toEqual(['situation_board', 'geo_map']);
  await expect(usual(page).nth(1)).toContainText('KLM');
});

test('someone changes the page by hand: layout, place, order, more and less', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station);
  await page.getByRole('button', { name: 'Change this page' }).click();
  await expect(editor(page).getByTestId('place-of')).toHaveCount(3);
  await expect(layouts(page).getByLabel('A large one and two')).toBeChecked();
  expect((await station.call('GET', '/v1/dashboard')).view).toBeUndefined(); // Opening it changes nothing.
  await layouts(page).getByLabel('Three alike').check({ force: true });
  await expect(panels(page)).toHaveCount(3);
  expect(await names(panels(page))).toEqual(['spectrum_focus', 'situation_board', 'live_tuner']);

  await place(page, 1).getByLabel('Place 1').selectOption('Map');
  await expect.poll(() => names(panels(page))).toEqual(['geo_map', 'situation_board', 'live_tuner']);
  await place(page, 1).getByLabel('Shows').selectOption('Ships');
  await expect(panels(page).nth(0)).toContainText('Map of ships');
  await place(page, 1).getByRole('button', { name: 'Move Map to place 2' }).click();
  await expect.poll(() => names(panels(page))).toEqual(['situation_board', 'geo_map', 'live_tuner']);
  await place(page, 1).getByRole('button', { name: 'Remove Situation board' }).click();
  await expect.poll(() => names(panels(page))).toEqual(['geo_map', 'live_tuner']);
  await editor(page).getByRole('button', { name: 'Add a panel' }).click();
  await expect(panels(page)).toHaveCount(3);

  // A frequency of one's own, and one that cannot be played says why and changes nothing.
  await place(page, 2).getByLabel('Shows').selectOption('Another frequency');
  await page.getByRole('dialog').getByLabel('Frequency in MHz').fill('162.55');
  await page.getByRole('dialog').getByRole('button', { name: 'Show it' }).click();
  await expect(panels(page).nth(1)).toContainText('162.55');
  await place(page, 2).getByLabel('Shows').selectOption('Another frequency');
  await page.getByRole('dialog').getByLabel('Frequency in MHz').fill('1090');
  await page.getByRole('dialog').getByRole('button', { name: 'Show it' }).click();
  await expect(page.getByRole('alert')).toContainText('cannot be played');
  await expect(panels(page).nth(1)).toContainText('162.55');

  await editor(page).getByRole('button', { name: 'Done' }).click();
  await expect(editor(page)).toHaveCount(0);
  await page.getByRole('button', { name: 'Reset view' }).click();
  await expect(usual(page)).toHaveCount(2);
  expect((await station.call('GET', '/v1/jobs?limit=1000')).jobs.filter((j) => j.kind === 'commissioned')).toEqual([]);
});

test('a list that is open stays open when a new scan arrives, and a panel that stays keeps going', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  await page.getByRole('button', { name: 'Change this page' }).click();
  await layouts(page).getByLabel('Three alike').check({ force: true });
  await expect(panels(page)).toHaveCount(3);
  await panels(page).nth(2).getByRole('button', { name: 'Listen live' }).click();
  await expect(panels(page).nth(2).getByTestId('listening')).toBeVisible();
  const field = await place(page, 1).getByLabel('Place 1').elementHandle();
  await place(page, 1).getByRole('button', { name: 'Remove Spectrum' }).click();
  await expect(panels(page)).toHaveCount(2);
  await expect(panels(page).nth(1).getByTestId('listening')).toBeVisible();
  expect(await field.evaluate((el) => el.isConnected)).toBe(false);
  await page.getByRole('button', { name: 'Stop live' }).click();
  await expect(panels(page).nth(1).getByRole('button', { name: 'Listen live' })).toBeVisible();
  const kept = await place(page, 1).getByLabel('Place 1').elementHandle();
  const { observations: [before] } = await station.call('GET', '/v1/observations?limit=1&profile_id=fm_baseline');
  await station.call('POST', '/v1/jobs', { profile_id: 'fm_baseline', start_within_seconds: 60 }, { key: 'one-more-1' });
  await expect.poll(async () => (await station.call('GET', '/v1/observations?limit=1&profile_id=fm_baseline')).observations[0].id, { timeout: 20_000 }).not.toBe(before.id);
  await expect(page.getByTestId('authority')).toContainText('Receiver free');
  await page.waitForTimeout(1500); // The page has asked the station since then.
  expect(await kept.evaluate((el) => el.isConnected)).toBe(true);
});

test('a login that may not arrange sees the usual page, and nothing to change it with', async ({ page, station }) => {
  await station.idle();
  const reader = await station.call('POST', '/v1/admin/clients', { name: 'reader', kind: 'standalone', scopes: ['observe'], profiles: [] });
  await page.goto(`${station.url}/#sign-in=${reader.secret}`);
  await expect(usual(page)).toHaveCount(2);
  await expect(page.getByRole('button', { name: 'Change this page' })).toHaveCount(0);
});

test.describe('on a phone', () => {
  test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true });

  test('the page can be changed with a finger, and fits', async ({ page, station }) => {
    await station.idle();
    await open(page, station);
    await page.getByRole('button', { name: 'Change this page' }).tap();
    await place(page, 3).getByRole('button', { name: 'Remove Player' }).tap();
    await expect(panels(page)).toHaveCount(2);
    expect(await page.evaluate(() => document.documentElement.scrollWidth - innerWidth)).toBeLessThanOrEqual(0);
    for (const one of await editor(page).getByRole('button').all()) expect((await one.boundingBox()).height).toBeGreaterThanOrEqual(39);
  });
});
