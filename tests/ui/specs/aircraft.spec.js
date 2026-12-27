const { test, expect, open, go, ready } = require('../fixture');

const entry = (page) => page.locator('[data-testid="entry"][data-id="aircraft-positions"]');
const jobs = async (station) => (await station.call('GET', '/v1/jobs?limit=1000')).jobs.filter((j) => j.kind === 'commissioned');

test.use({ flags: ['-aircraft'] });

async function find(page, station) {
  await open(page, station, 'find');
  await page.getByLabel('Search').fill('1090');
  await entry(page).getByRole('link').first().click();
  await ready(page, 'find');
}

test('reading which aircraft are near, and finding the record again', async ({ page, station, traffic }) => {
  await station.idle();
  await find(page, station);
  await expect(page.getByTestId('expect')).not.toContainText('no decoder');
  expect(await jobs(station)).toHaveLength(0);
  await page.getByRole('button', { name: 'Read aircraft for 30 s' }).click();
  await expect(page.getByTestId('outcome')).toContainText('Observation saved.');
  expect((await jobs(station)).map((j) => j.profile_id)).toEqual(['find-aircraft-messages']);
  await expect(page.getByTestId('reception')).toContainText('2 aircraft');

  await page.getByRole('link', { name: 'Open the record' }).click();
  await ready(page, 'record');
  const table = page.getByTestId('aircraft');
  await expect(table.getByRole('row')).toHaveCount(3); // With the heading.
  const first = table.getByRole('row').nth(1);
  for (const text of ['KLM1023', '4840d6', '38,000 ft', '159 kt', '52.257', '3.919']) await expect(first).toContainText(text);
  // What was not received is not a zero.
  await expect(table.getByRole('row').nth(2)).toContainText('Not received');
  await expect(page.getByTestId('contents')).toContainText('2 aircraft');
  await expect(page.getByTestId('contents')).toContainText('cannot check');

  await go(page, 'records');
  await page.getByLabel('Contents').selectOption('aircraft');
  await ready(page, 'records');
  await expect(page.getByTestId('record')).toHaveCount(1);
  await expect(page.getByTestId('record')).toContainText('2 aircraft');
});

test('watching aircraft live', async ({ page, station, traffic }) => {
  await station.idle();
  await find(page, station);
  await page.getByRole('button', { name: 'Read aircraft live' }).click();
  await ready(page, 'live');
  await expect(page.getByRole('heading', { level: 1 })).toContainText('Aircraft');
  const table = page.getByTestId('aircraft');
  await expect(table).toContainText('KLM1023');
  await expect(page.getByTestId('listening')).toHaveCount(0);
  // On a phone the table scrolls by itself, and the page is not wider than the screen.
  await page.setViewportSize({ width: 390, height: 844 });
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
  await page.getByTestId('live-bar').getByRole('button', { name: 'Stop' }).click();
  await page.getByTestId('live-over').getByRole('link', { name: 'Open the record' }).click();
  await ready(page, 'record');
  await expect(page.getByTestId('aircraft')).toContainText('KLM1023');
});

test('the list says that a line comes from the receiver, and does not call it unknown', async ({ page, station, traffic }) => {
  await station.idle();
  await find(page, station);
  await page.getByRole('button', { name: 'Read aircraft for 30 s' }).click();
  await expect(page.getByTestId('outcome')).toContainText('Observation saved.');
  const line = { frequency_hz: 1_088_000_000, level_db: -40, above_noise_db: 12, type: 'unknown', title: 'Unknown signal', basis: 'receiver', playable: false };
  await page.route('**/v1/observations?*', async (route) => {
    const response = await route.fetch();
    const body = await response.json();
    for (const o of body.observations) if (o.decoded) o.signals = [line];
    await route.fulfill({ response, json: body });
  });
  await go(page, 'records');
  await page.getByLabel('Contents').selectOption('aircraft');
  await ready(page, 'records');
  await expect(page.getByTestId('record')).toContainText('1 × Made by the receiver');
  await expect(page.getByTestId('record')).not.toContainText('Unknown signal');
});
