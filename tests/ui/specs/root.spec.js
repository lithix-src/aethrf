const { test, expect, ready } = require('../fixture');

// Root: an owner's login alone does everyday work. A fingerprint or a code unlocks the rest for 15 minutes.
const atLocalhost = (station) => station.url.replace('127.0.0.1', 'localhost'); // The only name without encryption that has fingerprints.
const setup = async (station) => (await station.owner('POST', '/v1/admin/root/setup-code', { lasts: 'usual' })).code;

// finger is a made-up fingerprint reader of the browser.
async function finger(page) {
  const cdp = await page.context().newCDPSession(page);
  await cdp.send('WebAuthn.enable');
  const { authenticatorId } = await cdp.send('WebAuthn.addVirtualAuthenticator', { options: {
    protocol: 'ctap2', transport: 'internal', hasResidentKey: true, hasUserVerification: true, isUserVerified: true, automaticPresenceSimulation: true } });
  return (ok) => cdp.send('WebAuthn.setUserVerified', { authenticatorId, isUserVerified: ok });
}

// turnOn sets root up over the API, as the page of another device would, and returns recovery codes.
async function turnOn(station) {
  const { codes } = await station.owner('POST', '/v1/admin/root/recovery-codes', { replace: true });
  await station.owner('POST', '/v1/admin/root');
  return codes;
}

test('setting root up from the link of the station, and unlocking it with a finger', async ({ page, station, traffic }) => {
  const known = await finger(page);
  await page.goto(`${atLocalhost(station)}/#sign-in=${station.token}&root=${await setup(station)}&to=settings/root`);
  await ready(page, 'settings');
  expect(page.url()).not.toContain('root=');
  const root = page.getByTestId('root-page');
  await expect(page.getByTestId('root-line')).toContainText('Root is unlocked here for 1');
  await expect(root.getByRole('button', { name: 'Turn root on' })).toBeDisabled();

  await root.getByRole('button', { name: 'Add this browser' }).click();
  await page.getByRole('dialog').getByRole('textbox').fill('Test browser');
  await page.getByRole('button', { name: 'Go on' }).click();
  await expect(page.getByTestId('root-keys')).toContainText('Test browser');

  await root.getByRole('button', { name: 'Make recovery codes' }).click();
  await expect(page.getByTestId('root-codes').locator('.secret')).toHaveText(/^([a-z2-7]{4}-){3}[a-z2-7]{4}(\s|$)/i);
  await root.getByRole('button', { name: 'I have them' }).click();
  await expect(page.getByTestId('root-codes')).toContainText('10 of 10');
  await root.getByRole('button', { name: 'Turn root on' }).click();
  await expect(page.getByTestId('root-begin')).toContainText('Unlocked here');

  await page.getByRole('button', { name: 'Lock now' }).click();
  await expect(page.getByTestId('root-line')).toHaveCount(0);
  await expect(page.getByTestId('root-begin')).toContainText('Locked');

  // A wrong finger opens nothing, and the page says so.
  await known(false);
  await root.getByRole('button', { name: 'Unlock root' }).click();
  await page.getByRole('button', { name: 'Fingerprint, face or screen lock' }).click();
  await expect(page.getByTestId('root-dialog').getByRole('alert')).toContainText('Nothing changed');
  await known(true);
  await page.getByRole('button', { name: 'Fingerprint, face or screen lock' }).click();
  await expect(page.getByTestId('root-line')).toBeVisible();

  // The proof is in memory only: a reload has none.
  await page.reload();
  await ready(page, 'settings');
  await expect(page.getByTestId('root-line')).toHaveCount(0);
  expect(traffic.requests.filter((r) => r.url.includes('root=')).length).toBe(0);
});

test('what is for owners only asks for root, and goes on after a code', async ({ page, station }) => {
  const codes = await turnOn(station);
  await page.goto(station.link('settings/limits'));
  await ready(page, 'settings');
  await expect(page.getByTestId('root-dialog')).toHaveCount(0); // Reading asks nobody.

  const change = () => page.evaluate(async () => {
    const { replace } = await import(document.querySelector('script[type=module]').src.replace(/app\.js$/, 'lib/api.js'));
    return replace('/v1/admin/agent-access', { mcp: true }).then(() => 'done', (err) => err.code || String(err));
  });
  await page.locator('main h1').click();
  const first = change();
  const box = page.getByTestId('root-dialog');
  await box.getByRole('button', { name: 'Not now' }).click();
  expect(await first).toBe('root_needed');

  await page.locator('main h1').click();
  const second = change();
  await box.getByRole('textbox').fill('aaaa-aaaa-aaaa-aaaa');
  await box.getByRole('button', { name: 'Use the code' }).click();
  await expect(box.getByRole('alert')).toBeVisible();
  await box.getByRole('textbox').fill(codes[0]);
  await box.getByRole('button', { name: 'Use the code' }).click();
  expect(await second).toBe('done');
  await expect(page.getByTestId('root-line')).toBeVisible();
});

test('one more device, and turning root off again', async ({ page, station }) => {
  await turnOn(station);
  await page.goto(`${station.url}/#sign-in=${station.token}&root=${await setup(station)}&to=settings/root`);
  await ready(page, 'settings');
  await page.getByRole('button', { name: 'One more device' }).click();
  await expect(page.getByRole('dialog', { name: 'One more device' })).toContainText('within 15 minutes');
  await page.getByRole('button', { name: 'Close' }).click();
  await expect(page.getByTestId('root-sessions')).toContainText('This login');
  await page.getByRole('button', { name: 'Turn root off' }).click();
  await page.getByRole('dialog').getByRole('button', { name: 'Turn it off' }).click();
  await expect(page.getByTestId('root-begin')).toContainText('Root is off');
  await expect(page.getByTestId('root-begin')).toContainText('task root:setup');
});
