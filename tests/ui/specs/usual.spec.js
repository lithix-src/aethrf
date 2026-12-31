const { test, expect, open } = require('../fixture');

// Scenario BN on the page: the usual page shows what matters now, and someone changes it by hand.
test.use({ flags: ['-model=agent', '-aircraft'] });

const usual = (page) => page.getByTestId('usual-panel');
const panels = (page) => page.getByTestId('panel');
const tiles = (page) => page.getByTestId('tile');
const tile = (page, name) => page.locator(`[data-testid="tile"][data-tile="${name}"]`);
const names = (page) => tiles(page).evaluateAll((all) => all.sort((a, b) => a.style.order - b.style.order).map((t) => t.dataset.tile));
const grip = (page, name) => tile(page, name).getByRole('button', { name: /^Edit / });
const palette = (page) => page.getByTestId('palette');
const view = async (station) => (await station.call('GET', '/v1/dashboard')).view;
const commissioned = async (station) => (await station.call('GET', '/v1/jobs?limit=1000')).jobs.filter((j) => j.kind === 'commissioned');
const middle = async (el) => { const b = await el.boundingBox(); return [b.x + b.width / 2, b.y + b.height / 2]; };

// folded has the chat out of the way, so that every panel is on the screen for the mouse.
const folded = (page) => page.addInitScript(() => localStorage.setItem('aetherrf.chat', 'folded'));

async function drag(page, from, [x, y], { drop = true } = {}) {
  const [a, b] = await middle(from);
  await page.mouse.move(a, b);
  await page.mouse.down();
  await page.mouse.move(a + 12, b + 12, { steps: 3 });
  await page.mouse.move(x, y, { steps: 12 });
  if (drop) await page.mouse.up();
}

test('the usual page opens with the band, the situation and what is worth a look', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station);
  await expect(usual(page)).toHaveCount(3);
  expect(await names(page)).toEqual(['spectrum_focus', 'situation_board', 'live_tuner', 'band_context']);
  await expect(usual(page).nth(0).getByRole('listitem')).toHaveCount(5);
  await expect(usual(page).nth(1).getByRole('button', { name: 'Listen live' })).toBeVisible();
  const [chart, board] = await Promise.all([page.getByTestId('visuals').boundingBox(), usual(page).nth(0).boundingBox()]);
  expect(chart.x).toBeLessThan(board.x);
  expect(Math.abs(chart.y - board.y)).toBeLessThan(2);
  // Aircraft that said where they are come before the player, also on a page that is open.
  await station.call('POST', '/v1/jobs', { profile_id: 'find-aircraft-messages', start_within_seconds: 60 }, { key: 'planes-0001' });
  await expect.poll(() => names(page), { timeout: 30_000 }).toEqual(['spectrum_focus', 'situation_board', 'geo_map', 'band_context']);
  await expect(usual(page).nth(1)).toContainText('KLM');
});

test('a panel is dragged to another place, and one step takes it back', async ({ page, station, traffic }) => {
  await folded(page);
  await station.idle();
  await open(page, station);
  await expect(usual(page)).toHaveCount(3);
  const spectrum = await page.getByTestId('spectrum').elementHandle();
  await drag(page, grip(page, 'live_tuner'), await middle(page.getByTestId('spectrum')));
  await expect.poll(async () => (await view(station))?.panels.map((p) => p.panel)).toEqual(['live_tuner', 'spectrum_focus', 'situation_board', 'band_context']);
  const kept = await view(station);
  expect(kept.layout).toBe('free');
  expect(kept.by).toBe('owner');
  expect(kept.panels[1].width).toBeGreaterThan(kept.panels[0].width); // Each kept the size that it had.
  await expect(panels(page)).toHaveCount(3);
  expect(await names(page)).toEqual(['live_tuner', 'spectrum_focus', 'situation_board', 'band_context']);
  // The page's own spectrum is still itself, with what can be chosen in it.
  expect(await spectrum.evaluate((el) => el.isConnected)).toBe(true);
  await page.getByTestId('spectrum').click({ position: { x: 200, y: 90 } });

  await page.getByRole('button', { name: 'Previous view' }).click();
  await expect(usual(page)).toHaveCount(3);
  expect(await names(page)).toEqual(['spectrum_focus', 'situation_board', 'live_tuner', 'band_context']);
  expect(await commissioned(station)).toEqual([]);
});

test('Escape puts a panel back, and a click on the top of one moves nothing', async ({ page, station }) => {
  await folded(page);
  await station.idle();
  await open(page, station);
  await expect(usual(page)).toHaveCount(3);
  await drag(page, grip(page, 'live_tuner'), await middle(page.getByTestId('spectrum')), { drop: false });
  expect((await names(page))[0]).toBe('live_tuner');
  await page.keyboard.press('Escape');
  await page.mouse.up();
  expect(await names(page)).toEqual(['spectrum_focus', 'situation_board', 'live_tuner', 'band_context']);
  await tile(page, 'situation_board').getByRole('heading').click();
  await page.waitForTimeout(1200);
  expect(await view(station)).toBeUndefined();
  await expect(usual(page)).toHaveCount(3);
});

test('an edge is pulled, and what is in the panel uses the room', async ({ page, station }) => {
  await folded(page);
  await page.setViewportSize({ width: 1360, height: 1100 }); // Near the lower edge of the window the page would scroll along.
  await station.idle();
  await station.call('PUT', '/v1/dashboard/view', { layout: 'free', panels: [{ panel: 'spectrum_focus', frequency_hz: 98500000, width: 6, height: 5 }, { panel: 'situation_board', width: 6, height: 5 }] });
  await open(page, station);
  await expect(panels(page)).toHaveCount(2);
  const chart = tile(page, 'spectrum_focus').getByTestId('spectrum').locator('svg');
  await expect(chart).toBeVisible();
  const [was, line] = [await tile(page, 'spectrum_focus').boundingBox(), await chart.boundingBox()];
  await drag(page, tile(page, 'spectrum_focus').locator('.size.corner'), [was.x + was.width * 1.5, was.y + was.height + 220]);
  await expect.poll(async () => (await view(station)).panels[0]).toMatchObject({ width: 9, height: 8 });
  const now = await tile(page, 'spectrum_focus').boundingBox();
  expect(now.width).toBeGreaterThan(was.width * 1.4);
  expect(now.height).toBeGreaterThan(was.height + 180);
  await expect.poll(async () => (await chart.boundingBox()).height).toBeGreaterThan(line.height + 120);
  await expect.poll(async () => (await chart.boundingBox()).width).toBeGreaterThan(line.width + 100);
  await page.reload();
  await expect(panels(page)).toHaveCount(2);
  expect((await tile(page, 'spectrum_focus').boundingBox()).width).toBeCloseTo(now.width, 0);
});

test('a new panel is dragged from the list to its place, or pressed', async ({ page, station, traffic }) => {
  await folded(page);
  await station.idle();
  await open(page, station);
  await expect(usual(page)).toHaveCount(3);
  await page.getByRole('button', { name: 'Add a panel' }).click();
  await expect(palette(page).getByRole('button', { name: /^Add / })).toHaveCount(6);
  expect(await view(station)).toBeUndefined(); // Opening it changes nothing.
  await drag(page, palette(page).getByRole('button', { name: 'Add Map' }), await middle(tile(page, 'situation_board')));
  await expect.poll(() => names(page)).toEqual(['spectrum_focus', 'geo_map', 'situation_board', 'live_tuner', 'band_context']);
  await expect(tile(page, 'geo_map').getByTestId('panel')).toBeVisible();
  await palette(page).getByRole('button', { name: 'Add Waterfall' }).click();
  await expect.poll(async () => (await view(station)).panels.length).toBe(6);
  await expect(tile(page, 'waterfall_slice').getByTestId('waterfall')).toBeVisible();
  await expect(tile(page, 'waterfall_slice')).toBeInViewport();
  // Let go outside of the page, it is not added.
  await drag(page, palette(page).getByRole('button', { name: 'Add What changed' }), [60, 300]);
  await page.waitForTimeout(800);
  expect((await view(station)).panels).toHaveLength(6);
  await palette(page).getByRole('button', { name: 'Done' }).click();
  await expect(palette(page)).toHaveCount(0);
  await page.getByRole('button', { name: 'Reset view' }).click();
  await expect(usual(page)).toHaveCount(3);
  expect(await commissioned(station)).toEqual([]);
});

test('the keyboard does all of it', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  await expect(usual(page)).toHaveCount(3);
  await grip(page, 'live_tuner').focus();
  await page.keyboard.press('ArrowLeft');
  await expect(page.getByTestId('moved')).toContainText('2 of 4');
  await expect.poll(async () => (await view(station))?.panels.map((p) => p.panel)).toEqual(['spectrum_focus', 'live_tuner', 'situation_board', 'band_context']);
  await expect(grip(page, 'live_tuner')).toBeFocused();
  const before = (await view(station)).panels[1];
  await page.keyboard.press('Shift+ArrowRight');
  await page.keyboard.press('Shift+ArrowDown');
  await expect.poll(async () => (await view(station)).panels[1]).toMatchObject({ width: before.width + 1, height: before.height + 1 });
  await page.keyboard.press('Delete');
  await expect.poll(async () => (await view(station)).panels.map((p) => p.panel)).toEqual(['spectrum_focus', 'situation_board', 'band_context']);
});

test('the menu of a panel says what it shows, and changes it', async ({ page, station }) => {
  await station.idle();
  await station.call('PUT', '/v1/dashboard/view', { panels: [{ panel: 'geo_map' }, { panel: 'live_tuner', frequency_hz: 98500000 }] });
  await open(page, station);
  await expect(panels(page)).toHaveCount(2);
  await grip(page, 'geo_map').click();
  const menu = page.getByTestId('tile-menu');
  await menu.getByLabel('Shows').selectOption('Ships');
  await expect(tile(page, 'geo_map')).toContainText('Map of ships');
  await grip(page, 'live_tuner').click();
  // A frequency of one's own, and one that cannot be played says why and changes nothing.
  await menu.getByLabel('Shows').selectOption('Another frequency');
  await page.getByRole('dialog').getByLabel('Frequency in MHz').fill('162.55');
  await page.getByRole('dialog').getByRole('button', { name: 'Show it' }).click();
  await expect(tile(page, 'live_tuner')).toContainText('162.55');
  await grip(page, 'live_tuner').click();
  await menu.getByLabel('Shows').selectOption('Another frequency');
  await page.getByRole('dialog').getByLabel('Frequency in MHz').fill('1090');
  await page.getByRole('dialog').getByRole('button', { name: 'Show it' }).click();
  await expect(page.getByRole('alert')).toContainText('cannot be played');
  await expect(tile(page, 'live_tuner')).toContainText('162.55');
});

test('every panel says that it can be edited, on the usual page and on a saved one, and becomes another kind', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  await expect(usual(page)).toHaveCount(3);
  for (const one of await tiles(page).all()) await expect(one.getByRole('button', { name: /^Edit / })).toHaveText('Edit');
  await grip(page, 'situation_board').click();
  await page.getByTestId('tile-menu').getByLabel('Panel').selectOption('Map');
  await expect.poll(async () => (await view(station))?.panels.map((p) => p.panel)).toEqual(['spectrum_focus', 'geo_map', 'live_tuner', 'band_context']);
  await expect(page.getByTestId('arranged')).toContainText('Arranged by you');
  for (const one of await tiles(page).all()) await expect(one.getByRole('button', { name: /^Edit / })).toHaveText('Edit');
  await grip(page, 'geo_map').click();
  await page.getByTestId('tile-menu').getByLabel('Panel').selectOption('Waterfall');
  await expect(tile(page, 'waterfall_slice').getByTestId('waterfall')).toBeVisible();
  expect((await view(station)).panels).toHaveLength(4);
  expect(await commissioned(station)).toEqual([]);
});

test('a player goes on while panels move around it, and news waits for the hand', async ({ page, station }) => {
  await folded(page);
  await station.idle();
  await station.call('PUT', '/v1/dashboard/view', { panels: [{ panel: 'spectrum_focus', frequency_hz: 98500000 }, { panel: 'situation_board' }, { panel: 'live_tuner', frequency_hz: 98500000 }] });
  await open(page, station);
  await tile(page, 'live_tuner').getByRole('button', { name: 'Listen live' }).click();
  await expect(tile(page, 'live_tuner').getByTestId('listening')).toBeVisible();
  await page.evaluate(() => scrollTo(0, 0));
  const target = await middle(tile(page, 'situation_board').getByRole('heading'));
  await drag(page, grip(page, 'spectrum_focus'), target, { drop: false });
  const login = await station.call('POST', '/v1/admin/clients', { name: 'wall', kind: 'standalone', scopes: ['observe', 'arrange'], profiles: [] });
  await station.call('PUT', '/v1/dashboard/view', { panels: [{ panel: 'geo_map' }] }, { token: login.secret });
  await page.waitForTimeout(1500);
  await expect(tiles(page)).toHaveCount(3); // What is in the hand is not taken away.
  await page.mouse.up();
  await expect.poll(async () => (await view(station)).panels.length).toBe(3);
  await expect(tile(page, 'live_tuner').getByTestId('listening')).toBeVisible();
  await page.getByRole('button', { name: 'Stop live' }).click();
});

test('a login that may not arrange sees the usual page, and nothing to change it with', async ({ page, station }) => {
  await station.idle();
  const reader = await station.call('POST', '/v1/admin/clients', { name: 'reader', kind: 'standalone', scopes: ['observe'], profiles: [] });
  await page.goto(`${station.url}/#sign-in=${reader.secret}`);
  await expect(usual(page)).toHaveCount(3);
  await expect(page.getByRole('button', { name: 'Add a panel' })).toHaveCount(0);
  await expect(page.getByRole('button', { name: /^Edit / })).toHaveCount(0);
  await expect(page.locator('.size')).toHaveCount(0);
});

test.describe('on a phone', () => {
  test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true });

  test('a finger drags a panel by its grip, adds one, and removes one', async ({ page, station }) => {
    await station.idle();
    await station.call('PUT', '/v1/dashboard/view', { panels: [{ panel: 'situation_board' }, { panel: 'live_tuner', frequency_hz: 98500000 }] });
    await open(page, station);
    await expect(panels(page)).toHaveCount(2);
    await expect(tile(page, 'situation_board').getByRole('listitem')).toHaveCount(5);
    await expect(tile(page, 'live_tuner').getByRole('button', { name: 'Listen live' })).toBeVisible();
    await tile(page, 'live_tuner').scrollIntoViewIfNeeded();
    const touch = await page.context().newCDPSession(page);
    const send = (type, x, y) => touch.send('Input.dispatchTouchEvent', { type, touchPoints: type === 'touchEnd' ? [] : [{ x, y }] });
    const [x, y] = await middle(grip(page, 'live_tuner'));
    await send('touchStart', x, y);
    for (let i = 1; i <= 12; i++) await send('touchMove', x, y + ((160 - y) * i) / 12);
    // Held at the upper edge, the page moves along until the first place is there.
    await expect.poll(async () => (await names(page))[0]).toBe('live_tuner');
    await send('touchEnd');
    await expect.poll(async () => (await view(station)).panels.map((p) => p.panel)).toEqual(['live_tuner', 'situation_board']);

    await page.getByRole('button', { name: 'Add a panel' }).tap();
    await palette(page).getByRole('button', { name: 'Add Map' }).tap();
    await expect.poll(async () => (await view(station)).panels.length).toBe(3);
    await grip(page, 'situation_board').tap();
    await page.getByTestId('tile-menu').getByRole('button', { name: 'Remove this panel' }).tap();
    await expect.poll(() => names(page)).toEqual(['live_tuner', 'geo_map']);
    expect(await page.evaluate(() => document.documentElement.scrollWidth - innerWidth)).toBeLessThanOrEqual(0);
    const b = await grip(page, 'geo_map').boundingBox();
    expect(Math.min(b.width, b.height)).toBeGreaterThanOrEqual(40);
  });

  test('a tap right after a panel was dropped counts', async ({ page, station }) => {
    await station.idle();
    await station.call('PUT', '/v1/dashboard/view', { panels: [{ panel: 'situation_board' }, { panel: 'live_tuner', frequency_hz: 98500000 }] });
    await open(page, station);
    await expect(tile(page, 'live_tuner').getByRole('button', { name: 'Listen live' })).toBeVisible();
    const touch = await page.context().newCDPSession(page);
    const send = (type, x, y) => touch.send('Input.dispatchTouchEvent', { type, touchPoints: type === 'touchEnd' ? [] : [{ x, y }] });
    // Letting go while the finger still moves is no swipe, after which a browser swallows the next tap.
    for (const press of ['true', 'false', 'true']) {
      await page.evaluate(() => scrollTo({ top: 1e6, behavior: 'instant' }));
      const [last] = (await names(page)).slice(-1);
      await grip(page, last).scrollIntoViewIfNeeded();
      const [gx, gy] = await middle(grip(page, last));
      await send('touchStart', gx, gy);
      for (let i = 1; i <= 12; i++) await send('touchMove', gx, gy + ((160 - gy) * i) / 12);
      await expect.poll(async () => (await names(page))[0]).toBe(last);
      await send('touchEnd');
      await expect.poll(async () => (await view(station)).panels[0].panel).toBe(last);
      await page.getByRole('button', { name: 'Add a panel' }).tap();
      await expect(page.getByRole('button', { name: 'Add a panel' })).toHaveAttribute('aria-expanded', press, { timeout: 1000 });
    }
  });
});
