const { test, expect, open, ready } = require('../fixture');
const { busy, plane } = require('../traffic');

// Scenario BW: what is new on the map stays in sight. The aircraft and ships are made up.
test.use({ flags: ['-aircraft'] });

const side = (page) => page.getByTestId('map-side');
const tab = (page, name) => side(page).getByRole('tab', { name });
const rows = (page) => page.getByTestId('heard-list').getByRole('listitem');
const scrolls = (page) => page.evaluate(() => document.documentElement.scrollHeight - innerHeight);

test('on a computer the map, the list and the live buttons are in sight without scrolling', async ({ page, station, traffic }) => {
  await station.idle();
  await busy(page);
  await open(page, station, 'map');
  await expect(rows(page)).toHaveCount(16);
  for (const [width, height] of [[1360, 900], [1920, 1080], [1100, 700]]) {
    await page.setViewportSize({ width, height });
    await expect.poll(() => scrolls(page), { message: `${width}` }).toBeLessThanOrEqual(0);
    for (const el of [page.getByTestId('map'), rows(page).first(), page.getByRole('button', { name: 'Read aircraft live' })]) await expect(el).toBeInViewport({ ratio: 1 });
  }
  // Every part of the panel scrolls in itself, and leaves the map where it is.
  for (const name of ['Us', 'People', 'Sources', 'Key', 'Heard']) {
    await tab(page, new RegExp(`^${name}`)).click();
    await expect(tab(page, new RegExp(`^${name}`))).toHaveAttribute('aria-selected', 'true');
    await expect(page.getByTestId('map')).toBeInViewport({ ratio: 1 });
    expect(await scrolls(page)).toBeLessThanOrEqual(0);
  }
  expect(traffic.requests.filter((r) => r.method !== 'GET')).toEqual([]);
});

test('whoever is new comes in at the top, and the others keep their places', async ({ page, station }) => {
  await station.idle();
  const more = [];
  await busy(page, { planes: 3, also: () => more });
  await open(page, station, 'map');
  await expect(rows(page)).toHaveCount(7);
  await expect(rows(page).first()).toContainText('DEMO101');
  await expect(side(page)).toContainText('7 on the map');
  await rows(page).nth(1).getByRole('button').focus();
  more.push(plane('DEMO999', 0));
  more[0].aircraft.address = 'abcdef';
  await station.call('POST', '/v1/jobs', { profile_id: 'find-aircraft-messages', start_within_seconds: 60 }, { key: 'look-again' });
  await expect(rows(page)).toHaveCount(8, { timeout: 15_000 });
  await expect(rows(page).first()).toContainText('DEMO999');
  await expect(rows(page).nth(1)).toContainText('DEMO101');
  // Whoever is at a row with the keyboard stays there.
  await expect(rows(page).nth(2).getByRole('button')).toBeFocused();
});

test('a click in the list shows who it is on the map, beside a list that goes on', async ({ page, station, traffic }) => {
  await station.idle();
  await busy(page);
  await open(page, station, 'map');
  await expect(page.getByTestId('chosen')).toBeHidden();
  const row = rows(page).filter({ hasText: 'DEMO340' }).getByRole('button');
  await row.click();
  await expect(page.getByTestId('chosen')).toContainText('DEMO340');
  await expect(row).toHaveAttribute('aria-pressed', 'true');
  await expect(rows(page).first()).toBeInViewport({ ratio: 1 });
  const marker = page.getByTestId('map').getByRole('button', { name: /^DEMO340/ });
  await expect(marker).toHaveAttribute('aria-pressed', 'true');
  // It never covers the one that it is about.
  await expect(async () => {
    const [m, c] = [await marker.locator('path').boundingBox(), await page.getByTestId('chosen').boundingBox()];
    expect(m.x >= c.x + c.width || m.y + m.height <= c.y).toBe(true);
  }).toPass();
  await page.keyboard.press('Escape');
  await expect(page.getByTestId('chosen')).toBeHidden();
  await expect(row).toBeFocused();
});

test('every value is one click away, and the address keeps the open part', async ({ page, station }) => {
  await station.idle();
  await busy(page);
  await open(page, station, 'map');
  await side(page).getByRole('button', { name: 'Everything they said, as a table' }).click();
  const all = page.getByRole('dialog', { name: 'Everything they said' });
  await expect(all.getByTestId('aircraft').locator('tbody tr')).toHaveCount(12);
  await expect(all.getByTestId('ships').locator('tbody tr')).toHaveCount(4);
  await all.getByRole('button', { name: 'Close' }).click();
  await expect(all).toHaveCount(0);
  await tab(page, 'Key').click();
  await tab(page, 'Key').press('ArrowLeft');
  await expect(tab(page, /^Sources/)).toBeFocused();
  await page.reload();
  await ready(page, 'map');
  await expect(tab(page, /^Sources/)).toHaveAttribute('aria-selected', 'true');
  await expect(page.getByTestId('mesh')).toBeVisible();
});

test.describe('after a move', () => {
  test.use({ geolocation: { latitude: 51.4779, longitude: 0, accuracy: 20 }, permissions: ['geolocation'] });
  test('a part that needs an answer says so while another one is open', async ({ page, context, station }) => {
    await station.idle();
    await open(page, station, 'map');
    await tab(page, 'Us').click();
    await page.getByRole('button', { name: 'Use my location' }).click();
    await expect(page.getByRole('button', { name: 'Update it' })).toBeEnabled();
    await expect(tab(page, /come along/)).toHaveCount(0);
    await context.setGeolocation({ latitude: 50.8169, longitude: -0.1367, accuracy: 20 });
    await page.getByRole('button', { name: 'Update it' }).click();
    await expect(page.getByTestId('along')).toBeVisible();
    await tab(page, /^Heard/).click();
    await expect(tab(page, /Did the station come along/)).toBeVisible();
  });
});

test.describe('on a phone', () => {
  test.use({ viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true });
  test('the map and the newest are on the first screen, and who is picked comes from below', async ({ page, station }) => {
    await station.idle();
    await busy(page);
    await open(page, station, 'map');
    await expect(page.getByTestId('map')).toBeInViewport({ ratio: 1 });
    await expect(rows(page).first()).toBeInViewport({ ratio: 1 });
    await expect(rows(page)).toHaveCount(6);
    await page.getByRole('button', { name: 'Show all 16' }).tap();
    await expect(rows(page)).toHaveCount(16);
    await rows(page).last().getByRole('button').tap();
    await expect(page.getByTestId('chosen')).toBeInViewport({ ratio: 1 });
    await page.getByRole('button', { name: 'Close what was picked' }).tap();
    await expect(page.getByTestId('chosen')).toBeHidden();
  });
});
