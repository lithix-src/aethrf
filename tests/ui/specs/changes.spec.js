const { test, expect, open, go, ready } = require('../fixture');

test('a change says since when, that it is not explained, and what to do', async ({ page, station, traffic }) => {
  await open(page, station);
  const card = page.getByTestId('changes');
  await expect(card.getByTestId('changes-summary')).toContainText('1 change the station cannot explain');
  const change = card.locator('[data-reason="new_signal"]');
  await expect(change).toContainText('98.5 MHz');
  await expect(change).toContainText('Not explained');
  await expect(change).toContainText('First seen');
  await expect(change.getByRole('button', { name: /^Listen to 98\.5/ })).toBeEnabled();
  await change.getByRole('link', { name: 'See its history' }).click();
  await expect(page.getByRole('heading', { name: '98.5 MHz over time' })).toBeVisible();
  await expect(page.getByText('Not explained')).toBeVisible();
  expect(traffic.requests.filter((r) => r.method !== 'GET')).toEqual([]);
});

test('a record says the same, and can be compared with one other', async ({ page, station, traffic }) => {
  await open(page, station, 'records');
  await page.getByTestId('record').filter({ hasText: 'FM' }).first().click();
  await ready(page, 'record');
  await expect(page.getByTestId('changes')).toContainText('98.5 MHz');
  await page.getByLabel('Compare with').selectOption({ index: 1 });
  await expect(page.getByTestId('comparison').getByTestId('changes-summary')).toContainText('nothing stands out');
  expect(traffic.requests.filter((r) => r.method !== 'GET')).toEqual([]);
});

test('every band comes with a guide, details last', async ({ page, station }) => {
  await station.idle(); // A new scan draws the guide anew, and closes the details.
  await open(page, station);
  const band = page.getByTestId('band');
  await expect(band).toContainText('What it looks like');
  await expect(band).toContainText('What you can do');
  await expect(band.getByText('kHz deviation')).toBeHidden();
  await band.getByText('Technical details').click();
  await expect(band.getByText('kHz deviation')).toBeVisible();
});
