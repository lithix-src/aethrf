const path = require('node:path');
const { test, open, go, ready } = require('../fixture');

const shot = (page, name) => page.screenshot({ path: path.join(process.env.SHOTS_DIR || 'test-results/shots', `${name}.png`), fullPage: true });

test('what changed, and what lives there', async ({ page, station }) => {
  await open(page, station);
  await shot(page, '21-changes');
  await go(page, 'records');
  await page.getByTestId('record').first().click();
  await ready(page, 'record');
  await page.getByLabel('Compare with').selectOption({ index: 1 });
  await page.getByTestId('comparison').waitFor();
  await shot(page, '22-record-changes');
});
