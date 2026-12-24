const { test, expect, open, go, ready } = require('../fixture');

// Acceptance criterion 3: who is using the radio, and the owner's way to stop it.
test('an agent is named, can be stopped, and the standing duty stays', async ({ page, station, traffic }) => {
  await station.idle();
  await station.heal(20_000);
  const agent = await station.agent('run-84f');
  await open(page, station, 'queue');
  const job = await agent.scan('scan-0001');
  const strip = page.getByTestId('authority');
  await expect(strip).toContainText('scout');
  await expect(strip).toContainText('run-84f');
  await expect(page.getByTestId('now')).toContainText('scout');
  await expect(page.getByTestId('now')).toContainText('run-84f');

  await strip.getByRole('button', { name: 'Stop observation' }).click();
  await expect(page.getByTestId('stop-status')).toContainText('Stopped at a safe boundary');
  await expect(page.getByTestId('stop-status')).toContainText('fm');
  expect((await station.call('GET', `/v1/jobs/${job.id}`)).state).toBe('cancelled');
  const { duties } = await station.call('GET', '/v1/duties');
  expect(duties.find((d) => d.id === 'fm').state).toBe('active');
  // A reload does not repeat the command.
  const stops = () => traffic.requests.filter((r) => r.method === 'POST').length;
  const sent = stops();
  await page.reload();
  await ready(page, 'queue');
  expect(stops()).toBe(sent);

  await station.heal(300);
  const second = await agent.scan('scan-0002');
  await expect.poll(async () => (await station.call('GET', `/v1/jobs/${second.id}`)).state).toBe('succeeded');
  await go(page, 'records');
  await expect(page.getByTestId('record').first()).toContainText('run-84f');
  await page.getByTestId('record').first().click();
  await expect(page.getByTestId('provenance')).toContainText('scout');
  await expect(page.getByTestId('provenance')).toContainText('run-84f');
  await expect(page.getByTestId('interpretation')).toContainText('No agent has commented');
});

test('the owner enrolls with one click, sees grants, and revokes one alone', async ({ page, station, traffic }) => {
  await station.agent('run-one');
  await station.agent('run-two');
  await open(page, station, 'settings');
  await page.getByRole('link', { name: 'Access & agents' }).click();
  await expect(page.getByTestId('connections')).toContainText('Off');
  const row = (run) => page.getByTestId('grant').filter({ hasText: run });
  await expect(row('run-one')).toContainText(/14:\d\d|15:00/);
  await expect(row('run-one')).toContainText('fm_baseline');
  await row('run-one').getByRole('button', { name: 'Revoke' }).click();
  await page.getByRole('button', { name: 'Revoke now' }).click();
  await expect(row('run-one')).toContainText('revoked');
  await expect(row('run-two')).toContainText('active');

  await page.getByLabel('Name', { exact: true }).fill('soma');
  await page.getByRole('radio', { name: /^Full/ }).check();
  await page.getByRole('button', { name: 'Add login' }).click();
  await expect(page.getByTestId('secret')).toContainText('rfc_');
  await expect(page.getByTestId('client').filter({ hasText: 'soma' })).toContainText('full');
  const { clients } = await station.call('GET', '/v1/admin/clients');
  const soma = clients.find((c) => c.name === 'soma');
  expect(soma.scopes).toHaveLength(6);
  await page.reload();
  await expect(page.getByTestId('client').filter({ hasText: 'soma' })).toBeVisible();
  await expect(page.locator('main')).not.toContainText('rfc_');
});

test('names from outside are text, never markup', async ({ page, station, traffic }) => {
  const agent = await station.agent('<img src=x onerror=alert(1)>');
  const job = await agent.scan('scan-0001');
  await expect.poll(async () => (await station.call('GET', `/v1/jobs/${job.id}`)).state).toBe('succeeded');
  await open(page, station, 'records');
  await expect(page.getByTestId('record').first()).toContainText('<img src=x');
  await expect(page.locator('main img')).toHaveCount(0);
});

test('the emergency stop holds everything until the owner releases it', async ({ page, station, traffic }) => {
  await open(page, station, 'queue');
  await page.getByRole('button', { name: 'Emergency stop' }).click();
  await page.getByRole('button', { name: 'Hold the receiver' }).click();
  await expect(page.getByTestId('hold')).toContainText('held');
  expect((await station.call('GET', '/v1/station')).hold).toBeTruthy();
  await page.getByTestId('hold').getByRole('button', { name: 'Release' }).click();
  await expect(page.getByTestId('hold')).toHaveCount(0);
});
