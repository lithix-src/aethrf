const { test, expect, open, ready } = require('../fixture');

// Scenario AC: every page fits the screen that it is on, and a phone can do what a computer can.
const screens = [['station', 'station'], ['signals', 'signals'], ['find', 'find'], ['live', 'live'], ['map', 'map'], ['history', 'history'], ['queue', 'queue'], ['records', 'records'], ['recipes', 'recipes'],
  ['agents', 'agents'], ['settings', 'settings'], ['settings', 'settings/access'], ['settings', 'settings/models'], ['settings', 'settings/limits'], ['settings', 'settings/voice'], ['settings', 'settings/remotes'], ['settings', 'settings/phone'], ['settings', 'settings/root'], ['settings', 'settings/devices'], ['setup', 'setup'], ['health', 'health'], ['plan', 'plan'], ['look', 'look?visual=map'], ['look', 'look?frequency_hz=94900000'], ['look', 'look?visual=activity&frequency_hz=98500000']];
const sizes = [[360, 740], [844, 390], [820, 1180], [1100, 800], [1360, 900], [1920, 1080]];
const phone = { viewport: { width: 390, height: 844 }, hasTouch: true, isMobile: true };

// What sticks out of the screen, except in a box that scrolls by itself.
const outside = (page) => page.evaluate(() => {
  const boxed = (el) => { for (let p = el.parentElement; p; p = p.parentElement) if (p !== document.documentElement && getComputedStyle(p).overflowX !== 'visible') return true; return false; };
  const wide = [...document.querySelectorAll('body *')].filter((el) => { const b = el.getBoundingClientRect(); return b.width && (b.right > innerWidth + 1 || b.left < -1) && !boxed(el) && !el.closest('svg'); });
  if (document.documentElement.scrollWidth > innerWidth) wide.push(document.documentElement);
  return wide.map((el) => `${el.tagName} ${el.className}`).slice(0, 3);
});
const screensLong = (page) => page.evaluate(() => document.documentElement.scrollHeight / innerHeight);

test('no page is wider than its screen', async ({ page, station }) => {
  test.setTimeout(120_000);
  await station.idle();
  await station.agent('run-1');
  await open(page, station);
  for (const [view, where] of screens) {
    await page.goto(`${station.url}/#/${where}`);
    await ready(page, view);
    for (const [width, height] of sizes) {
      await page.setViewportSize({ width, height });
      await expect.poll(() => outside(page), { message: `${where} at ${width}` }).toEqual([]);
    }
  }
});

test.describe('on a phone', () => {
  test.use(phone);

  test('the menu shows every screen, says where one is, and closes by itself', async ({ page, station, traffic }) => {
    await open(page, station);
    const menu = page.getByRole('button', { name: 'Menu' });
    const nav = page.getByRole('navigation', { name: 'Screens' });
    await expect(nav.getByRole('link', { name: 'Settings' })).toBeHidden();
    await menu.tap();
    await expect(menu).toHaveAttribute('aria-expanded', 'true');
    await expect(nav.getByRole('link')).toHaveCount(11); // Ten screens, and the health of the station.
    for (const link of await nav.getByRole('link').all()) await expect(link).toBeInViewport();
    await expect(nav.getByRole('link', { name: 'Station', exact: true })).toHaveAttribute('aria-current', '');
    await nav.getByRole('link', { name: 'Records' }).tap();
    await ready(page, 'records');
    await expect(nav.getByRole('link', { name: 'Settings' })).toBeHidden();
    await expect(menu).toHaveAttribute('aria-expanded', 'false');
    // It stays within reach further down, and another screen starts at its top.
    await page.evaluate(() => scrollTo(0, 2000));
    await expect(menu).toBeInViewport();
    await menu.tap();
    await page.keyboard.press('Escape');
    await expect(nav.getByRole('link', { name: 'Settings' })).toBeHidden();
    await menu.tap();
    await nav.getByRole('link', { name: 'Queue' }).tap();
    await ready(page, 'queue');
    expect(await page.evaluate(() => scrollY)).toBe(0);
  });

  test('a finger can hit every control', async ({ page, station }) => {
    await open(page, station);
    for (const [view, where] of screens) {
      await page.goto(`${station.url}/#/${where}`);
      await ready(page, view);
      const small = await page.evaluate(() => [...document.querySelectorAll('main .button, main select, main input:not([type="checkbox"], [type="radio"], [type="range"]), main .tabs a, main summary, .strip .button, .top .button')]
        .filter((el) => { const b = el.getBoundingClientRect(); return b.width && b.height < 40; }).map((el) => `${el.tagName} ${el.className} ${el.textContent.slice(0, 20)}`));
      expect(small, where).toEqual([]);
      // A browser on a phone zooms in on a field with smaller text, and stays there.
      const tiny = await page.evaluate(() => [...document.querySelectorAll('main input, main select, main textarea')].filter((el) => parseFloat(getComputedStyle(el).fontSize) < 16).length);
      expect(tiny, where).toBe(0);
    }
  });

  test('records read as blocks, with a name for each value', async ({ page, station }) => {
    await station.idle();
    await open(page, station, 'records');
    const first = page.getByTestId('record').first();
    await expect(first).toBeVisible();
    expect((await first.boundingBox()).height).toBeLessThan(230);
    expect(await screensLong(page)).toBeLessThan(7);
    await page.goto(`${station.url}/#/settings/access`);
    await ready(page, 'settings');
    await expect(page.getByTestId('client').first().locator('td').nth(1)).toHaveAttribute('data-label', 'Kind');
    expect(await page.locator('.scroll').evaluateAll((all) => all.every((el) => el.scrollWidth <= el.clientWidth + 1))).toBe(true);
  });

  test('the emergency stop, a live view and a scan work as on a computer', async ({ page, station }) => {
    await station.idle();
    await open(page, station);
    await page.getByRole('button', { name: 'Go live' }).first().tap();
    await expect(page.getByTestId('live-bar')).toContainText('Live');
    expect(await outside(page)).toEqual([]);
    await page.getByTestId('live-bar').getByRole('button', { name: 'Stop' }).tap();
    await expect(page.getByTestId('live-over')).toBeVisible();
    await page.goto(`${station.url}/#/plan`);
    await ready(page, 'plan');
    await page.getByRole('button', { name: 'Start scan' }).tap();
    await expect(page.getByTestId('outcome')).toContainText('Observation saved', { timeout: 15_000 });
    await page.getByRole('button', { name: 'Emergency stop' }).tap();
    await page.getByRole('button', { name: 'Hold the receiver' }).tap();
    await expect(page.getByTestId('hold')).toBeVisible();
    await page.getByTestId('hold').getByRole('button', { name: 'Release' }).tap();
    await expect(page.getByTestId('hold')).toHaveCount(0);
  });
});

test.describe('the Models page', () => {
  test.use({ flags: ['-model=choose'] });
  test('is short: a line for each model, and one screen once it is chosen', async ({ page, station }) => {
    await open(page, station, 'settings');
    await page.getByRole('link', { name: 'Models', exact: true }).click();
    await page.getByRole('button', { name: 'Show its models' }).click();
    const offers = page.getByTestId('offer');
    await expect(offers).toHaveCount(4);
    for (const offer of await offers.all()) expect((await offer.boundingBox()).height).toBeLessThan(90);
    expect(await screensLong(page)).toBeLessThan(1.25);
    await offers.first().locator('summary').click();
    await expect(offers.first().getByText('Quantization')).toBeVisible();
    await page.getByRole('button', { name: 'Use qwen3:8b' }).click();
    await expect(page.getByTestId('model')).toContainText('Ready');
    expect(await screensLong(page)).toBeLessThanOrEqual(1.05);
    await page.setViewportSize({ width: 390, height: 844 });
    expect(await screensLong(page)).toBeLessThan(2);
  });

  test('many models: the best first, and the rest on a click', async ({ page, station }) => {
    await page.route('**/v1/admin/connections/model/models', async (route) => {
      const answer = await route.fetch();
      const list = await answer.json();
      list.models = [...list.models, ...Array.from({ length: 8 }, (_, i) => ({ ...list.models.at(-1), name: `more-${i}` }))];
      await route.fulfill({ response: answer, json: list });
    });
    await open(page, station, 'settings');
    await page.getByRole('link', { name: 'Models', exact: true }).click();
    await page.getByRole('button', { name: 'Show its models' }).click();
    await expect(page.getByTestId('offer')).toHaveCount(6);
    await expect(page.getByTestId('offer').first()).toContainText('qwen3:8b');
    await page.getByRole('button', { name: 'Show all 12 models' }).click();
    await expect(page.getByTestId('offer')).toHaveCount(12);
  });
});

test.describe('from another device', () => {
  test.use({ ...phone, flags: ['-direct'], ignoreHTTPSErrors: true });
  test('the encrypted port has the whole page, and Settings says how to get there', async ({ page, station, traffic }) => {
    await station.idle();
    await page.goto(`${station.phone}/#sign-in=${station.token}&to=settings/phone`);
    await ready(page, 'settings');
    expect(page.url()).toBe(`${station.phone}/#/settings/phone`);
    await expect(page.getByTestId('direct')).toContainText(station.phone);
    await expect(page.getByTestId('direct')).toContainText(/([0-9A-F]{2} ){15}/);
    await expect(page.getByTestId('in-front')).toContainText('https://my-pc.example.net');
    await expect(page.locator('main')).toContainText('task phone:link');
    await page.goto(`${station.phone}/#/live`);
    await ready(page, 'live');
    await page.getByRole('button', { name: 'Go live' }).first().tap();
    await expect(page.getByTestId('live-bar')).toContainText('Live');
    await page.getByTestId('live-bar').getByRole('button', { name: 'Stop' }).tap();
    await expect(page.getByTestId('live-over')).toBeVisible();
  });
});

test('Settings says that no way in is open, and what to run', async ({ page, station, traffic }) => {
  await open(page, station);
  await page.goto(`${station.url}/#/settings/phone`);
  await ready(page, 'settings');
  await expect(page.getByTestId('in-front')).toContainText('Off');
  await expect(page.getByTestId('direct')).toContainText('Off');
  await expect(page.locator('main')).toContainText('task phone:tailscale');
  await expect(page.locator('main')).toContainText('task phone:direct');
  expect(traffic.requests.filter((r) => r.method !== 'GET')).toEqual([]);
  const reader = await station.call('POST', '/v1/admin/clients', { name: 'reader', kind: 'standalone', level: 'read' });
  await page.goto('about:blank');
  await page.goto(`${station.url}/#sign-in=${reader.secret}&to=settings/phone`);
  await ready(page, 'settings');
  await expect(page.locator('main')).toContainText('This login cannot see settings');
});
