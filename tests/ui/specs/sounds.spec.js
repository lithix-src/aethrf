const { test, expect, ready } = require('../fixture');

// Everyone chooses how the station sounds on their device, and the owner for all others.
test.use({
  launchOptions: { args: ['--autoplay-policy=user-gesture-required'] },
  flags: ['-model=agent', '-hears=What stands out?'], viewport: { width: 390, height: 800 },
});

const box = (page) => page.getByTestId('sounds');
const field = (page, name) => box(page).locator('label.field', { has: page.getByText(name, { exact: true }) }).locator('select');
const settings = async (page, station) => { await page.goto(station.link('settings/voice')); await ready(page, 'settings'); };
const samples = (traffic) => traffic.requests.filter((r) => r.url.includes('/v1/voice/sample')).map((r) => new URL(r.url).searchParams);

test('a voice is heard before it is chosen, and each device keeps its own', async ({ page, station, traffic }) => {
  await settings(page, station);
  await expect(page.getByTestId('whose-voice')).toHaveText('The usual voice of this station.');
  await field(page, 'Voice').selectOption({ label: 'Ben' });
  await field(page, 'Speed').selectOption({ label: 'Quick' });
  await field(page, 'Pitch').selectOption({ label: 'Deep' });
  await expect(page.getByTestId('whose-voice')).toContainText('keeps its own choice');
  expect(samples(traffic)).toHaveLength(0);
  await box(page).getByRole('button', { name: 'Hear this voice' }).click();
  await expect.poll(() => samples(traffic).map(String)).toEqual(['voice=ben&speed=130&pitch=85']);
  await expect(box(page).getByRole('button', { name: 'Hear this voice' })).toBeVisible({ timeout: 15_000 });
  expect(await page.evaluate(() => document.documentElement.scrollWidth - innerWidth)).toBeLessThanOrEqual(0);

  await page.reload();
  await ready(page, 'settings');
  await expect(field(page, 'Voice')).toHaveValue('ben');
  await box(page).getByRole('button', { name: 'Back to the usual voice' }).click();
  await expect(field(page, 'Voice')).toHaveValue('anna');
  await expect(field(page, 'Speed')).toHaveValue('100');
});

test('an owner chooses for everyone', async ({ page, station, browser }) => {
  await settings(page, station);
  await field(page, 'Voice').selectOption({ label: 'Ben' });
  await field(page, 'Pitch').selectOption({ label: 'High' });
  await box(page).getByRole('button', { name: 'Use it for everyone' }).click();
  await expect(page.getByTestId('sounds-result')).toContainText('Saved');
  await expect(page.getByTestId('whose-voice')).toHaveText('The usual voice of this station.');

  const other = await browser.newContext();
  const phone = await other.newPage();
  await settings(phone, station);
  await expect(field(phone, 'Voice')).toHaveValue('ben');
  await expect(field(phone, 'Pitch')).toHaveValue('115');
  await expect(phone.getByRole('button', { name: 'Use it for everyone' })).toHaveCount(0);
  await other.close();
});
