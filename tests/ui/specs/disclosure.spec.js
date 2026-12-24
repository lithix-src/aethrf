const { test, expect, open, go, views } = require('../fixture');

const controls = 'input[type="range"], [data-control], [data-testid="tuning"]';
const words = /LNA gain slider|bias-tee \(antenna power\)|sample rate/i;

// Acceptance criterion 2: advanced controls do not exist in the page until they are on.
test('no tuning control is in the page while advanced controls are off', async ({ page, station, traffic }) => {
  await open(page, station);
  for (const view of [...views, 'plan']) {
    await page.goto(`${station.url}/#/${view}`);
    await expect(page.locator(`main[data-view="${view}"][data-ready="true"]`)).toBeVisible();
    await expect(page.locator(controls)).toHaveCount(0);
    await expect(page.locator('main')).not.toContainText(words);
  }
});

test('advanced controls snap to the hardware and mark what they made', async ({ page, station, traffic }) => {
  await open(page, station, 'settings');
  await page.getByRole('switch', { name: 'Advanced RF controls' }).click();
  await expect(page.getByRole('switch', { name: 'Advanced RF controls' })).toBeChecked();
  const before = await station.call('GET', '/v1/duties');

  await go(page, 'station');
  await page.getByRole('button', { name: 'Tune' }).click();
  const drawer = page.getByTestId('tuning');
  await expect(drawer).toBeVisible();
  await expect(page.getByTestId('override-banner')).toHaveCount(0);

  const lna = drawer.getByRole('slider', { name: 'IF / LNA gain' });
  const vga = drawer.getByRole('slider', { name: 'Baseband / VGA gain' });
  await expect(lna).toHaveValue('16');
  await expect(vga).toHaveValue('20');
  for (const [slider, step, top] of [[lna, 8, 40], [vga, 2, 62]]) {
    const seen = await slider.evaluate((el) => {
      const out = [];
      for (let v = 0; v <= 70; v += 1) { el.value = String(v); out.push(Number(el.value)); }
      return out;
    });
    expect(seen.every((v) => v % step === 0 && v <= top)).toBe(true);
    expect(Math.max(...seen)).toBe(top);
  }
  await lna.fill('24');
  await vga.fill('32');
  await expect(page.getByTestId('override-banner')).toContainText('config_source: manual_override');

  await drawer.getByRole('switch', { name: 'RF front-end amp' }).click();
  await expect(drawer).toContainText('overload');
  await drawer.getByRole('switch', { name: 'RF front-end amp' }).click();
  // Antenna power needs a second, separate confirmation by the person.
  const bias = drawer.getByRole('switch', { name: 'Bias-tee (antenna power)' });
  await expect(bias).toBeDisabled();
  await drawer.getByRole('checkbox', { name: /my antenna accepts 3\.3 V/ }).check();
  await expect(bias).toBeEnabled();
  // hackrf_sweep always samples at 20 MS/s, and the drawer says so.
  await expect(drawer.getByRole('radio', { name: '8 MS/s' })).toBeDisabled();
  await expect(drawer.getByRole('radio', { name: '20 MS/s' })).toBeChecked();
  await drawer.getByRole('radio', { name: '50 kHz' }).check();
  // The HackRF cannot make bins of exactly 50 kHz. The drawer shows what it will apply.
  const cost = await station.call('GET', '/v1/profiles/fm_baseline/estimate?bin_width_hz=50000');
  expect(cost.spectrum_bytes).toBe(404);
  await expect(drawer.getByTestId('impact')).toContainText('404 B');

  await drawer.getByRole('button', { name: 'Run one-off scan' }).click();
  await expect(drawer.getByTestId('applied')).toContainText('LNA 24 dB', { timeout: 15_000 });
  const { observations } = await station.call('GET', '/v1/observations?limit=1');
  expect(observations[0].config_source).toBe('manual_override');
  expect(observations[0].applied_gains).toEqual({ lna_gain_db: 24, vga_gain_db: 32, amp_enabled: false, bias_tee_enabled: false });
  const after = await station.call('GET', '/v1/duties');
  expect(after.duties.map((d) => [d.id, d.profile_id, d.cadence_seconds])).toEqual(before.duties.map((d) => [d.id, d.profile_id, d.cadence_seconds]));

  await drawer.getByRole('button', { name: 'Save as custom recipe' }).click();
  await page.getByLabel('Recipe name').fill('FM with more gain');
  await page.getByRole('button', { name: 'Save recipe' }).click();
  await go(page, 'recipes');
  await expect(page.getByTestId('recipe').filter({ hasText: 'FM with more gain' })).toBeVisible();
  const { profiles } = await station.call('GET', '/v1/profiles');
  expect(profiles.find((p) => p.source === 'api').spectrum_sweep.gains.lna_gain_db).toBe(24);
  expect(profiles.find((p) => p.id === 'fm_baseline').spectrum_sweep.gains.lna_gain_db).toBe(16);
});

test('comparing other settings carries the warning', async ({ page, station, traffic }) => {
  await station.call('POST', '/v1/jobs', {
    profile_id: 'fm_baseline', start_within_seconds: 60,
    gain_overrides: { lna_gain_db: 40, vga_gain_db: 20, amp_enabled: false, bias_tee_enabled: false },
  }, { key: 'more-gain' });
  await expect.poll(async () => (await station.call('GET', '/v1/observations?limit=1')).observations[0].config_source).toBe('manual_override');
  await open(page, station, 'records');
  await page.getByTestId('record').filter({ hasText: 'Manual override' }).first().click();
  await page.getByLabel('Compare with').selectOption({ index: 1 });
  await expect(page.getByTestId('comparison')).toContainText('Settings differ — peak values are not directly comparable.');
});
