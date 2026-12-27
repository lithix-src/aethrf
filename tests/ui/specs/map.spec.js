const { test, expect, open, go, ready } = require('../fixture');

test.use({ flags: ['-aircraft'] });

const marker = (page, name) => page.getByTestId('map').getByRole('button', { name });

async function read(station, id) {
  await station.call('POST', '/v1/jobs', { profile_id: id, start_within_seconds: 60 }, { key: `read-${id}` });
  await expect.poll(async () => (await station.call('GET', `/v1/observations?profile_id=${id}`)).observations.length).toBe(1);
}

test('nobody looked, and the map says so and starts nothing', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station, 'map');
  await expect(page.getByTestId('why-empty')).toContainText('Nobody has looked');
  await expect(page.getByTestId('marker')).toHaveCount(0);
  await page.getByRole('button', { name: 'Zoom in' }).click();
  await page.getByLabel('Period').selectOption('24');
  await ready(page, 'map');
  expect(traffic.requests.filter((r) => r.method !== 'GET')).toEqual([]);
  // The map itself comes from the station.
  expect(traffic.requests.some((r) => r.url.startsWith(`${station.url}/assets/map/`))).toBe(true);
  expect(traffic.requests.filter((r) => !r.url.startsWith(station.url))).toEqual([]);
});

test('aircraft and ships from records, one kind at a time, and what each says', async ({ page, station, traffic }) => {
  await station.idle();
  await read(station, 'find-aircraft-messages');
  await read(station, 'find-ship-messages');
  await open(page, station, 'map');
  await expect(page.getByTestId('marker')).toHaveCount(2);
  await expect(marker(page, /KLM1023/)).toBeVisible();
  await marker(page, /EVER DIADEM/).click();
  const chosen = page.getByTestId('chosen');
  for (const text of ['Ships', 'EVER DIADEM', '351759000', '12.3 kt', '48.382']) await expect(chosen).toContainText(text);
  await expect(chosen).toContainText('ago');
  // Two of the four that were heard did not say where they were.
  await expect(page.getByTestId('unplaced')).toContainText('1 aircraft');
  await expect(page.getByTestId('unplaced')).toContainText('1 ship');
  await page.getByLabel('Show').selectOption('aircraft');
  await ready(page, 'map');
  await expect(page.getByTestId('marker')).toHaveCount(1);
  await marker(page, /KLM1023/).press('Enter');
  await expect(chosen).toContainText('38,000 ft');
  await chosen.getByRole('link', { name: 'Open the record' }).click();
  await ready(page, 'record');
  // From a record, the map shows that record alone.
  await page.getByRole('link', { name: 'Show on the map' }).click();
  await ready(page, 'map');
  await expect(page.getByRole('heading', { level: 1 })).toContainText('one record');
  await expect(page.getByTestId('marker')).toHaveCount(1);
});

test('the map can be moved with the keyboard and zoomed', async ({ page, station, traffic }) => {
  await station.idle();
  await read(station, 'find-aircraft-messages');
  await open(page, station, 'map');
  const at = async () => (await marker(page, /KLM1023/).boundingBox()).x;
  const before = await at();
  await page.getByTestId('map').press('ArrowRight');
  await expect.poll(at).toBeLessThan(before);
  const scale = page.getByTestId('scale');
  const wide = await scale.textContent();
  await page.getByRole('button', { name: 'Zoom out' }).click();
  await expect(scale).not.toHaveText(wide);
  await page.getByRole('button', { name: 'Show all' }).click();
  await expect.poll(async () => Math.abs(await at() - before)).toBeLessThan(2);
});

test('live from the map, and a cancelled session leaves nothing on it', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station, 'map');
  await page.getByRole('button', { name: 'Read aircraft live' }).click();
  await expect(marker(page, /KLM1023/)).toBeVisible({ timeout: 15_000 });
  await expect(page.locator('main')).toHaveAttribute('data-view', 'map');
  await expect(marker(page, /KLM1023/)).toHaveAttribute('data-age', 'new');
  const [job] = (await station.call('GET', '/v1/jobs?state=running')).jobs;
  await station.call('POST', `/v1/jobs/${job.id}/cancel`);
  await expect(page.getByTestId('marker')).toHaveCount(0);
  // Stopping one keeps it.
  await page.getByRole('button', { name: 'Read ships live' }).click();
  await expect(marker(page, /EVER DIADEM/)).toBeVisible({ timeout: 15_000 });
  await page.getByTestId('live-bar').getByRole('button', { name: 'Stop' }).click();
  await expect(page.getByTestId('live-bar')).toHaveCount(0);
  await expect(marker(page, /EVER DIADEM/)).toBeVisible();
  await expect.poll(async () => (await station.call('GET', '/v1/positions')).positions.length).toBe(1);
});
