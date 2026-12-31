// A page that loads quickly, also over the connection of a phone.
const { devices } = require('@playwright/test');
const { test, expect, open, ready } = require('../fixture');

const files = (page) => page.evaluate(() => performance.getEntriesByType('resource').filter((e) => e.name.includes('/assets/')).map((e) => ({ name: e.name, sent: e.transferSize })));

test('the second visit asks for no file again', async ({ page, station }) => {
  await open(page, station);
  expect((await files(page)).filter((f) => f.sent > 0).length).toBeGreaterThan(50);
  await page.goto('about:blank');
  await page.goto(station.url);
  await ready(page, 'station');
  const again = await files(page);
  expect(again.length).toBeGreaterThan(50);
  expect(again.filter((f) => f.sent > 0)).toEqual([]);
});

test('a name is on the screen before any script or answer is there', async ({ page, station }) => {
  await page.route('**/*.js', () => {}); // They never come.
  await page.goto(station.link(), { waitUntil: 'commit' });
  await expect(page.locator('.brand')).toContainText('AetherRF');
  await expect(page.getByRole('status')).toHaveText('Asking the station…');
});

test('questions that need no earlier answer are asked together', async ({ page, station }) => {
  const asked = [];
  let answered = 0;
  page.on('request', (r) => { if (r.url().includes('/v1/')) asked.push({ path: new URL(r.url()).pathname, after: answered }); });
  page.on('response', (r) => { if (r.url().includes('/v1/')) answered += 1; });
  await page.route('**/v1/me', async (route) => { await new Promise((r) => { setTimeout(r, 400); }); await route.continue(); });
  await page.goto(station.link());
  await expect.poll(() => asked.length).toBeGreaterThan(8);
  const first = asked.filter((a) => a.after === 0).map((a) => a.path);
  for (const path of ['/v1/me', '/v1/station', '/v1/receivers', '/v1/bands', '/v1/finder', '/v1/duties', '/v1/profiles', '/v1/observations']) expect(first).toContain(path);
  await ready(page, 'station');
});

test('an open page gets over an update of the station', async ({ page, station, traffic }) => {
  await open(page, station);
  // As if the station had another version now: what the open page names is gone.
  await page.evaluate(() => { window.old = true; });
  let gone = 0;
  await page.route('**/js/views/recipes.js', (route) => { gone += 1; return gone === 1 ? route.fulfill({ status: 404, body: '' }) : route.continue(); });
  await page.locator('nav a[href="#/recipes"]').click();
  await ready(page, 'recipes');
  expect(await page.evaluate(() => window.old)).toBe(undefined);
  expect(traffic.requests.some((r) => r.method !== 'GET')).toBe(false);
});

test('a file that never comes ends in words, not in a page that loads forever', async ({ page, station }) => {
  await open(page, station);
  await page.route('**/js/views/recipes.js', (route) => route.fulfill({ status: 404, body: '' }));
  await page.locator('nav a[href="#/recipes"]').click();
  await expect(page.getByRole('button', { name: 'Try again' })).toBeVisible();
  await page.waitForTimeout(1000);
  await expect(page.getByRole('button', { name: 'Try again' })).toBeVisible();
});

test.describe('on a phone', () => {
  const { viewport, userAgent, isMobile, hasTouch } = devices['Pixel 7'];
  test.use({ viewport, userAgent, isMobile, hasTouch });
  test('it asks less often while no radio works', async ({ page, station }) => {
    await station.idle();
    await open(page, station);
    await page.waitForTimeout(1500);
    let asked = 0;
    page.on('request', (r) => { if (r.url().endsWith('/v1/station')) asked += 1; });
    await page.waitForTimeout(6000);
    expect(asked).toBeGreaterThan(0);
    expect(asked).toBeLessThan(4);
  });
});
