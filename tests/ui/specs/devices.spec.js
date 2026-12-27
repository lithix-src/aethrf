const { test, expect, open, ready } = require('../fixture');

test.use({ flags: ['-aircraft'] });

const secrets = ['50691', '0Z01101Z0010', '0D5F1A2', '9AB37C55', '7734148829', '21898a'];
const text = (page) => page.evaluate(() => document.body.innerText);

async function visit(page, station, where) {
  await open(page, station, 'records');
  await page.goto(`${station.url}/#/${where}`);
  await ready(page, where.split(/[/?]/)[0]);
}

test('sensors, remotes and what nobody knows are shown apart', async ({ page, station, traffic }) => {
  await station.idle();
  await visit(page, station, 'find/sensors-433');
  await expect(page.getByTestId('expect')).toContainText('code of a remote is never shown');
  await page.getByRole('button', { name: 'Read sensors and remotes for 2 min' }).click();
  await expect(page.getByTestId('outcome')).toContainText('Observation saved.', { timeout: 15_000 });
  await page.getByRole('link', { name: 'Open the record' }).click();
  await ready(page, 'record');
  const contents = page.getByTestId('contents');
  for (const badge of ['1 sensor', '2 remotes', '1 not recognized']) await expect(contents.locator('.tags').first()).toContainText(badge);
  const sensor = contents.getByTestId('sensor').getByRole('row').nth(1);
  for (const part of ['Thermometer', 'Acurite-Tower', '11524', '25.4 °C', '52 %', 'Battery low', 'Checked']) await expect(sensor).toContainText(part);
  const remotes = contents.getByTestId('remote');
  await expect(remotes).toContainText('Changes every time');
  await expect(remotes).toContainText('Same every time');
  await expect(remotes).toContainText('The code is not kept');
  await expect(contents.getByTestId('other')).toContainText('only a guess');
  await contents.getByText('What the values mean').click();
  await expect(contents.getByTestId('meaning')).toContainText('one press');
  const shown = await text(page);
  for (const s of secrets) expect(shown).not.toContain(s);
  await visit(page, station, 'records?holds=devices');
  await expect(page.getByTestId('newest')).toContainText('Thermometer');
  await expect(page.getByTestId('record')).toContainText('1 sensor, 2 remotes, 1 not recognized, from 5 messages');
});

test('registering a remote by pressing it', async ({ page, station, traffic }) => {
  await station.idle();
  await visit(page, station, 'find/sensors-433');
  await page.getByTestId('own-remote').getByRole('link', { name: 'Register my remote' }).click();
  await ready(page, 'settings');
  await expect(page.getByLabel('Frequency')).toHaveValue('433920000');
  const guide = page.getByTestId('discovery');
  await guide.getByRole('button', { name: 'Start listening' }).click();
  await expect(guide).toContainText('Press your remote 3 times');
  await expect(guide).toContainText('1 of 3 heard');
  await expect(guide).toContainText('This is what the station heard', { timeout: 15_000 });
  await expect(guide).toContainText('Generic-Remote');
  expect(await text(page)).not.toContain('50691');
  await expect(page.getByTestId('my-remote')).toHaveCount(0); // Hearing it is not enough.
  await guide.getByLabel('Name').fill('My gate');
  await page.waitForTimeout(1500); // The page asks the station again, and the name stays.
  await guide.getByRole('button', { name: 'It is mine, register it' }).click();
  const mine = page.getByTestId('my-remote');
  await expect(mine).toContainText('My gate');
  expect(await text(page)).not.toContain('50691');
  await mine.getByRole('button', { name: 'Show the code' }).click();
  await expect(mine.getByTestId('code')).toContainText('50691');
  await mine.getByRole('button', { name: 'Hide the code' }).click();
  expect(await text(page)).not.toContain('50691');

  await station.idle();
  await station.call('POST', '/v1/jobs', { profile_id: 'find-devices-433', start_within_seconds: 60 }, { key: 'read-again' });
  await expect.poll(async () => (await station.call('GET', '/v1/observations?holds=devices')).observations.length, { timeout: 15_000 }).toBe(2);
  await visit(page, station, 'records?holds=devices');
  await expect(page.getByTestId('newest').getByTestId('remote')).toContainText('My gate');
  await visit(page, station, 'settings/remotes');
  await page.setViewportSize({ width: 390, height: 844 });
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
  await mine.getByRole('button', { name: 'Remove' }).click();
  await page.getByRole('dialog').getByRole('button', { name: 'Remove' }).click();
  await expect(mine).toHaveCount(0);
});

test('other logins cannot register remotes', async ({ page, station, traffic }) => {
  const { secret } = await station.call('POST', '/v1/admin/clients', { name: 'helper', kind: 'standalone', level: 'full' });
  await open(page, { ...station, link: (view) => station.link(view).replace(station.token, secret) }, 'records');
  await page.goto(`${station.url}/#/settings/remotes`);
  await ready(page, 'settings');
  await expect(page.locator('main')).toContainText('Only an owner can do this');
  await expect(page.getByRole('button', { name: 'Start listening' })).toHaveCount(0);
});

test('watching sensors and remotes live', async ({ page, station, traffic }) => {
  await station.idle();
  await visit(page, station, 'find/sensors-433');
  await page.getByRole('button', { name: 'Read sensors and remotes live' }).click();
  await ready(page, 'live');
  await expect(page.getByTestId('sensor')).toContainText('25.4 °C');
  await expect(page.getByTestId('remote')).toContainText('The code is not kept');
  await page.getByTestId('live-bar').getByRole('button', { name: 'Stop' }).click();
  await expect(page.getByTestId('live-over').getByRole('link', { name: 'Open the record' })).toBeVisible();
});
