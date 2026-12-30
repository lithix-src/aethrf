const { test, expect, open, ready } = require('../fixture');

// WP15: a short list of what arrives here, which stays current. Scenario BP proves how the station chooses.
test.use({ flags: ['-television'] });

const jobs = async (station) => (await station.call('GET', '/v1/jobs?limit=1000')).jobs.filter((j) => j.kind === 'commissioned');
const numbers = async (tuner) => (await tuner.locator('.signals button').allInnerTexts()).map((t) => t.split(/[\n ]/)[0]);

test('one press looks for channels, and only those that arrive become buttons', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station, 'live');
  const tuner = page.getByTestId('screen-tuner');
  await expect(tuner).toContainText('Nobody has looked yet');
  await expect(tuner.locator('.signals button')).toHaveCount(0);
  await expect(page.getByTestId('tuner').locator('.signals button').first()).toBeVisible(); // The schedule scans FM.
  expect(await page.getByTestId('tuner').locator('.signals button').count()).toBeLessThanOrEqual(8);
  expect(await jobs(station)).toHaveLength(0); // Opening the page and reading the list start nothing.

  await tuner.getByRole('button', { name: 'Look now' }).click();
  await expect.poll(() => numbers(tuner), { timeout: 30_000 }).toHaveLength(3);
  expect((await numbers(tuner)).sort()).toEqual(['15', '25', '33']);
  await expect(tuner).toContainText(/Looked .* ago/);
  expect((await jobs(station)).map((j) => j.profile_id).sort()).toEqual(['find-television-low', 'find-television-uhf', 'find-television-vhf']);

  // A scan that someone else asked for shows up by itself.
  await station.call('PUT', '/v1/admin/channels/473000000', { name: 'Local news' });
  await page.mouse.move(0, 0);
  await expect(tuner.locator('.signals button', { hasText: 'Local news' })).toBeVisible({ timeout: 40_000 });
  expect(traffic.requests.filter((r) => r.method === 'POST')).toHaveLength(3);
});

test('a channel can be kept, named and forgotten, and the schedule can look', async ({ page, station }) => {
  await station.idle();
  await open(page, station, 'live');
  const tuner = page.getByTestId('screen-tuner');
  await tuner.getByRole('button', { name: 'Look now' }).click();
  await expect.poll(() => numbers(tuner), { timeout: 30_000 }).toHaveLength(3);
  await tuner.getByText('All 3 and settings').click();
  const row = tuner.getByTestId('channel').filter({ hasText: 'Channel 25' });
  await expect(row).toContainText('Arrives');
  await row.getByRole('button', { name: 'Keep Channel 25 in the list' }).click();
  await expect(tuner.locator('.signals button').first()).toContainText('25 ★');
  await row.getByLabel('Name of Channel 25').fill('Evening news');
  await row.getByLabel('Name of Channel 25').press('Enter');
  await expect(tuner.locator('.signals button').first()).toContainText('Evening news');
  await tuner.getByRole('button', { name: 'Look every 30 minutes' }).click();
  await expect(tuner).toContainText('looks every 30 min');
  await expect(tuner.getByRole('button', { name: 'Look every 30 minutes' })).toHaveCount(0);
  const duties = (await station.call('GET', '/v1/duties')).duties.filter((d) => d.profile_id.startsWith('find-television'));
  expect(duties.map((d) => d.cadence_seconds)).toEqual([1800, 1800, 1800]);
  await row.getByRole('button', { name: 'Keep Channel 25 in the list' }).click();
  await expect(row.getByRole('button', { name: 'Keep Channel 25 in the list' })).toHaveAttribute('aria-pressed', 'false');
});

test('while something plays nothing looks, and any other channel can be typed', async ({ page, station }) => {
  await station.idle();
  await open(page, station, 'live');
  const tuner = page.getByTestId('screen-tuner');
  await tuner.getByLabel('Television channel').fill('25');
  await tuner.getByRole('button', { name: 'Watch', exact: true }).click();
  await expect(page.getByTestId('watching')).toContainText('9.1 MADE-UP');
  await expect(tuner.getByRole('button', { name: 'Look now' })).toBeDisabled();
  await expect(tuner).toContainText('Something is playing');
  await page.getByTestId('live-bar').getByRole('button', { name: /Stop/ }).first().click();
  await expect(tuner.locator('.signals button')).toHaveText([/^25/]); // What was watched is known.
  await expect(tuner.getByRole('button', { name: 'Look now' })).toBeEnabled();
});

test.describe('on a phone', () => {
  test.use({ viewport: { width: 360, height: 780 }, hasTouch: true });
  test('the list and its settings fit', async ({ page, station }) => {
    await station.idle();
    await open(page, station, 'live');
    const list = page.getByTestId('tuner');
    await list.getByText(/^All \d+ and settings/).click();
    await expect(list.getByTestId('channel').first()).toBeVisible();
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
    await page.goto(`${station.url}/#/find`);
    await ready(page, 'find');
  });
});
