const path = require('node:path');
const { test, open } = require('../fixture');

const shot = (page, name) => page.screenshot({ path: path.join(process.env.SHOTS_DIR || 'test-results/shots', `${name}.png`), fullPage: true });

test('connecting an agent, also on a phone', async ({ page, station }) => {
  await open(page, station, 'agents');
  await shot(page, '60-agents');
  await page.getByRole('button', { name: 'Turn on agent access' }).click();
  await page.getByLabel('Name', { exact: true }).fill('my-agent');
  await page.getByRole('button', { name: 'Create login' }).click();
  await page.getByTestId('agent-setup').waitFor();
  await shot(page, '61-agent-setup');
  await page.setViewportSize({ width: 390, height: 844 });
  await shot(page, '62-agent-setup-phone');
  await page.getByRole('radio', { name: /^A model/ }).check();
  await shot(page, '63-model-phone');
});
