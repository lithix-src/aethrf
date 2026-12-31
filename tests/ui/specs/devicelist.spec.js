const { part, test, expect, open, ready } = require('../fixture');

// Scenario CB: one list of the owner's devices. The place is the Royal Observatory in Greenwich.
test.use({ geolocation: { latitude: 51.4779, longitude: 0, accuracy: 20 }, permissions: ['geolocation'] });

const app = { kind: 'app', version: '0.5.0', pace_seconds: 300, senses: [{ sense: 'wifi', state: 'on' }, { sense: 'bluetooth', state: 'cannot' }] };
const device = (page, name) => page.getByTestId('device').filter({ has: page.getByRole('heading', { name, exact: true }) });
const describe = (station, secret) => async () => {
  const answer = await fetch(`${station.url}/v1/me/device`, { method: 'PUT', headers: { Authorization: `Bearer ${secret}` }, body: JSON.stringify(app) });
  return answer.ok ? answer.json() : answer.status;
};
const listed = (station) => station.owner('GET', '/v1/admin/device-logins');

test('a device is asked for less, learns it, and is ended when it is lost', async ({ page, station, traffic }) => {
  const garden = await station.owner('POST', '/v1/admin/clients', { name: 'garden', kind: 'standalone', scopes: ['report'], profiles: [] });
  const say = describe(station, garden.secret);
  await say();
  await open(page, station, 'station');
  await page.goto(`${station.url}/#/settings/devices`);
  const it = device(page, 'garden');
  await expect(it).toContainText('App 0.5.0');
  await expect(it).toContainText('Wi-Fi on, Bluetooth cannot look now');
  await expect(it).toContainText('Reports only');
  const own = page.getByTestId('device').filter({ hasText: 'This login' });
  await expect(own).toHaveCount(1);
  await expect(own.getByRole('button', { name: /End/ })).toHaveCount(0);
  expect(traffic.requests.filter((r) => r.method !== 'GET')).toEqual([]);

  await it.getByText('Ask it for less').click();
  await it.getByLabel('Leave out Wi-Fi').click();
  await expect(it.getByTestId('knows')).toContainText('It does not know yet');
  await it.getByLabel('Report at most').selectOption('3600');
  await expect(it.getByTestId('knows')).toContainText('and to leave out Wi-Fi');
  expect(await say()).toEqual({ paused: false, pace_seconds: 3600, off: ['wifi'] });
  await page.reload();
  await expect(it.getByTestId('knows')).toContainText('It knows');

  await it.getByRole('button', { name: 'End the access of garden' }).click();
  await page.getByRole('button', { name: 'End it now' }).click();
  await expect(it).toHaveCount(0);
  expect(await say()).toBe(401);
  await expect(own).toHaveCount(1);
});

test('this page as a device does what it is asked, and says so', async ({ page, station }) => {
  await open(page, station, 'map');
  const me = (await listed(station)).devices.find((d) => d.last_used_at);
  const ask = (body) => station.owner('PUT', `/v1/admin/device-logins/${me.client_id}/asked`, body);
  await ask({ paused: false, off: ['place'] });
  await part(page, 'Sources');
  const mesh = page.getByTestId('mesh');
  await mesh.getByRole('button', { name: /^Take part with this/ }).click();
  await expect(mesh.getByTestId('asked')).toContainText('to leave out its place');
  await expect.poll(async () => (await station.owner('GET', '/v1/mesh')).sources[0]?.last_report_at).toBeTruthy();
  expect((await station.owner('GET', '/v1/mesh')).places).toEqual([]);
  const said = (await listed(station)).devices.find((d) => d.client_id === me.client_id);
  expect(said.said.kind).toBe('page');
  expect(said.said.senses).toContainEqual({ sense: 'place', state: 'off' });
  expect(said.said_at > said.asked_at).toBe(true);
  await mesh.getByRole('button', { name: 'Stop', exact: true }).click();

  await ask({ paused: true, off: [] });
  const before = (await station.owner('GET', '/v1/mesh')).sources[0];
  await mesh.getByRole('button', { name: /^Take part with this/ }).click();
  await expect(mesh.getByTestId('asked')).toContainText('to report nothing');
  await page.getByPlaceholder('90.3').fill('98.5');
  await page.getByTestId('receive').getByRole('button', { name: 'It comes in' }).click();
  await expect(page.getByText('An owner asked this device not to report that')).toBeVisible();
  expect((await station.owner('GET', '/v1/mesh')).sources[0].last_report_at).toBe(before.last_report_at);
});
