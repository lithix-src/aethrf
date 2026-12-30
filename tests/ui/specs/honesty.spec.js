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

test('a gap in the live picture stays empty', async ({ page, station, traffic }) => {
  await open(page, station);
  const rows = await page.evaluate(async () => {
    const { scroller } = await import('/assets/js/parts/scroll.js');
    const picture = scroller();
    const levels = Array.from({ length: 40 }, (_, i) => (i % 8 ? -74 : -40));
    let at = 1_000_000;
    for (let i = 0; i < 30; i++) picture.add({ at: at += 200, levels });
    picture.add({ at: at += 4000, levels });
    for (let i = 0; i < 5; i++) picture.add({ at: at += 200, levels });
    const canvas = picture.el.querySelector('canvas');
    const pen = canvas.getContext('2d');
    // Of each row: how many of its points are painted.
    return Array.from({ length: canvas.height }, (_, y) => pen.getImageData(0, y, canvas.width, 1).data.filter((v, i) => i % 4 === 3 && v > 0).length);
  });
  const painted = (from, to) => rows.slice(from, to).filter((n) => n === 40).length;
  const empty = (from, to) => rows.slice(from, to).filter((n) => n === 0).length;
  expect(painted(0, 6)).toBe(6);
  expect(empty(6, 25)).toBe(19);
  expect(painted(25, 55)).toBe(30);
  expect(empty(55, 150)).toBe(95);
});
