const { test, expect, open, ready } = require('../fixture');

// The frame around every page, and what the blocks in it say about themselves (WP19, the look).
const color = (el, what) => el.evaluate((node, name) => getComputedStyle(node)[name], what);
const word = (el) => el.evaluate((node) => getComputedStyle(node, '::before').content.replaceAll('"', ''));
const amber = 'rgb(245, 158, 11)';

test('the menu is in three groups, on a computer and on a phone', async ({ page, station }) => {
  await open(page, station);
  const nav = page.getByRole('navigation', { name: 'Screens' });
  const names = async (group) => (await nav.getByRole('group', { name: group }).getByRole('link').allInnerTexts()).map((t) => t.trim());
  for (const [width, height] of [[1360, 900], [390, 844]]) {
    await page.setViewportSize({ width, height });
    if (width < 1101) await page.getByRole('button', { name: 'Menu' }).click();
    expect(await names('Now')).toEqual(['Station', 'Find', 'Live', 'Map']);
    expect(await names('Kept')).toEqual(['History', 'Queue', 'Records']);
    expect(await names('Set up')).toEqual(['Recipes', 'Agents', 'Settings']);
    // The page that is open can be told apart, and read.
    const here = nav.getByRole('link', { name: 'Station', exact: true });
    expect(await color(here, 'backgroundColor')).toBe('rgb(190, 246, 132)');
    expect(await color(here, 'color')).toBe('rgb(17, 24, 11)');
  }
});

test('the menu fits a low window, and stays beside a long page', async ({ page, station }) => {
  await page.setViewportSize({ width: 1200, height: 600 });
  await open(page, station);
  const nav = page.getByRole('navigation', { name: 'Screens' });
  for (const link of await nav.getByRole('link').all()) await expect(link).toBeInViewport();
  await page.evaluate(() => scrollTo(0, 1500));
  await expect(nav.getByRole('link', { name: 'Settings' })).toBeInViewport();
  await expect(page.getByRole('button', { name: 'Sign out' })).toBeInViewport();
  await expect(page.getByRole('button', { name: 'Emergency stop' })).toBeInViewport();
});

test('each block of the main pages says what it is about', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  for (const where of ['station', 'find', 'live', 'map', 'history', 'queue', 'records', 'recipes', 'agents', 'settings', 'health', 'plan', 'look?visual=map', 'look']) {
    await page.goto(`${station.url}/#/${where}`);
    await ready(page, where.split('?')[0]);
    const silent = await page.locator('main .card:visible').evaluateAll((all) => all.filter((el) => !el.dataset.says).map((el) => el.textContent.slice(0, 40)));
    expect(silent, where).toEqual([]);
  }
});

test('the blocks of a running live view say it, too', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  await page.getByRole('button', { name: 'Go live' }).first().click();
  await ready(page, 'live');
  await expect(page.getByTestId('live-view')).toBeVisible();
  expect(await page.locator('main .card:visible:not([data-says])').count()).toBe(0);
});

test('amber is only on what needs someone', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  const board = page.locator('[data-testid="usual-panel"][data-panel="situation_board"]');
  await expect(board.locator('.situation > li').first()).toBeVisible();
  expect(await word(board)).toBe('How things are');
  expect(await color(board, 'borderLeftColor')).toBe(amber); // The test station lost its power.
  await board.locator('[data-state="attention"]').evaluateAll((all) => all.forEach((li) => li.remove()));
  expect(await color(board, 'borderLeftColor')).not.toBe(amber);
  expect(await color(page.getByTestId('rail'), 'borderLeftColor')).not.toBe(amber);
});
