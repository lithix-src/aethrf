const { test, expect, open, ready } = require('../fixture');

// Scenario AQ: limits that the owner sets.
async function visit(page, station) {
  await page.goto(`${station.url}/#/settings/limits`);
  await ready(page, 'settings');
}
const row = (page, name) => page.locator(`[data-testid="limit"][data-name="${name}"]`);
const value = async (station, name) => (await station.call('GET', '/v1/limits')).limits.find((l) => l.name === name).value;

test('an owner picks a size, changes one limit, and saves both at once', async ({ page, station, traffic }) => {
  await open(page, station);
  await visit(page, station);
  await expect(page.getByTestId('limit')).toHaveCount(16);
  const save = page.getByRole('button', { name: 'Save' });
  await expect(save).toBeDisabled();
  await page.getByRole('radio', { name: 'Large' }).check();
  const context = row(page, 'context_tokens').getByRole('spinbutton');
  await expect(context).toHaveValue('32768');
  const scans = row(page, 'scans_per_question');
  await scans.getByRole('spinbutton').fill('7');
  await scans.getByRole('spinbutton').blur();
  await expect(scans.getByRole('button', { name: 'Back to 5' })).toBeVisible();
  await expect(row(page, 'live_session_seconds')).toContainText('1 h');
  expect(traffic.requests.filter((r) => r.method !== 'GET')).toEqual([]);
  expect(await value(station, 'scans_per_question')).toBe(3);
  await save.click();
  await expect(page.getByTestId('save-limits')).toContainText('Saved');
  expect([await value(station, 'scans_per_question'), await value(station, 'context_tokens')]).toEqual([7, 32768]);
  await page.reload();
  await ready(page, 'settings');
  await expect(page.getByRole('radio', { name: 'Large' })).toBeChecked();
  await scans.getByRole('button', { name: 'Back to 5' }).click();
  await expect(scans.getByRole('spinbutton')).toHaveValue('5');
  await page.getByRole('button', { name: 'Undo changes' }).click();
  await expect(scans.getByRole('spinbutton')).toHaveValue('7');
});

test('values that do not fit together are explained, and nothing changes', async ({ page, station }) => {
  await open(page, station);
  await visit(page, station);
  await row(page, 'tokens_per_reply').getByRole('spinbutton').fill('9000');
  await row(page, 'tokens_per_reply').getByRole('spinbutton').blur();
  await page.getByRole('button', { name: 'Save' }).click();
  await expect(page.getByRole('alert')).toContainText('a third of context_tokens');
  expect(await value(station, 'tokens_per_reply')).toBe(3000);
});

test('the suggestion gives its reasons and changes nothing', async ({ page, station, traffic }) => {
  await open(page, station);
  await visit(page, station);
  await page.getByTestId('suggestion').locator('summary').click();
  await expect(page.getByTestId('suggestion')).toContainText('No model was tested');
  expect(traffic.requests.filter((r) => r.method !== 'GET')).toEqual([]);
});

test('who only observes sees the limits, and cannot change them', async ({ page, station }) => {
  const reader = await station.call('POST', '/v1/admin/clients', { name: 'reader', kind: 'standalone', level: 'read' });
  await page.goto(`${station.url}/#sign-in=${reader.secret}&to=settings/limits`);
  await ready(page, 'settings');
  await expect(row(page, 'recording_seconds')).toContainText('10 min');
  await expect(page.getByRole('spinbutton')).toHaveCount(0);
  await expect(page.getByRole('button', { name: 'Save' })).toHaveCount(0);
  await expect(page.getByTestId('suggestion')).toHaveCount(0);
  await expect(page.locator('main')).toContainText('Only the owner can change the limits.');
});

test.describe('an answer', () => {
  test.use({ flags: ['-model=agent'] });
  test('that met a limit says which one, and leads to it', async ({ page, station }) => {
    await station.idle();
    await station.call('PUT', '/v1/admin/limits', { size: 'normal', own: { looks_per_question: 1 } });
    await open(page, station);
    await page.getByRole('textbox', { name: 'Your question' }).fill('What is on the air?');
    await page.getByRole('button', { name: 'Ask', exact: true }).click();
    const met = page.getByTestId('limits-reached');
    await expect(met).toContainText('at most 1 looks');
    await met.getByRole('link', { name: 'Change the limits' }).click();
    await ready(page, 'settings');
    await expect(row(page, 'looks_per_question').getByRole('spinbutton')).toHaveValue('1');
  });
});
