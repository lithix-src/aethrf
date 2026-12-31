const { test, expect, open, ready } = require('../fixture');
const { faults } = require('../layout');

// WP19: the columns at the sides fold away by hand, and their room goes to the page.
const wide = async (el) => (await el.boundingBox()).width;

test('the menu folds to icons on every page, and stays so', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station);
  const nav = page.getByRole('navigation', { name: 'Screens' });
  const before = await wide(page.locator('main'));
  await page.getByRole('button', { name: 'Fold the menu to icons' }).click();
  expect(await wide(page.locator('main'))).toBeGreaterThan(before + 100);
  await page.reload();
  await ready(page, 'station');
  expect(await wide(nav)).toBeLessThan(60);
  // Each entry still has its name, can be seen and works.
  for (const name of ['Station', 'Find', 'Live', 'Map', 'History', 'Queue', 'Records', 'Recipes', 'Agents', 'Settings']) {
    const link = nav.getByRole('link', { name, exact: true });
    await expect(link).toHaveAttribute('title', name);
    await expect(link).toBeInViewport();
    await expect(link.locator('.icon')).toBeVisible();
  }
  await nav.getByRole('link', { name: 'Queue' }).click();
  await ready(page, 'queue');
  await expect(nav.getByRole('link', { name: 'Queue' })).toHaveAttribute('aria-current', '');
  await expect(page.getByRole('button', { name: 'Sign out' })).toBeInViewport();
  await expect(page.getByRole('button', { name: 'Emergency stop' })).toBeInViewport();
  expect(await faults(page)).toEqual([]);
  // A narrow window has its own menu, with words.
  await page.setViewportSize({ width: 800, height: 900 });
  await page.getByRole('button', { name: 'Menu', exact: true }).click();
  expect(await wide(nav.getByRole('link', { name: 'Queue' }))).toBeGreaterThan(100);
  await expect(page.getByRole('button', { name: 'Show the whole menu' })).toBeHidden();
  await page.keyboard.press('Escape');
  await page.setViewportSize({ width: 1280, height: 600 });
  for (const link of await nav.getByRole('link').all()) await expect(link).toBeInViewport();
  await page.getByRole('button', { name: 'Show the whole menu' }).press('Enter');
  expect(await wide(nav)).toBeGreaterThan(150);
  expect(traffic.requests.filter((r) => r.method !== 'GET')).toEqual([]);
});

test('what is here now folds to a strip that says how much is new', async ({ page, station }) => {
  await station.idle();
  await page.route('**/v1/refresh', async (route) => {
    const answer = await (await route.fetch()).json();
    const one = { kind: 'fm_radio', state: 'new', title: '96.5 MHz', why: 'It is new.', frequency_hz: 96.5e6, actions: ['open_record'], seen_at: new Date().toISOString(), observation_id: 'obs_1' };
    await route.fulfill({ json: { ...answer, news: [one, { ...one, title: '97.5 MHz' }] } });
  });
  await open(page, station);
  const column = page.getByTestId('refresh');
  const board = page.locator('.board');
  const before = await wide(board);
  await page.getByRole('button', { name: 'Fold what is here now away' }).click();
  await expect(column).toBeHidden();
  expect(await wide(board)).toBeGreaterThan(before + 200);
  await page.reload();
  await ready(page, 'station');
  await expect(column).toBeHidden();
  for (const width of [1001, 1280, 1920]) {
    await page.setViewportSize({ width, height: 900 });
    await expect.poll(() => faults(page)).toEqual([]);
  }
  // Below the chat there is nothing to win, so a narrow window shows it.
  await page.setViewportSize({ width: 800, height: 900 });
  await expect(column).toBeVisible();
  await page.setViewportSize({ width: 1280, height: 900 });
  await page.getByRole('button', { name: 'Show what is here now, 2 new' }).click();
  await expect(column).toBeVisible();
  await expect(page.getByRole('button', { name: 'Fold what is here now away' })).toBeFocused();
});
