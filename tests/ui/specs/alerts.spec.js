const { test, expect, open, go, ready } = require('../fixture');

test('a warning on weather radio is shown live as text, and kept in the record', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station, 'live');
  await page.getByTestId('tuner').getByLabel('Frequency in MHz').fill('162.4');
  await page.getByTestId('tuner').getByRole('button', { name: 'Listen' }).click();
  const alerts = page.getByTestId('listening').getByTestId('alerts');
  const warning = alerts.getByTestId('alert').filter({ hasText: 'Severe Thunderstorm Warning' });
  await expect(warning).toContainText('Los Angeles, California');
  await expect(warning).toContainText('Heard only once');
  await expect(warning).not.toContainText('Heard only once');
  await expect(warning).toContainText('National Weather Service');
  const weekly = alerts.getByTestId('alert').filter({ hasText: 'Required Weekly Test' });
  await expect(weekly).toContainText('Nothing is happening');
  await expect(alerts).toContainText('not a substitute for a weather radio with an alarm');

  await page.getByTestId('live-bar').getByRole('button', { name: 'Stop' }).click();
  await page.getByRole('link', { name: 'Open the record' }).click();
  await ready(page, 'record');
  await expect(page.getByTestId('contents').getByTestId('alert')).toHaveCount(2);
  await expect(page.getByTestId('description')).toContainText('Severe Thunderstorm Warning');

  await go(page, 'records');
  await page.getByLabel('Contents').selectOption('alerts');
  await expect(page.getByTestId('record')).toHaveCount(1);
});

test('no warning is not shown as “there is none”', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station, 'live');
  await page.getByTestId('tuner').getByLabel('Frequency in MHz').fill('162.55');
  await page.getByTestId('tuner').getByRole('button', { name: 'Listen' }).click();
  await expect(page.getByTestId('listening').getByTestId('alerts')).toContainText('No warning or test was sent since you started to listen');
  await expect(page.getByTestId('alert')).toHaveCount(0);
});
