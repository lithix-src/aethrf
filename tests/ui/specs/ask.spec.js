const { test, expect, open, go } = require('../fixture');

const writes = (traffic) => traffic.requests.filter((r) => r.method !== 'GET').map((r) => `${r.method} ${new URL(r.url).pathname.replace(/dis_[a-z0-9]+/, 'ID')}`);
const field = (page) => page.getByRole('textbox', { name: 'Your question' });
const turns = (page) => page.getByTestId('turn');

async function ask(page, question) {
  await field(page).fill(question);
  await page.getByRole('button', { name: 'Ask', exact: true }).click();
}

test('without a model the first page works as before, and one line says how to add one', async ({ page, station, traffic }) => {
  await open(page, station);
  await expect(page.getByRole('heading', { name: 'Waterfall' })).toBeVisible();
  await expect(page.getByTestId('no-agent')).toContainText('The station needs none');
  await expect(page.getByTestId('ask')).toHaveCount(0);
  await expect(page.getByRole('alert')).toHaveCount(0);
  await page.getByRole('link', { name: 'Set one up' }).click();
  await expect(page.getByTestId('no-model')).toBeVisible();
  expect(writes(traffic)).toEqual([]);
});

test.describe('with a model', () => {
  test.use({ flags: ['-model=agent'] });
  // These are about reading and proposing. What happens by default is in now.spec.js.
  test.beforeEach(({ station }) => station.call('PUT', '/v1/admin/ui-settings', { advanced_rf_controls: false, agent_looks_live: false }));

  test('someone asks on the first page, and sees where the answer comes from', async ({ page, station, traffic }) => {
    await station.idle();
    await open(page, station);
    await expect(page.getByTestId('ask')).toContainText('test-model');
    expect(writes(traffic)).toEqual([]);
    await ask(page, 'What stands out?');
    await expect(turns(page)).toHaveAttribute('data-state', 'answered');
    await expect(page.getByTestId('answer')).toContainText('88 to 108 MHz [2]');
    await expect(page.getByTestId('answer').locator('mark')).toHaveText(/123\.4 MHz/);
    await expect(page.getByTestId('answer').locator('del')).toHaveText('[9]');
    await expect(turns(page)).toContainText('in none of the sources');
    await expect(turns(page)).toContainText(/Read [\d,]+ tokens and wrote [\d,]+/);

    await page.getByRole('button', { name: 'Source 2' }).first().click();
    const source = page.getByRole('dialog', { name: 'Source 2' });
    await expect(source.locator('pre')).toContainText('fm_baseline');
    await source.getByRole('button', { name: 'Close' }).click();
    await source.waitFor({ state: 'detached' });
    await page.getByTestId('sources').locator('summary').click();
    await expect(page.getByTestId('sources').getByRole('listitem')).toHaveCount(4);
    expect(writes(traffic)).toEqual(['POST /v1/discussions']);
  });

  test('a proposed scan starts only on a click', async ({ page, station, traffic }) => {
    await station.idle();
    await open(page, station);
    await ask(page, 'Is there something new?');
    const proposal = page.getByTestId('proposal');
    await expect(proposal).toContainText('Focused anomaly check');
    expect(writes(traffic)).toEqual(['POST /v1/discussions']);
    await proposal.getByRole('button', { name: 'Start this scan' }).click();
    await expect(proposal).toContainText('Observation saved.');
    await expect(proposal.getByRole('link', { name: 'Open the record' })).toBeVisible();
    expect(writes(traffic)).toEqual(['POST /v1/discussions', 'POST /v1/jobs']);
  });

  test('a proposed closer look goes where the model said', async ({ page, station }) => {
    await station.idle();
    await open(page, station);
    await ask(page, 'Scan generally, and decide yourself where to look.');
    const proposal = page.getByTestId('proposal');
    await expect(proposal).toContainText('Closer look, 380 to 390 MHz');
    await proposal.getByRole('button', { name: 'Start this scan' }).click();
    await expect(proposal).toContainText('Observation saved.');
    const { jobs } = await station.call('GET', '/v1/jobs?limit=5');
    expect(jobs.find((j) => j.profile_id === 'look-closer').range).toEqual({ from_hz: 380e6, to_hz: 390e6 });
  });

  test('with the checkbox it scans by itself, and the page remembers that', async ({ page, station, traffic }) => {
    await station.idle();
    await open(page, station);
    const box = page.getByRole('checkbox', { name: 'Let it start scans itself' });
    await expect(box).not.toBeChecked();
    await box.check();
    await expect(page.getByTestId('ask')).toContainText('It may start up to 3 scans');
    await ask(page, 'Look again');
    await expect(turns(page)).toHaveAttribute('data-state', 'answered');
    // The station looks first, and then the model wants another scan.
    await expect(page.getByTestId('started-scan').first()).toContainText('Reception check');
    await expect(page.getByTestId('started-scan').last()).toContainText('Focused anomaly check');
    await expect(page.getByTestId('started-scan').last().getByRole('link', { name: 'Open the record' })).toBeVisible();
    expect(writes(traffic)).toEqual(['POST /v1/discussions']); // The station scanned, not the page.
    const { jobs } = await station.call('GET', '/v1/jobs?limit=1');
    expect(jobs[0].agent_id).toBe('local-agent');
    await expect(page.getByTestId('no-scan')).toHaveCount(0);
    await ask(page, 'What is there?');
    await expect(page.getByTestId('no-scan')).toBeVisible(); // A model can claim a scan that never was.
    await page.reload();
    await expect(box).toBeChecked();
    await box.uncheck();
    await page.reload();
    await expect(box).not.toBeChecked();
  });

  test('a login that may not scan has no such checkbox', async ({ page, station }) => {
    const asker = await station.call('POST', '/v1/admin/clients', { name: 'asker', kind: 'standalone', scopes: ['observe', 'discuss'], profiles: [] });
    await page.goto(`${station.url}/#sign-in=${asker.secret}`);
    await expect(page.getByTestId('ask')).toBeVisible();
    await expect(page.getByRole('checkbox', { name: 'Let it start scans itself' })).toHaveCount(0);
  });

  test('a discussion goes on, stays while someone looks elsewhere, and can be deleted', async ({ page, station }) => {
    await open(page, station);
    await field(page).fill('First question');
    await field(page).press('Enter');
    await expect(turns(page)).toHaveAttribute('data-state', 'answered');
    await ask(page, 'And then?');
    await expect(turns(page)).toHaveCount(2);
    await expect(turns(page).last()).toHaveAttribute('data-state', 'answered');
    await go(page, 'queue');
    await go(page, 'station');
    await expect(turns(page)).toHaveCount(2);
    await page.getByRole('button', { name: 'New discussion' }).click();
    await expect(turns(page)).toHaveCount(0);
    await page.getByTestId('earlier').locator('summary').click();
    await page.getByRole('button', { name: 'Open', exact: true }).click();
    await expect(turns(page)).toHaveCount(2);
    await page.getByRole('button', { name: 'New discussion' }).click();
    await page.getByTestId('earlier').locator('summary').click();
    await page.getByRole('button', { name: 'Delete “First question”' }).click();
    await page.getByRole('button', { name: 'Delete it' }).click();
    await expect(page.getByTestId('earlier')).toHaveCount(0);
  });

  test('a slow answer can be stopped, and nobody loses it by leaving', async ({ page, station }) => {
    await open(page, station);
    await ask(page, 'Think slowly');
    await expect(page.getByTestId('ask').getByRole('status')).toContainText('The model is');
    await page.reload();
    await expect(turns(page)).toHaveAttribute('data-state', 'answering');
    await page.getByRole('button', { name: 'Stop', exact: true }).click();
    await expect(turns(page)).toHaveAttribute('data-state', 'stopped');
    await expect(turns(page)).toContainText('Ask again if you still want an answer');
  });

  test('it fits on a phone', async ({ page, station }) => {
    await page.setViewportSize({ width: 390, height: 844 });
    await open(page, station);
    await ask(page, 'What stands out?');
    await expect(turns(page)).toHaveAttribute('data-state', 'answered');
    expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(390);
  });
});

test('a login without the scope sees nothing of it', async ({ page, station }) => {
  const reader = await station.call('POST', '/v1/admin/clients', { name: 'reader', kind: 'standalone', level: 'read' });
  await page.goto(`${station.url}/#sign-in=${reader.secret}`);
  await expect(page.getByRole('heading', { name: 'Station monitor' })).toBeVisible();
  await expect(page.getByTestId('no-agent')).toHaveCount(0);
  await expect(page.getByTestId('ask')).toHaveCount(0);
});
