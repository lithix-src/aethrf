const { test, expect, open } = require('../fixture');

// The license asks that whoever uses a station over a network is offered its source. So it is there before
// the login too, and the page itself fetches nothing from outside for it.
async function offersItsSource(page, station, traffic) {
  const offer = page.getByTestId('license');
  await expect(offer).toBeVisible();
  await expect(offer).toContainText('© 2026 Makeintellex, LLC');
  await expect(offer).toContainText('without warranty');
  await expect(offer.getByRole('link', { name: 'Source code' })).toHaveAttribute('href', 'https://github.com/lithix-src/aethrf');
  await expect(offer.getByRole('link', { name: 'AGPL 3.0' })).toHaveAttribute('href', 'https://www.gnu.org/licenses/agpl-3.0.html');
  for (const a of await offer.getByRole('link').all()) await expect(a).toHaveAttribute('rel', 'noopener noreferrer');
  expect(traffic.requests.every((r) => r.url.startsWith(station.url))).toBe(true);
}

test('the sign-in page says the license and where the source is', async ({ page, station, traffic }) => {
  await page.goto(station.url);
  await offersItsSource(page, station, traffic);
});

test('every screen says the license and where the source is, on a phone too', async ({ page, station, traffic }) => {
  await open(page, station);
  await offersItsSource(page, station, traffic);
  await page.setViewportSize({ width: 360, height: 740 });
  await offersItsSource(page, station, traffic);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
});
