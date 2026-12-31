const crypto = require('node:crypto');
const { part, test, expect, open, ready } = require('../fixture');

// Scenario BX: a code works once, for a device and for the owner's phone.
const box = (page) => page.getByTestId('add-device');
const hash = (secret) => ({ secret_sha256: crypto.createHash('sha256').update(secret).digest('hex') });

async function makeCode(page, station, name, may) {
  await open(page, station, 'map');
  await part(page, 'Sources');
  await box(page).getByText('Add a device', { exact: true }).click();
  await box(page).getByLabel('What is it called?').fill(name);
  if (may) await box(page).getByRole('radio', { name: may }).check();
  await box(page).getByRole('button', { name: 'Make a code' }).click();
  await expect(box(page).getByTestId('device-code')).toContainText('It works once');
}

test('an owner adds a device that can only report', async ({ page, station }) => {
  await makeCode(page, station, 'Garden receiver');
  const code = (await box(page).locator('.secret').innerText()).trim();
  expect(code).toMatch(/^rfc_once_/);
  await station.call('POST', '/v1/me/secret', hash('rfc_made-by-the-device-itself'), { token: code });
  await expect(box(page)).toContainText('garden-receiver is connected');
  await expect(page.locator('body')).not.toContainText(code);
  const made = (await station.call('GET', '/v1/admin/clients')).clients.find((c) => c.name === 'garden-receiver');
  expect(made).toMatchObject({ scopes: ['report'], profiles: [], state: 'active' });
  await station.call('PUT', '/v1/mesh/sources/garden', { name: 'Garden receiver', kind: 'receiver' }, { token: 'rfc_made-by-the-device-itself' });
});

test('cancelling ends the login', async ({ page, station }) => {
  await makeCode(page, station, 'Mistake', /^Report, view and control/);
  const made = (await station.call('GET', '/v1/admin/clients')).clients.find((c) => c.name === 'mistake');
  expect(made.scopes).toEqual(expect.arrayContaining(['report', 'observe', 'submit', 'live', 'discuss']));
  expect(made.scopes).not.toContain('manage');
  expect(made.profiles).toContain('finder');
  await box(page).getByRole('button', { name: 'Cancel' }).click();
  await expect(box(page).getByRole('button', { name: 'Make a code' })).toBeVisible();
  await expect.poll(async () => (await station.call('GET', '/v1/admin/clients')).clients.find((c) => c.name === 'mistake').state).toBe('revoked');
});

test('a sign-in code works in one browser, which then has a secret of its own', async ({ page, browser, station }) => {
  const made = await station.call('POST', '/v1/admin/clients', { name: 'phone', kind: 'standalone', level: 'read', one_time: true });
  await page.goto(`${station.url}/#sign-in=${made.secret}`);
  await ready(page, 'station');
  expect(await page.evaluate(() => JSON.stringify([{ ...localStorage }, { ...sessionStorage }]))).not.toContain(made.secret);
  await page.reload();
  await ready(page, 'station');
  const other = await (await browser.newContext()).newPage();
  await other.goto(`${station.url}/#sign-in=${made.secret}`);
  await expect(other.getByRole('alert')).toContainText('This code was used before');
  await other.context().close();
});

test('an answer that was lost loses no login', async ({ page, station }) => {
  const made = await station.call('POST', '/v1/admin/clients', { name: 'phone', kind: 'standalone', level: 'read', one_time: true });
  await page.route('**/v1/me/secret', async (r) => { await r.fetch(); await r.abort(); }, { times: 1 });
  await page.goto(`${station.url}/#sign-in=${made.secret}`);
  await expect(page.getByRole('alert')).toBeVisible();
  await page.goto(`${station.url}/?again#sign-in=${made.secret}`);
  await ready(page, 'station');
});

test('the code of a device is not for a browser', async ({ page, station }) => {
  await page.goto(`${station.url}/#device=rfc_once_x`);
  await expect(page.getByRole('alert')).toContainText('for a device or program');
});

test.describe('with an encrypted way in', () => {
  test.use({ flags: ['-direct'], ignoreHTTPSErrors: true, viewport: { width: 360, height: 740 }, hasTouch: true, isMobile: true });
  test('there is a code to scan, with the certificate to trust', async ({ page, station }) => {
    await makeCode(page, station, 'Pocket');
    await expect(box(page).getByRole('img', { name: 'Code to scan' })).toBeVisible();
    await box(page).getByLabel('It reaches the station at').selectOption({ index: 1 });
    await box(page).getByText('As text').click();
    expect(await box(page).locator('.secret').innerText()).toMatch(/^https:\/\/127\.0\.0\.1:\d+\/#device=rfc_once_\w+&cert=[0-9a-f]{64}$/);
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
    if (process.env.SHOT) await box(page).screenshot({ path: process.env.SHOT });
  });
});
