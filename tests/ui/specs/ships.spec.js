const { test, expect, open, go, ready } = require('../fixture');

test.use({ flags: ['-aircraft'] });

async function find(page, station, id) {
  await open(page, station, 'find');
  await page.getByLabel('Search').fill('');
  await page.goto(`${station.url}/#/find/${id}`);
  await ready(page, 'find');
}

test('reading which ships are near, and what each value means', async ({ page, station, traffic }) => {
  await station.idle();
  await find(page, station, 'ship-positions');
  await expect(page.getByTestId('expect')).not.toContainText('no decoder');
  await page.getByRole('button', { name: 'Read ships for 2 min' }).click();
  await expect(page.getByTestId('outcome')).toContainText('Observation saved.');
  await expect(page.getByTestId('reception')).toContainText('2 ships');
  await page.getByRole('link', { name: 'Open the record' }).click();
  await ready(page, 'record');
  const table = page.getByTestId('ships');
  await expect(table.getByRole('row')).toHaveCount(3); // With the heading.
  const first = table.getByRole('row').nth(1);
  for (const text of ['EVER DIADEM', '351759000', 'Ship, cargo', '295 m long', '12.3 kt', 'under way', 'NEW YORK', '48.382']) await expect(first).toContainText(text);
  // What was not received is not a zero.
  await expect(table.getByRole('row').nth(2)).toContainText('Boat');
  await expect(table.getByRole('row').nth(2)).toContainText('Not received');
  const contents = page.getByTestId('contents');
  await expect(contents).toContainText('cannot check');
  await expect(contents.getByTestId('heard')).toContainText('Received');
  await contents.getByText('What the values mean').click();
  await expect(contents.getByTestId('meaning')).toContainText('at least two of them');
});

test('ships and aircraft are easy to tell apart', async ({ page, station, traffic }) => {
  await station.idle();
  for (const id of ['find-aircraft-messages', 'find-ship-messages']) {
    await station.call('POST', '/v1/jobs', { profile_id: id, start_within_seconds: 60 }, { key: `read-${id}` });
    await station.idle();
  }
  await expect.poll(async () => (await station.call('GET', '/v1/observations?holds=ships')).observations.length).toBe(1);
  await open(page, station, 'records');
  await expect(page.getByTestId('record').nth(0)).toContainText('Ships');
  await expect(page.getByTestId('record').nth(0)).toContainText('2 ships, from 16 messages');
  await expect(page.getByTestId('record').nth(1)).toContainText('2 aircraft, from 13 messages');
  // One kind at a time shows what was read last, without opening a record.
  await page.getByLabel('Contents').selectOption('ships');
  await ready(page, 'records');
  await expect(page.getByTestId('record')).toHaveCount(1);
  await expect(page.getByTestId('newest')).toContainText('EVER DIADEM');
  await page.getByLabel('Contents').selectOption('aircraft');
  await ready(page, 'records');
  await expect(page.getByTestId('newest')).toContainText('KLM1023');
  await expect(page.getByTestId('newest')).not.toContainText('EVER DIADEM');
});

test('watching ships live', async ({ page, station, traffic }) => {
  await station.idle();
  await find(page, station, 'ship-positions');
  await page.getByRole('button', { name: 'Read ships live' }).click();
  await ready(page, 'live');
  await expect(page.getByTestId('ships')).toContainText('EVER DIADEM');
  // What someone reads stays open, although the list is new every second.
  await page.getByText('What the values mean').click();
  await page.waitForTimeout(2500);
  await expect(page.getByTestId('meaning')).toHaveAttribute('open', '');
  await page.setViewportSize({ width: 390, height: 844 });
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
  await page.getByTestId('live-bar').getByRole('button', { name: 'Stop' }).click();
  await page.getByTestId('live-over').getByRole('link', { name: 'Open the record' }).click();
  await ready(page, 'record');
  await expect(page.getByTestId('ships')).toContainText('EVER DIADEM');
});
