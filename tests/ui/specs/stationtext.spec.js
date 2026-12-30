const { test, expect, open, go, ready } = require('../fixture');

test('what an FM station says is shown live and kept in the record', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station, 'live');
  await page.getByTestId('tuner').getByRole('button', { name: '103.7' }).click();
  const said = page.getByTestId('listening').getByTestId('station-text');
  await expect(said).toContainText('KEXP-FM');
  await expect(said).toContainText('Blue Train by John Coltrane');
  await expect(said).toContainText('nobody checked it');
  await expect(said.getByRole('link')).toHaveCount(0);

  // A new text must not redraw the controls that someone is using.
  const volume = page.getByTestId('listening').getByLabel('Volume');
  const same = await volume.elementHandle();
  await page.waitForTimeout(2500);
  expect(await same.evaluate((el) => el.isConnected)).toBe(true);

  await page.getByTestId('live-bar').getByRole('button', { name: 'Stop' }).click();
  await page.getByRole('link', { name: 'Open the record' }).click();
  await ready(page, 'record');
  await expect(page.getByTestId('contents').getByTestId('station-text')).toContainText('Blue Train by John Coltrane');
  await expect(page.getByTestId('description')).toContainText('KEXP-FM');

  await go(page, 'records');
  await page.getByLabel('Contents').selectOption('station_text');
  await expect(page.getByTestId('record')).toHaveCount(1);
});

test('weather radio has no text, and the page does not say that any is missing', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station, 'live');
  await page.getByTestId('tuner').getByLabel('Frequency in MHz').fill('162.55');
  await page.getByTestId('tuner').getByRole('button', { name: 'Listen' }).click();
  await expect(page.getByTestId('listening')).toContainText('Station heard');
  await expect(page.getByTestId('station-text')).toHaveCount(0);
});
