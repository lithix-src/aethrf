const { test, expect, open, ready } = require('../fixture');

// Scenario AI: several radios on one station.
const shelf = { kind: 'rtlsdr', serial: '00000001', name: 'On the shelf' };
const attic = { kind: 'hackrf', serial: '00000000000000000000000000000a11', name: 'In the attic', antenna: { name: 'Discone' } };

async function visit(page, station, where) {
  await page.goto(`${station.url}/#/${where}`);
  await ready(page, where.split(/[/?]/)[0]);
}

test('one radio looks as before', async ({ page, station, traffic }) => {
  await open(page, station);
  await expect(page.getByTestId('radios')).toHaveCount(0);
  await visit(page, station, 'plan');
  await expect(page.getByTestId('radio')).toHaveCount(0);
  await visit(page, station, 'settings/radios');
  await expect(page.getByTestId('one-radio')).toHaveCount(1);
  await expect(page.getByTestId('connected')).toContainText('No other radio is plugged into this computer.');
});

// Scenario BK: restarting a HackRF.
test('restarting the HackRF', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station);
  await visit(page, station, 'settings/radios');
  await page.getByTestId('one-radio').getByRole('button', { name: 'Restart HackRF' }).click();
  await expect(page.getByText('The HackRF is back')).toBeVisible();
  await expect(page.getByRole('button', { name: 'Restart HackRF' })).toBeEnabled();
});

test.describe('with a second radio', () => {
  test.use({ flags: ['-attic'] });

  test('adding it, using it, and removing it', async ({ page, station, traffic }) => {
    await station.idle();
    await open(page, station);
    await visit(page, station, 'settings/radios');
    const found = page.getByTestId('found-radio');
    await expect(found).toHaveCount(2);
    await expect(found.last()).toContainText('Cannot be used');
    await found.first().getByLabel('Name').fill('In the attic');
    await page.waitForTimeout(1500); // The page asks the station again, and the name stays.
    await found.first().getByLabel('Its antenna').fill('Discone');
    await found.first().getByRole('button', { name: 'Add this radio' }).click();
    const card = page.locator('[data-testid="one-radio"][data-id="in-the-attic"]');
    await expect(card).toContainText('Discone');
    await expect(found).toHaveCount(1);

    await visit(page, station, 'plan?recipe=focused_check');
    await page.getByTestId('radio').selectOption({ label: 'In the attic' });
    await expect(page.getByTestId('review')).toContainText('In the attic');
    await page.getByRole('button', { name: 'Start scan' }).click();
    await page.getByRole('link', { name: 'Open the record' }).click();
    await ready(page, 'record');
    await expect(page.getByTestId('provenance')).toContainText('In the attic');
    await visit(page, station, 'records');
    await page.getByTestId('filters').getByLabel(/^Radio/).selectOption({ label: 'In the attic' });
    await expect(page.getByTestId('record')).toHaveCount(1);
    await expect(page.getByTestId('record')).toContainText('In the attic');

    await visit(page, station, 'station');
    await expect(page.getByTestId('radios')).toContainText('In the attic');
    await visit(page, station, 'settings/radios');
    await card.getByRole('button', { name: 'Remove' }).click();
    await page.getByRole('dialog').getByRole('button', { name: 'Remove' }).click();
    await expect(card).toHaveCount(0);
    await expect(found).toHaveCount(2);
  });

  test('both at work, each with its own stop', async ({ page, station, traffic }) => {
    await station.idle();
    await station.call('PUT', '/v1/admin/receivers/attic', attic);
    for (const receiver_id of ['main', 'attic']) {
      await station.call('POST', '/v1/jobs', { profile_id: 'fm_baseline', live: true, receiver_id, start_within_seconds: 60 }, { key: `live-${receiver_id}-1` });
    }
    await open(page, station, 'queue');
    await expect(page.getByTestId('authority')).toContainText('2 receivers at work');
    const now = page.getByTestId('now');
    await expect(now).toContainText('In the attic');
    await expect(now.getByRole('button', { name: 'Stop live' })).toHaveCount(2);
    await now.getByRole('button', { name: 'Stop live' }).last().click();
    await expect(now.getByRole('button', { name: 'Stop live' })).toHaveCount(1);
  });

  test('its pages fit every screen', async ({ page, station }) => {
    await station.idle();
    await station.call('PUT', '/v1/admin/receivers/attic', attic);
    await open(page, station);
    for (const [view, where] of [['station', 'station'], ['settings', 'settings/radios'], ['plan', 'plan'], ['records', 'records'], ['history', 'history'], ['queue', 'queue'], ['live', 'live']]) {
      await page.goto(`${station.url}/#/${where}`);
      await ready(page, view);
      for (const width of [360, 820, 1360]) {
        await page.setViewportSize({ width, height: 800 });
        await expect.poll(() => page.evaluate(() => document.documentElement.scrollWidth), { message: `${where} at ${width}` }).toBeLessThanOrEqual(width);
      }
    }
  });
});

// Scenario AJ: an RTL-SDR beside the HackRF.
test.describe('with an RTL-SDR', () => {
  test.use({ flags: ['-stick'] });

  test('adding it, and scanning only what it receives', async ({ page, station, traffic }) => {
    await station.idle();
    await open(page, station);
    await visit(page, station, 'settings/radios');
    const found = page.getByTestId('found-radio');
    await expect(found).toContainText('RTL-SDR');
    await found.getByLabel('Name').fill('On the shelf');
    await found.getByRole('button', { name: 'Add this radio' }).click();
    await expect(page.locator('[data-testid="one-radio"][data-id="on-the-shelf"]')).toContainText('24 to 1766 MHz');

    await visit(page, station, 'plan?recipe=focused_check');
    await page.getByTestId('radio').selectOption({ label: 'On the shelf' });
    await page.getByRole('button', { name: 'Start scan' }).click();
    await page.getByRole('link', { name: 'Open the record' }).click();
    await ready(page, 'record');
    await expect(page.getByTestId('provenance')).toContainText('On the shelf');
    await expect(page.getByTestId('provenance')).toContainText('Tuner 36.4 dB');

    // The reception check looks at more than this radio receives, and another one can do it.
    await visit(page, station, 'find');
    const check = page.getByTestId('check');
    await expect(check).toContainText('receives only 24 to 1766 MHz');
    await expect(check.getByRole('button', { name: 'Check what I can receive' })).toBeDisabled();
    await check.getByTestId('radio').selectOption({ label: 'Any that is free' });
    await expect(check.getByRole('button', { name: 'Check what I can receive' })).toBeEnabled();
  });
});

// Scenario BC: an RTL-SDR on another computer.
test.describe('with a receiver on another computer', () => {
  test.use({ flags: ['-far'] });

  test('an owner adds its address, and its records say that nobody checked it', async ({ page, station, traffic }) => {
    await station.idle();
    await open(page, station);
    await visit(page, station, 'settings/radios');
    const form = page.getByTestId('elsewhere');
    await form.getByLabel('Its IP address or name').fill('8.8.8.8:1234');
    await form.getByLabel('Name', { exact: true }).fill('On the roof');
    await form.getByRole('button', { name: 'Add this radio' }).click();
    await expect(page.getByRole('alert')).toContainText('private');
    await form.getByLabel('Its IP address or name').fill('192.168.1.20:1234');
    await form.getByRole('button', { name: 'Add this radio' }).click();
    const card = page.locator('[data-testid="one-radio"][data-id="on-the-roof"]');
    await expect(card).toContainText('RTL-SDR on another computer');
    await expect(card).toContainText('192.168.1.20:1234');
    await expect(form.getByLabel('Name', { exact: true })).toHaveValue('');

    // It can get its key later, and the page never shows one.
    await expect(card).toContainText('Not protected');
    await card.getByText('Protect this link').click();
    await card.getByLabel('Its key').fill('rfr_no');
    await card.getByRole('button', { name: 'Use this key' }).click();
    await expect(page.getByRole('alert')).toContainText('share-radio');
    const key = `rfr_${'A'.repeat(85)}Q`;
    await card.getByLabel('Its key').fill(key);
    await card.getByRole('button', { name: 'Use this key' }).click();
    await expect(card).toContainText('Encrypted, and only for your station');
    await expect(card.getByText('Enter a new key')).toBeVisible();
    expect(await page.content()).not.toContain(key);

    await visit(page, station, 'plan?recipe=focused_check');
    await page.getByTestId('radio').selectOption({ label: 'On the roof' });
    await page.getByRole('button', { name: 'Start scan' }).click();
    await page.getByRole('link', { name: 'Open the record' }).click();
    await ready(page, 'record');
    await expect(page.getByTestId('provenance')).toContainText('Nobody could check which radio it was');
    await expect(page.getByTestId('provenance')).not.toContainText('192.168.1.20');
  });
});
