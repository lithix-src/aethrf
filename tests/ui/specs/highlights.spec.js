const { test, expect, open, go, ready } = require('../fixture');

async function openNewest(page, station) {
  await open(page, station, 'records');
  await page.getByTestId('record').filter({ hasText: 'FM' }).first().click();
  await ready(page, 'record');
}

test('a record starts with what stands out, in plain or technical words', async ({ page, station, traffic }) => {
  await openNewest(page, station);
  const card = page.getByTestId('highlights');
  await expect(card.getByTestId('highlights-summary')).toContainText('1 thing deserves a look');
  const first = card.locator('[data-weight="look"]');
  await expect(first).toContainText('98.5 MHz');
  await expect(first).toContainText('normally stay on the air');
  await expect(first).not.toContainText('Reason: new_signal');
  await card.getByRole('radio', { name: 'Technical' }).check();
  await expect(first).toContainText('Reason: new_signal');
  await first.getByText('How it is known').click();
  await expect(first).toContainText('Compared with earlier scans');
  await expect(first).toContainText('who transmits');
  await expect(first).toContainText('/changes');
  // The choice holds for the next record too.
  await page.reload();
  await ready(page, 'record');
  await expect(first).toContainText('Reason: new_signal');
  await first.getByRole('button', { name: 'Show in the spectrum' }).click();
  await expect(page.locator('.picked, .pick-label, svg text').filter({ hasText: '98.5' }).first()).toBeVisible();
  expect(traffic.requests.filter((r) => r.method !== 'GET')).toEqual([]);
});

test('a reviewed highlight leaves the list, and can come back', async ({ page, station, traffic }) => {
  await open(page, station, 'records');
  const list = page.getByTestId('to-review');
  await expect(list).toContainText('98.5 MHz');
  // One row for the same thing in many records.
  await expect(list.getByRole('listitem')).toHaveCount(1);
  await list.getByRole('link', { name: 'Look at it' }).click();
  await ready(page, 'record');
  const first = page.getByTestId('highlights').locator('[data-weight="look"]');
  await first.getByRole('button', { name: 'Mark as reviewed' }).click();
  await page.getByLabel('Note').fill('The new station in town');
  await page.getByRole('dialog').getByRole('button', { name: 'Mark as reviewed' }).click();
  await expect(first).toContainText('Reviewed');
  await expect(first).toContainText('The new station in town');
  await go(page, 'records');
  await expect(list).toContainText('Nothing to review');
  await page.getByTestId('record').filter({ hasText: 'FM' }).nth(1).click();
  await ready(page, 'record');
  await expect(first).toContainText('The new station in town');
  await first.getByRole('button', { name: 'Open it again' }).click();
  await expect(first.getByRole('button', { name: 'Mark as reviewed' })).toBeVisible();
});

test('who may only read sees reviews and cannot make them', async ({ page, station, traffic }) => {
  const reader = await station.call('POST', '/v1/admin/clients', { name: 'reader', kind: 'standalone', level: 'read' });
  await openNewest(page, { ...station, link: (view) => `${station.url}/#sign-in=${reader.secret}&to=${view}` });
  const card = page.getByTestId('highlights');
  await expect(card).toContainText('98.5 MHz');
  await expect(card.getByRole('button', { name: 'Mark as reviewed' })).toHaveCount(0);
});

test.describe('messages', () => {
  test.use({ flags: ['-aircraft'] });

  test('a highlight about a sender leads to its row', async ({ page, station, traffic }) => {
    await station.idle();
    await station.call('POST', '/v1/jobs', { profile_id: 'find-devices-433', start_within_seconds: 60 }, { key: 'read-devices' });
    await expect.poll(async () => (await station.call('GET', '/v1/observations?holds=devices')).observations.length, { timeout: 15_000 }).toBe(1);
    await open(page, station, 'records');
    await page.getByTestId('record').first().click();
    await ready(page, 'record');
    const card = page.getByTestId('highlights');
    await expect(card).toContainText('left out');
    const battery = card.locator('[data-kind="battery_low"]');
    await battery.getByRole('button', { name: 'Show it in the list' }).click();
    await expect(page.locator('tr.marked')).toHaveCount(1);
    await page.setViewportSize({ width: 390, height: 844 });
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
  });
});

test.describe('a level that jumps', () => {
  test.use({ flags: ['-jumps'] });

  test('history names each jump, and does not say that there is nothing to explain', async ({ page, station, traffic }) => {
    await station.idle();
    await open(page, station);
    await page.goto(`${station.url}/#/history?recipe=fm_baseline&hz=94900000&span=24h`);
    await ready(page, 'history');
    const findings = page.getByTestId('findings');
    await expect(findings.getByText(/^The level fell by/)).toHaveCount(3);
    await expect(findings.getByText(/^The level rose by/)).toHaveCount(3);
    await expect(findings).toContainText('No other signal here jumped with it');
    await expect(page.getByText('Nothing to explain')).toHaveCount(0);
    await expect(page.getByTestId('explanation')).toContainText('jumped 6 times');
    await expect(page.getByTestId('explanation')).toContainText('recorded nothing that explains it');
    await openNewest(page, station);
    await expect(page.getByTestId('highlights').locator('[data-kind="level_jumps"]')).toContainText('94.9 MHz');
  });
});
