const path = require('node:path');
const { test, open } = require('../fixture');

const shot = (page, name) => page.screenshot({ path: path.join(process.env.SHOTS_DIR || 'test-results/shots', `${name}.png`), fullPage: true });

test('no model on the first page', async ({ page, station }) => {
  await open(page, station);
  await page.getByTestId('no-agent').waitFor();
  await shot(page, '56-no-agent');
});

test.describe('with a model', () => {
  test.use({ flags: ['-model=agent'] });
  test('a question on the first page, also on a phone', async ({ page, station }) => {
    await station.idle();
    await open(page, station);
    await page.getByTestId('ask').waitFor();
    await shot(page, '57-ask');
    await page.getByRole('checkbox', { name: 'Let it start scans itself' }).check();
    await page.getByRole('textbox', { name: 'Your question' }).fill('Look again');
    await page.getByRole('button', { name: 'Ask', exact: true }).click();
    await page.locator('[data-state="answered"]').waitFor();
    await shot(page, '60-operate');
    await page.getByRole('checkbox', { name: 'Let it start scans itself' }).uncheck();
    await page.getByRole('button', { name: 'New discussion' }).click();
    await page.getByRole('button', { name: 'What stands out in the newest scan?' }).click();
    await page.locator('[data-state="answered"]').waitFor();
    await page.getByTestId('sources').locator('summary').click();
    await shot(page, '58-answer');
    await page.setViewportSize({ width: 390, height: 844 });
    await shot(page, '59-answer-phone');
  });
});
