const { test, expect, open } = require('../fixture');

// Scenario CC: asking a phone, and finding it. The phone is a script, and its place is the Royal Observatory in Greenwich.
const device = (page, name) => page.getByTestId('device').filter({ has: page.getByRole('heading', { name, exact: true }) });

// pocket is a phone that offers something. It answers only when the test says so.
async function pocket(station, offers) {
  const made = await station.owner('POST', '/v1/admin/clients', { name: 'pocket', kind: 'standalone', scopes: ['report'], profiles: [] });
  const call = (method, where, body) => station.call(method, `/v1/me/device${where}`, body, { token: made.secret });
  await call('PUT', '', { kind: 'app', version: '1.0.0', paused: false, senses: [{ sense: 'wifi', state: 'on' }], offers });
  return { id: made.id, call, asked: async () => (await call('GET', '/requests')).requests, reply: (one, body) => call('POST', `/requests/${one.request_id}`, body) };
}

test('a trusted phone looks again, asks its person, and a silent one is never nothing found', async ({ page, station, traffic }) => {
  const phone = await pocket(station, [{ offer: 'look', how: 'itself' }, { offer: 'ask', how: 'tap' }]);
  await open(page, station, 'station');
  await page.goto(`${station.url}/#/settings/devices`);
  const it = device(page, 'pocket');
  await expect(it).toContainText('If asked, it looks again after a tap, asks its person after a tap.');
  expect(traffic.requests.filter((r) => r.method !== 'GET')).toEqual([]);

  await it.getByRole('switch', { name: 'Trust it' }).click();
  await expect(it).toContainText('If asked, it looks again, asks its person after a tap.');
  await it.getByRole('button', { name: 'Look again' }).click();
  await expect(it.getByTestId('became')).toContainText('It did not fetch this yet');
  const [look] = await phone.asked();
  expect(look.tap).toBe(false);
  await phone.reply(look, { state: 'done', looked_at: new Date().toISOString() });

  await it.getByRole('button', { name: 'Ask its person' }).click();
  await page.getByRole('dialog').getByRole('textbox').fill('98.5');
  await page.getByRole('dialog').getByRole('button', { name: 'Ask', exact: true }).click();
  await expect(it.getByTestId('became')).toContainText('Do you receive 98.5 MHz here?');
  await expect(it.getByTestId('became')).toContainText('It looked');
  const [question] = await phone.asked();
  await phone.reply(question, { state: 'done', answer: 'yes' });
  await page.reload();
  await expect(it.getByTestId('became')).toContainText('Yes. Asked');
  await expect(it.getByRole('button', { name: 'Find it' })).toHaveCount(0); // It does not offer that.
});

test('a lost phone is found by root, and its place goes with the search', async ({ page, station }) => {
  const phone = await pocket(station, [{ offer: 'find', how: 'itself' }]);
  await station.owner('PUT', `/v1/admin/device-logins/${phone.id}/trust`, { trusted: true });
  const { codes } = await station.owner('POST', '/v1/admin/root/recovery-codes', { replace: true });
  await station.owner('POST', '/v1/admin/root');
  await open(page, station, 'station');
  await page.goto(`${station.url}/#/settings/devices`);
  const it = device(page, 'pocket');
  await it.getByRole('button', { name: 'Find it' }).click();
  await page.getByRole('button', { name: 'Look for it' }).click();
  const unlock = page.getByTestId('root-dialog');
  await unlock.getByRole('textbox').fill(codes[0]);
  await unlock.getByRole('button', { name: 'Use the code' }).click();
  await expect(it.getByTestId('finding')).toContainText('It did not answer yet. It may be off, or have no network.');

  const [search] = await phone.asked();
  expect(search.kind).toBe('find');
  await phone.reply(search, { state: 'taken', found: { latitude: 51.4779, longitude: -0.0015, accuracy_m: 12, found_at: new Date().toISOString(), battery_percent: 34 } });
  await it.getByRole('button', { name: 'Let it ring' }).click();
  expect((await phone.asked())[0].find.ring).toBe(1);
  await expect(it.getByTestId('finding')).toContainText('34 percent');
  await expect(it.getByTestId('map').getByTestId('marker')).toHaveAttribute('aria-label', /^pocket, within 12 m/);

  await it.getByRole('button', { name: 'End the search' }).click();
  await expect(it.getByTestId('map')).toHaveCount(0);
  await expect(it.getByTestId('finding')).toContainText('No place is known.');
  expect(await phone.asked()).toEqual([]);
});
