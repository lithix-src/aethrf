const { test, expect, open } = require('../fixture');

// Scenario BN on the page: an arranged view replaces the usual one, and what keeps the station safe stays.
test.use({ flags: ['-model=agent', '-aircraft'] });

const usual = (page) => page.getByTestId('visuals');
const bar = (page) => page.getByTestId('arranged');
const panels = (page) => page.getByTestId('panel');
const arrange = (station, body, options) => station.call('PUT', '/v1/dashboard/view', body, options);
const three = { panels: [{ panel: 'spectrum_focus', frequency_hz: 98500000 }, { panel: 'geo_map', kind: 'aircraft' }, { panel: 'live_tuner', frequency_hz: 98500000 }] };
async function ask(page, question) {
  await page.getByRole('textbox', { name: 'Your question' }).fill(question);
  await page.getByRole('button', { name: 'Ask', exact: true }).click();
  await expect(page.getByTestId('turn').last()).toHaveAttribute('data-state', 'answered');
}

test('a view shows its panels in place of the usual page, and two buttons lead back', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station);
  await expect(usual(page)).toBeVisible();
  await expect(bar(page)).toHaveCount(0);
  await arrange(station, three);
  await expect(panels(page)).toHaveCount(3);
  await expect(usual(page)).toBeHidden();
  expect(await panels(page).evaluateAll((all) => all.map((p) => p.dataset.panel))).toEqual(['spectrum_focus', 'geo_map', 'live_tuner']);
  await expect(panels(page).nth(0).getByTestId('spectrum')).toBeVisible();
  await expect(panels(page).nth(0)).toContainText('98.5');
  await expect(panels(page).nth(1).getByTestId('missing')).not.toBeEmpty(); // Nobody looked for aircraft.
  await expect(panels(page).nth(2).getByRole('button', { name: 'Listen live' })).toBeVisible();
  await expect(bar(page)).toContainText('Arranged by');
  // The large one is on the left, and the others are to its right.
  const [a, b, c] = await Promise.all([0, 1, 2].map((i) => panels(page).nth(i).boundingBox()));
  expect(a.x).toBeLessThan(b.x);
  expect(b.x).toBe(c.x);
  expect(b.y).toBeLessThan(c.y);

  await arrange(station, { panels: [{ panel: 'situation_board' }] });
  await expect(panels(page)).toHaveCount(1);
  await expect(panels(page).getByRole('listitem')).toHaveCount(5);
  await bar(page).getByRole('button', { name: 'Previous view' }).click();
  await expect(panels(page)).toHaveCount(3);
  await bar(page).getByRole('button', { name: 'Reset view' }).click();
  await expect(panels(page)).toHaveCount(0);
  await expect(usual(page)).toBeVisible();
  expect((await station.call('GET', '/v1/jobs?limit=1000')).jobs.filter((j) => j.kind === 'commissioned')).toEqual([]);
});

test('every panel draws what its pointers name, and a reload keeps the view', async ({ page, station, traffic }) => {
  await station.idle();
  const [record] = (await station.call('GET', '/v1/observations?profile_id=fm_baseline&limit=1')).observations;
  await arrange(station, { layout: 'stacked', panels: [{ panel: 'waterfall_slice', from_hz: 95000000, to_hz: 101000000, hours: 6 }, { panel: 'band_context', observation_id: record.id }] });
  await open(page, station);
  await expect(panels(page)).toHaveCount(2);
  await expect(panels(page).nth(0).getByTestId('waterfall').locator('canvas')).toBeVisible();
  await expect(panels(page).nth(1)).toContainText('What changed');
  await expect(panels(page).nth(1)).toContainText('What lives here');
  await arrange(station, { panels: [{ panel: 'spectrum_focus', observation_id: record.id, baseline_id: record.id, frequency_hz: 98500000 }] });
  await expect(panels(page)).toHaveCount(1);
  await expect(panels(page).nth(0)).toContainText('Difference');
  await expect(panels(page).nth(0).locator('.line')).toHaveCount(2);
  await page.reload();
  await expect(panels(page)).toHaveCount(1);
});

test('no view hides the emergency stop or the receiver, also far down the page', async ({ page, station }) => {
  await station.idle();
  await arrange(station, three);
  await open(page, station);
  await expect(panels(page)).toHaveCount(3);
  await page.evaluate(() => scrollTo(0, 500));
  await expect(page.getByRole('button', { name: 'Emergency stop' })).toBeInViewport();
  const rail = page.getByTestId('rail');
  await expect(rail.getByRole('heading', { name: 'Receiver' })).toBeInViewport();
  await expect(rail).toContainText('Next sweep');
  await expect(rail.getByTestId('playing')).toContainText('Nothing');
  await expect(rail.getByTestId('voice')).toHaveCount(1); // The place for the voice of the station.
});

test('the rail says what plays, and its switch is the one at the chat', async ({ page, station }) => {
  await station.idle();
  await arrange(station, { panels: [{ panel: 'live_tuner', frequency_hz: 98500000 }] });
  await open(page, station);
  const rail = page.getByTestId('rail');
  const box = page.getByRole('checkbox', { name: 'Let it start scans itself' });
  const lever = rail.getByRole('switch', { name: 'The local agent may start scans' });
  await expect(lever).toHaveAttribute('aria-checked', String(await box.isChecked()));
  await box.uncheck();
  await expect(lever).toHaveAttribute('aria-checked', 'false');
  await lever.click();
  await expect(box).toBeChecked();
  await panels(page).getByRole('button', { name: 'Listen live' }).click();
  await expect(panels(page).getByTestId('listening')).toContainText('98.5 MHz');
  await expect(rail.getByTestId('playing')).toContainText('98.5 MHz');
  await expect(page).toHaveURL(/station$/);
});

test('the chat arranges and resets, and what was just asked for is shown at once', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station);
  await ask(page, 'Show me the situation board');
  await expect(panels(page)).toHaveCount(1);
  await expect(bar(page)).toContainText('local agent');
  await ask(page, 'reset the view');
  await expect(panels(page)).toHaveCount(0);
  await expect(usual(page)).toBeVisible();
  await page.getByRole('button', { name: 'Situation board', exact: true }).click();
  await expect(panels(page)).toHaveAttribute('data-panel', 'situation_board');
});

test('someone who uses the page keeps what they see until they want the new view', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  await page.getByTestId('signals').getByRole('button').first().click();
  const login = await station.call('POST', '/v1/admin/clients', { name: 'wall', kind: 'standalone', scopes: ['observe', 'arrange'], profiles: [] });
  await arrange(station, three, { token: login.secret });
  const offer = page.getByTestId('offered');
  await expect(offer).toContainText('arranged');
  await expect(usual(page)).toBeVisible();
  await offer.getByRole('button', { name: 'Show it' }).click();
  await expect(panels(page)).toHaveCount(3);
});

test('a login that may not arrange can leave the view on its own page', async ({ page, station }) => {
  await station.idle();
  await arrange(station, three);
  const reader = await station.call('POST', '/v1/admin/clients', { name: 'reader', kind: 'standalone', scopes: ['observe'], profiles: [] });
  await page.goto(`${station.url}/#sign-in=${reader.secret}`);
  await expect(panels(page)).toHaveCount(3);
  await expect(page.getByRole('button', { name: 'Reset view' })).toHaveCount(0);
  await bar(page).getByRole('button', { name: 'Leave it on this page' }).click();
  await expect(usual(page)).toBeVisible();
  await expect(panels(page)).toHaveCount(0);
  expect((await station.call('GET', '/v1/dashboard')).view.panels).toHaveLength(3);
  await page.getByTestId('offered').getByRole('button', { name: 'Show it' }).click();
  await expect(panels(page)).toHaveCount(3);
});

test('an arranged page fits every screen, and a phone keeps the stop in sight', async ({ page, station }) => {
  await station.idle();
  await arrange(station, { ...three, layout: 'columns' });
  await open(page, station);
  await expect(panels(page)).toHaveCount(3);
  for (const [width, height] of [[360, 740], [844, 390], [820, 1180], [1100, 800], [1360, 900], [1920, 1080]]) {
    await page.setViewportSize({ width, height });
    await expect.poll(() => page.evaluate(() => document.documentElement.scrollWidth - innerWidth), { message: `at ${width}` }).toBeLessThanOrEqual(0);
    await page.evaluate(() => scrollTo(0, 900));
    await expect(page.getByRole('button', { name: 'Emergency stop' })).toBeInViewport();
  }
});
