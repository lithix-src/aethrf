const { test, expect, open } = require('../fixture');

// Scenario CD: any channel by hand, and who detected it.
test.use({ flags: ['-television'] });

const jobs = async (station) => (await station.call('GET', '/v1/jobs?limit=100')).jobs.filter((j) => j.kind === 'commissioned');

test('what a television shows, a frequency with a unit and a wrong entry are all understood', async ({ page, station }) => {
  await station.idle();
  await open(page, station, 'live');
  const tuner = page.getByTestId('screen-tuner');
  const type = async (box, name, words, verb) => {
    await box.getByLabel(name).fill(words);
    await box.getByTestId('any-channel').getByRole('button', { name: verb }).click();
  };
  await type(tuner, 'Television channel', '40', 'Watch');
  await expect(tuner.getByRole('alert')).toContainText('no television channel 40');
  await type(tuner, 'Television channel', '9.1', 'Watch');
  await expect(tuner.getByRole('alert')).toContainText('Type the channel on the air');
  const radio = page.getByTestId('tuner');
  await type(radio, 'Frequency in MHz', '1090', 'Listen');
  await expect(radio.getByRole('alert')).toContainText('1090 MHz cannot be played');
  await expect(radio.getByRole('link', { name: 'What the station knows about it' })).toHaveAttribute('href', '#/history?hz=1090000000');
  expect(await jobs(station)).toHaveLength(0);

  await type(tuner, 'Television channel', '25', 'Watch');
  await expect(page.getByTestId('watching')).toContainText('9.1 MADE-UP');
  await page.getByTestId('live-bar').getByRole('button', { name: /Stop/ }).first().click();
  await type(tuner, 'Television channel', '9.1', 'Watch'); // Now it knows which one that is.
  await expect(page.getByTestId('watching')).toContainText('9.1 MADE-UP');
  // The other field takes a radio station, and either takes what belongs to the other.
  await type(page.getByTestId('tuner'), 'Frequency in MHz', 'fm 103,7', 'Listen');
  await expect(page.getByTestId('listening')).toContainText('Station heard');
});

test('what a phone found is in the lists with its name, and only counted things are apart', async ({ page, station }) => {
  await station.idle();
  await station.call('PUT', '/v1/mesh/sources/whisper', { name: 'Test phone', kind: 'phone' });
  await station.call('POST', '/v1/mesh/sources/whisper/reports', { found_at: new Date().toISOString(), place: { latitude: 51.48, longitude: 0, accuracy_m: 500 }, findings: [
    { kind: 'signal', state: 'found', basis: 'person', frequency_hz: 491000000 }, { kind: 'cellular', state: 'found', basis: 'measured', technology: '4g', count: 3, level_dbm: -91 },
    { kind: 'bluetooth', state: 'found', basis: 'measured', count: 7 }] });
  await open(page, station, 'live');
  const tuner = page.getByTestId('screen-tuner');
  const found = tuner.locator('.signals button', { hasText: 'Test phone' });
  await expect(found).toContainText('17');
  await expect(found).toHaveAttribute('title', /The station has not looked, found by Test phone/);
  await tuner.getByText(/^All 1/).click();
  await expect(tuner.getByTestId('who')).toContainText('The station: has not looked. Test phone: comes in, someone said');
  const devices = page.getByTestId('detected');
  await expect(devices).toContainText('3 cell towers (4G)');
  await expect(devices).toContainText('7 Bluetooth devices');
  await expect(devices).toContainText('nothing of them can be played');
  await expect(devices.getByRole('button')).toHaveCount(0);
  await found.click(); // It can be tried here.
  await expect(page.getByTestId('watching')).toContainText('Channel 17');
});

test('the player on the first page takes a television channel too', async ({ page, station }) => {
  await station.idle();
  await station.call('PUT', '/v1/dashboard/view', { panels: [{ panel: 'live_tuner', frequency_hz: 98500000 }] });
  await open(page, station);
  await page.getByRole('button', { name: /^Edit / }).click();
  await page.getByTestId('tile-menu').getByLabel('Shows').selectOption('Another frequency');
  await page.getByRole('dialog').getByLabel('Frequency in MHz').fill('25');
  await page.getByRole('dialog').getByRole('button', { name: 'Show it' }).click();
  await expect(page.locator('[data-panel="live_tuner"]').first()).toContainText('Channel 25');
});

test.describe('on a phone', () => {
  test.use({ viewport: { width: 360, height: 780 }, hasTouch: true });
  test('the fields come first and fit', async ({ page, station }) => {
    await station.idle();
    await open(page, station, 'live');
    const field = await page.getByLabel('Television channel').boundingBox();
    const list = await page.getByTestId('screen-tuner').getByTestId('channels').boundingBox();
    expect(field.y).toBeLessThan(list.y);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
  });
});
