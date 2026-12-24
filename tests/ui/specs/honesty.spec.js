const { test, expect, open, go } = require('../fixture');

test('the timeline tells blindness from silence', async ({ page, station, traffic }) => {
  await open(page, station, 'history');
  const ribbon = page.getByTestId('coverage');
  for (const state of ['observed', 'hardware_fault', 'station_offline']) {
    await expect(ribbon.locator(`[data-state="${state}"]`).first()).toBeVisible();
  }
  await expect(ribbon.locator('[data-state="simulation"]')).toHaveCount(0);
  for (const words of ['Observed', 'Hardware fault', 'Station offline']) await expect(ribbon).toContainText(words);
  // The line is broken at each gap, so it has more than one piece.
  const pieces = await page.getByTestId('over-time').locator('path.line').getAttribute('d');
  expect(pieces.match(/M/g).length).toBeGreaterThan(2);
  await expect(page.getByTestId('findings')).toContainText('USB connection lost');
});

test.describe('in simulation mode', () => {
  test.use({ flags: ['--mode', 'simulation'] });
  test('nothing looks like a real measurement', async ({ page, station, traffic }) => {
    await open(page, station);
    await expect(page.getByTestId('simulation')).toContainText('Simulation');
    await go(page, 'history');
    const ribbon = page.getByTestId('coverage');
    await expect(ribbon.locator('[data-state="simulation"]').first()).toBeVisible();
    await expect(ribbon.locator('[data-state="observed"]')).toHaveCount(0);
  });
});
