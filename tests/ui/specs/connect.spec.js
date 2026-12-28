const { test, expect, open, go, ready } = require('../fixture');

// Scenario Y: an owner connects an agent, and finds the way without a document.
const setup = (page) => page.getByTestId('agent-setup');

// What an agent program sends first.
const hello = (station, secret) => fetch(`${station.url}/mcp`, {
  method: 'POST', headers: { Authorization: `Bearer ${secret}`, 'Content-Type': 'application/json', Accept: 'application/json, text/event-stream' },
  body: JSON.stringify({ jsonrpc: '2.0', id: 1, method: 'initialize', params: { protocolVersion: '2025-06-18', capabilities: {}, clientInfo: { name: 'test', version: '1' } } }),
});

test('an owner connects an agent from start to finish on one screen', async ({ page, station, traffic }) => {
  await open(page, station);
  await go(page, 'agents');
  await expect(page.getByTestId('agent-access')).toContainText('Off');
  expect((await hello(station, station.token)).status).toBe(404);
  await page.getByRole('button', { name: 'Turn on agent access' }).click();
  await expect(page.getByTestId('agent-access')).toContainText('On');

  await page.getByLabel('Name', { exact: true }).fill('My Agent');
  await expect(page.getByRole('radio', { name: /^Operate/ })).toBeChecked();
  await page.getByRole('button', { name: 'Create login' }).click();
  await expect(setup(page)).toContainText('my-agent');
  await expect(setup(page)).toContainText('shown only once');
  await expect(page.getByTestId('agent-state')).toContainText('Waiting for my-agent');
  const { clients } = await station.call('GET', '/v1/admin/clients');
  expect(clients.find((c) => c.name === 'my-agent')).toMatchObject({ kind: 'standalone', level: 'operate' });

  const text = setup(page).getByTestId('setup-text');
  await expect(text).toContainText(`claude mcp add --transport http aetherrf ${station.url}/mcp`);
  const secret = (await text.textContent()).match(/rfc_\w+/)[0];
  for (const [name, part] of [['LM Studio', '"mcpServers"'], ['VS Code', '"servers"'], ['Another program', `${station.url}/mcp`], ['Your own code', '/v1/station']]) {
    await setup(page).getByRole('radio', { name }).check({ force: true });
    await expect(text).toContainText(part);
    await expect(text).toContainText(secret);
  }

  expect((await hello(station, secret)).status).toBe(200);
  await expect(page.getByTestId('agent-state')).toContainText('my-agent is connected');
  await expect(page.getByTestId('client').filter({ hasText: 'my-agent' })).not.toContainText('Not since the station started');
  await page.reload();
  await ready(page, 'agents');
  await expect(page.locator('main')).not.toContainText(secret);
});

test('one click gives everything that a login can have', async ({ page, station }) => {
  await open(page, station, 'agents');
  await page.getByLabel('Name', { exact: true }).fill('soma');
  await page.getByRole('button', { name: 'Allow everything' }).click();
  await expect(page.getByRole('radio', { name: /^Full/ })).toBeChecked();
  await expect(page.getByRole('checkbox', { name: /finder/ })).toBeChecked();
  await page.getByRole('button', { name: 'Create login' }).click();
  await expect(setup(page)).toBeVisible();
  const { clients } = await station.call('GET', '/v1/admin/clients');
  const soma = clients.find((c) => c.name === 'soma');
  expect(soma.level).toBe('full');
  expect(soma.profiles).toContain('finder');
  // The login is there, but the agent cannot use it yet.
  await expect(page.getByTestId('agent-state')).toContainText('Agent access is off');
});

test('someone with a model such as Ollama is sent to Models', async ({ page, station, traffic }) => {
  await open(page, station, 'agents');
  await page.getByRole('radio', { name: /^A model/ }).check();
  await expect(page.getByRole('button', { name: 'Create login' })).toHaveCount(0);
  await expect(page.getByTestId('use-model')).toContainText('Ollama');
  await page.getByTestId('use-model').getByRole('link', { name: 'Connect a model' }).click();
  await expect(page.getByTestId('no-model')).toBeVisible();
  expect(traffic.requests.filter((r) => r.method !== 'GET')).toEqual([]);
});

test('a system of agents gets a login that makes grants', async ({ page, station }) => {
  await open(page, station, 'agents');
  await page.getByRole('radio', { name: /^A system/ }).check();
  await page.getByLabel('Name', { exact: true }).fill('mycelis');
  await page.getByRole('button', { name: 'Create login' }).click();
  await expect(setup(page).getByTestId('setup-text')).toContainText('/v1/grants');
  const { clients } = await station.call('GET', '/v1/admin/clients');
  expect(clients.find((c) => c.name === 'mycelis').kind).toBe('broker');
});

test('a login that is not an owner cannot connect an agent, and the page says so', async ({ page, station }) => {
  const reader = await station.call('POST', '/v1/admin/clients', { name: 'reader', kind: 'standalone', level: 'read' });
  const manager = await station.call('POST', '/v1/admin/clients', { name: 'manager', kind: 'standalone', level: 'manage' });
  for (const { secret } of [reader, manager]) {
    await page.goto(`${station.url}/#sign-in=${secret}&to=agents`);
    await ready(page, 'agents');
    await expect(page.locator('main')).toContainText('Only the owner can connect an agent');
    await expect(page.getByRole('button', { name: /Create login|Turn on/ })).toHaveCount(0);
  }
});

test('fits a phone, also with a long address in the setup', async ({ page, station }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await open(page, station, 'agents');
  await page.getByLabel('Name', { exact: true }).fill('phone');
  await page.getByRole('button', { name: 'Create login' }).click();
  await expect(setup(page)).toBeVisible();
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
});

test('a system can be allowed to ask the local agent, and its setup says how', async ({ page, station }) => {
  await open(page, station, 'agents');
  await page.getByRole('radio', { name: /^A system/ }).check();
  await page.getByLabel('Name', { exact: true }).fill('mycelis');
  const asks = page.getByRole('checkbox', { name: /ask the local agent/ });
  await expect(asks).not.toBeChecked();
  await asks.check();
  await page.getByRole('button', { name: 'Create login' }).click();
  const text = setup(page).getByTestId('setup-text');
  await expect(text).toContainText('/v1/grants');
  await expect(text).toContainText('/v1/discussions');
  const { clients } = await station.call('GET', '/v1/admin/clients');
  const made = clients.find((c) => c.name === 'mycelis');
  expect(made.kind).toBe('broker');
  expect([...made.scopes].sort()).toEqual(['cancel', 'discuss', 'observe', 'submit']);
});

test('Access & agents offers the same', async ({ page, station }) => {
  await open(page, station);
  await page.goto(`${station.url}/#/settings/access`);
  await page.getByLabel('Name', { exact: true }).fill('asker');
  await page.getByRole('radio', { name: /^Read/ }).check();
  await page.getByRole('checkbox', { name: /ask the local agent/ }).check();
  await page.getByRole('button', { name: 'Add login' }).click();
  await expect(page.getByTestId('secret')).toBeVisible();
  const { clients } = await station.call('GET', '/v1/admin/clients');
  expect([...clients.find((c) => c.name === 'asker').scopes].sort()).toEqual(['discuss', 'observe']);
});
