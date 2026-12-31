const { test, expect, open, ready } = require('../fixture');

// What was detected: the five strongest on the first page, and all of it on a page of its own.
const writes = (traffic) => traffic.requests.filter((r) => r.method !== 'GET');

test('the first page has the five strongest, one of which is followed, and a link to all', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station);
  const card = page.getByTestId('signals');
  await expect(card.getByTestId('signal')).toHaveCount(5);
  await card.locator('.signal', { hasText: '103.7' }).click();
  await expect(card.locator('.signal', { hasText: '103.7' })).toHaveAttribute('aria-pressed', 'true');
  await expect(page.getByTestId('visuals')).toContainText('103.7 MHz');
  const { signals_total: total } = await station.call('GET', '/v1/signals?limit=5');
  expect(total).toBeGreaterThan(5);
  await card.getByRole('link', { name: `All ${total} detected signals` }).click();
  await ready(page, 'signals');
  await expect(page.getByTestId('detected').getByTestId('signal')).toHaveCount(total);
  expect(writes(traffic)).toEqual([]);
});

test('the page of all signals sorts, picks a kind, and leads on', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station);
  await page.goto(`${station.url}/#/signals`);
  await ready(page, 'signals');
  const rows = page.getByTestId('detected').getByTestId('signal');
  const strong = (await rows.locator('td:nth-child(4)').allTextContents()).map(parseFloat);
  expect(strong.length).toBeGreaterThan(5);
  expect(strong).toEqual([...strong].sort((a, b) => b - a));
  await page.getByLabel('Order').selectOption('By frequency');
  await expect(page).toHaveURL(/by=frequency/);
  await ready(page, 'signals');
  await expect.poll(async () => { const at = (await rows.locator('td:nth-child(1)').allTextContents()).map(parseFloat); return at.length > 5 && at.every((hz, i) => !i || hz >= at[i - 1]); }).toBe(true);
  await page.getByLabel('Kind').selectOption({ label: 'Wireless sensor or remote (1)' });
  await expect(rows).toHaveCount(1);
  await expect(rows.getByRole('button', { name: /Listen/ })).toHaveCount(0); // Only a public broadcast can be played.
  await expect(page.getByTestId('messages')).toHaveCount(3);
  await expect(page.locator('main')).toContainText('Not looked for');
  await rows.getByRole('link', { name: 'Record' }).click();
  await ready(page, 'record');
  expect(writes(traffic)).toEqual([]);
});

test('Listen on the page of all signals starts the receiver', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  await page.goto(`${station.url}/#/signals`);
  await ready(page, 'signals');
  await page.getByTestId('signal').filter({ hasText: '98.5 MHz' }).getByRole('button', { name: /Listen/ }).click();
  await expect(page.getByTestId('listening')).toContainText('98.5 MHz');
});
