const path = require('node:path');
const { test, expect, open } = require('../fixture');

test.use({ flags: ['-model=agent'] });
for (const [name, width] of [['69-kept', 1360], ['70-kept-phone', 390]]) {
  test(name, async ({ page, station }) => {
    await page.setViewportSize({ width, height: 900 });
    await station.idle();
    const [record] = (await station.call('GET', '/v1/observations?limit=1&profile_id=fm_baseline')).observations;
    await open(page, station);
    await page.goto(`${station.url}/#/record/${record.id}`);
    await page.getByLabel('Let it start scans itself').uncheck();
    await page.getByRole('button', { name: 'What stands out here, and why?' }).click();
    await page.getByRole('button', { name: 'Keep with this record' }).click();
    await expect(page.getByTestId('kept')).toHaveCount(1);
    await page.screenshot({ path: path.join(process.env.SHOTS_DIR || 'test-results/shots', `${name}.png`), fullPage: true });
  });
}
