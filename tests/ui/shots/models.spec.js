const path = require('node:path');
const { test, open } = require('../fixture');

const shot = (page, name) => page.screenshot({ path: path.join(process.env.SHOTS_DIR || 'test-results/shots', `${name}.png`), fullPage: true });

test('no model', async ({ page, station }) => {
  await open(page, station, 'settings');
  await page.getByRole('link', { name: 'Models', exact: true }).click();
  await page.getByTestId('no-model').waitFor();
  await shot(page, '50-no-model');
});

for (const [flag, name] of [['find', '49-found-model'], ['away', '48-model-not-found']]) {
  test.describe(flag, () => {
    test.use({ flags: [`-model=${flag}`] });
    test('looking for Ollama', async ({ page, station }) => {
      await open(page, station, 'settings');
      await page.getByRole('link', { name: 'Models', exact: true }).click();
      await page.getByRole('button', { name: 'Find my models' }).click();
      await page.getByRole('button', { name: 'Look again' }).waitFor();
      await shot(page, name);
    });
  });
}

test.describe('limited', () => {
  test.use({ flags: ['-model=limited'] });
  test('a tested model, also on a phone', async ({ page, station }) => {
    await open(page, station, 'settings');
    await page.getByRole('link', { name: 'Models', exact: true }).click();
    await page.getByRole('button', { name: 'Test connection' }).click();
    await page.getByText('Limited').waitFor();
    await shot(page, '51-model');
    await page.setViewportSize({ width: 390, height: 844 });
    await shot(page, '52-model-phone');
  });
});

test.describe('choose', () => {
  test.use({ flags: ['-model=choose'] });
  test('the list of a server, also on a phone', async ({ page, station }) => {
    await open(page, station, 'settings');
    await page.getByRole('link', { name: 'Models', exact: true }).click();
    await page.getByRole('button', { name: 'Show its models' }).click();
    await page.getByTestId('offer').first().waitFor();
    await shot(page, '53-choose-model');
    await page.setViewportSize({ width: 390, height: 844 });
    await shot(page, '54-choose-model-phone');
    await page.getByRole('button', { name: 'Use qwen3:8b' }).click();
    await page.getByText('Ready', { exact: true }).waitFor();
    await page.setViewportSize({ width: 1280, height: 800 });
    await shot(page, '55-chosen-model');
  });
});
