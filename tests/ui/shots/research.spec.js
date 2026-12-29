const path = require('node:path');
const { test, open, go } = require('../fixture');

const shot = (page, name) => page.screenshot({ path: path.join(process.env.SHOTS_DIR || 'test-results/shots', `${name}.png`), fullPage: true });

test.use({ flags: ['-model=agent'] });
test('searching the internet, before and after', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  await go(page, 'settings');
    await page.getByRole('link', { name: 'Models', exact: true }).click();
  await page.getByRole('switch', { name: 'Wikipedia' }).click();
  await shot(page, '61-research');
  await go(page, 'station');
  await page.getByRole('textbox', { name: 'Your question' }).fill('What is ACARS?');
  await page.getByRole('button', { name: 'Ask', exact: true }).click();
  await page.locator('[data-state="answered"]').waitFor();
  await shot(page, '62-research-answer');
});
