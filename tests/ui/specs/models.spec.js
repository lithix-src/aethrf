const { test, expect, open } = require('../fixture');

const card = (page) => page.getByTestId('model');
const tests = (traffic) => traffic.requests.filter((r) => r.method !== 'GET');

async function models(page, station) {
  await open(page, station, 'settings');
  await page.getByRole('link', { name: 'Models', exact: true }).click();
}

test('without a model nothing looks broken, and the page says how to add one', async ({ page, station, traffic }) => {
  await models(page, station);
  await expect(page.getByTestId('no-model')).toContainText('The station needs none');
  await expect(page.getByTestId('no-model')).toContainText('AETHERRF_MODEL_URL');
  await expect(page.getByRole('alert')).toHaveCount(0);
  await expect(page.getByRole('button', { name: /Test/ })).toHaveCount(0);
  expect(tests(traffic)).toEqual([]);
});

test.describe('a model that works', () => {
  test.use({ flags: ['-model=works'] });
  test('is tested on a click, and only then', async ({ page, station, traffic }) => {
    await models(page, station);
    await expect(card(page)).toContainText('Not tested');
    await expect(card(page)).toContainText('http://model.lan:11434/v1');
    expect(tests(traffic)).toEqual([]);
    await card(page).getByRole('button', { name: 'Test connection' }).click();
    await expect(card(page)).toContainText('Ready');
    await expect(card(page).locator('[data-state="passed"]')).toHaveCount(5);
    await expect(card(page)).toContainText('only you can judge');
    expect(tests(traffic)).toHaveLength(1);
    await page.setViewportSize({ width: 390, height: 844 });
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
    await page.getByRole('link', { name: 'Access & agents' }).click();
    await expect(page.getByTestId('connections')).toContainText('1 model');
  });
});

test.describe('a model without tools', () => {
  test.use({ flags: ['-model=limited'] });
  test('is limited, with what to do', async ({ page, station }) => {
    await models(page, station);
    await card(page).getByRole('button', { name: 'Test connection' }).click();
    await expect(card(page)).toContainText('Limited');
    await expect(card(page).locator('[data-check="tools"]')).toContainText('Use a model that supports tools');
  });
});

test.describe('a server without the model', () => {
  test.use({ flags: ['-model=missing'] });
  test('says what it offers instead', async ({ page, station }) => {
    await models(page, station);
    await card(page).getByRole('button', { name: 'Test connection' }).click();
    await expect(card(page)).toContainText('Not usable');
    await expect(card(page)).toContainText('The server offers: another-model');
    await expect(card(page).locator('[data-state="skipped"]')).toHaveCount(3);
  });
});

test.describe('only an address is set', () => {
  test.use({ flags: ['-model=choose'] });
  test('someone picks one of the models that Ollama offers', async ({ page, station, traffic }) => {
    await models(page, station);
    await expect(card(page)).toContainText('None chosen');
    expect(tests(traffic)).toEqual([]);
    await card(page).getByRole('button', { name: 'Show its models' }).click();
    const offer = (name) => page.getByTestId('offer').filter({ hasText: name });
    await expect(page.getByTestId('offer')).toHaveCount(4);
    await expect(page.getByTestId('offer').first()).toContainText('qwen3:8b');
    await expect(offer('qwen3:8b')).toContainText('Fits');
    await expect(offer('qwen3:8b')).toContainText('Not loaded, so nothing yet');
    await expect(offer('qwen3:8b')).toContainText('16,384 tokens, and at most 40,960');
    await expect(offer('old-chat')).toContainText('It cannot look things up');
    await expect(offer('huge:cloud')).toContainText('on the internet');
    await expect(offer('huge:cloud').getByRole('button')).toBeDisabled();
    expect(tests(traffic)).toHaveLength(1);

    await page.getByRole('button', { name: 'Use qwen3:8b' }).click();
    await expect(card(page)).toContainText('Ready');
    await expect(card(page).getByRole('heading', { name: 'qwen3:8b' })).toBeVisible();
    await expect(card(page)).toContainText('on the graphics card');
    await expect(page.getByTestId('offer')).toHaveCount(0);

    await card(page).getByRole('button', { name: 'Choose another model' }).click();
    await expect(offer('qwen3:8b')).toContainText('In use');
    await page.setViewportSize({ width: 390, height: 844 });
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
    await page.reload();
    await expect(card(page).getByRole('heading', { name: 'qwen3:8b' })).toBeVisible();
  });
});
