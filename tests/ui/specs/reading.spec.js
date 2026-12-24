const { test, expect, open, go, views } = require('../fixture');

// Acceptance criterion 1: looking at things never uses the radio.
test('reading, clicking peaks, zooming and planning submit nothing', async ({ page, station, traffic }) => {
  await open(page, station);
  await page.getByTestId('signals').getByRole('button').first().click();
  await expect(page.getByTestId('callout')).toContainText('MHz');
  await page.getByTestId('spectrum').click({ position: { x: 300, y: 80 } });
  for (const view of views) await go(page, view);

  await go(page, 'history');
  for (const span of ['1 h', '6 h', '7 d', '24 h']) {
    await page.getByRole('radio', { name: span, exact: true }).click();
    await expect(page.locator('main[data-ready="true"]')).toBeVisible();
  }
  await page.getByRole('button', { name: 'Earlier' }).click();
  await expect(page.locator('main[data-ready="true"]')).toBeVisible();
  await page.getByRole('link', { name: 'Plan a follow-up' }).click();
  await expect(page.getByRole('button', { name: 'Start scan' })).toBeEnabled();

  await go(page, 'records');
  await page.getByTestId('record').first().click();
  await expect(page.getByRole('heading', { name: 'Measured evidence' })).toBeVisible();
  await page.getByLabel('Compare with').selectOption({ index: 1 });
  await expect(page.getByTestId('comparison')).toBeVisible();

  expect(traffic.requests.filter((r) => r.method !== 'GET')).toEqual([]);
  const { jobs } = await station.call('GET', '/v1/jobs?limit=1000');
  expect(jobs.filter((j) => j.kind === 'commissioned')).toEqual([]);
});

test('a peak leads to its stored history', async ({ page, station, traffic }) => {
  await open(page, station);
  await page.getByTestId('signals').getByRole('button', { name: /^98\.5 MHz/ }).click();
  await expect(page.getByTestId('callout')).toHaveText(/98\.5 MHz\s+−4\d dB/);
  await page.getByRole('link', { name: 'Inspect change' }).click();
  await expect(page.getByRole('heading', { name: '98.5 MHz over time' })).toBeVisible();
  // It came on 6 hours ago, so it is far above what is typical for the day before.
  await expect(page.getByTestId('change')).toContainText(/\+\d\d dB/);
  await expect(page.getByTestId('findings')).toContainText('rose above the typical range');
});

test('one scan runs only when it is started, and only once', async ({ page, station, traffic }) => {
  await open(page, station, 'plan');
  await page.getByRole('radio', { name: /Focused anomaly check/ }).check();
  await expect(page.getByTestId('review')).toContainText('10 sweeps');
  await expect(page.getByTestId('review')).toContainText('30 s');
  await page.getByRole('button', { name: 'Start scan' }).dblclick();
  await expect(page.getByTestId('outcome')).toContainText('Observation saved', { timeout: 15_000 });
  const { jobs } = await station.call('GET', '/v1/jobs?limit=1000');
  expect(jobs.filter((j) => j.kind === 'commissioned')).toHaveLength(1);
});
