const { test, expect, open, ready } = require('../fixture');

// WP15: pictures of the space station appear line by line, stay in the record and can be saved.
test.use({ flags: ['-space'] });

const jobs = async (station) => (await station.call('GET', '/v1/jobs?limit=1000')).jobs.filter((j) => j.kind === 'commissioned');
// lines counts how many rows of a canvas have something in them. What did not arrive is transparent.
const lines = (canvas) => canvas.evaluate((c) => {
  const { data } = c.getContext('2d').getImageData(5, 0, 1, c.height);
  return Array.from({ length: c.height }, (_, y) => data[4 * y + 3]).filter((a) => a > 0).length;
});

test('a picture grows line by line, and what there is of it is kept', async ({ page, station }) => {
  await station.idle();
  await open(page, station, 'live');
  const chooser = page.getByTestId('picture-chooser');
  await expect(chooser).toContainText('only on a few announced days');
  await expect(chooser).toContainText('This station does not know when that is');
  expect(await jobs(station)).toHaveLength(0); // Opening the screen starts nothing.
  await chooser.getByRole('button', { name: 'Look live on 437.55 MHz' }).click();

  const card = page.getByTestId('live-pictures');
  await expect(card).toContainText('437.55 MHz');
  await expect(card).toContainText('Receiving picture 1');
  await expect(card).toContainText('Something is being sent');
  const canvas = card.locator('canvas').first();
  await expect.poll(() => lines(canvas)).toBeGreaterThan(5);
  const before = await lines(canvas);
  await expect.poll(() => lines(canvas)).toBeGreaterThan(before);
  await expect(page.getByTestId('now-playing')).toHaveCount(0); // It is no sound.

  // It goes on while another screen is open, and is still there afterwards.
  await page.evaluate(() => { location.hash = '#/look?frequency_hz=437550000&visual=pictures'; });
  await ready(page, 'look');
  await expect(page.getByTestId('look').getByTestId('live-pictures')).toContainText('Receiving picture 1');
  expect(await lines(page.getByTestId('look').locator('.shot canvas').first())).toBeGreaterThan(before);

  await page.evaluate(() => { location.hash = '#/live'; });
  await ready(page, 'live');
  await page.getByTestId('live-bar').getByRole('button', { name: 'Stop' }).click();
  await page.getByRole('link', { name: 'Open the record' }).click();
  await ready(page, 'record');
  await expect(page.getByTestId('description')).toContainText('1 picture came. Parts of one are missing.');
  const kept = page.getByTestId('picture');
  await expect(kept).toHaveCount(1);
  await expect(kept).toContainText('of 240 lines arrived. The others stay empty.');
  await expect.poll(() => kept.locator('img').evaluate((i) => i.naturalWidth)).toBe(320);
});

test('the finder looks for them, and the record shows and saves each', async ({ page, station }) => {
  await station.idle();
  await open(page, station, 'find');
  await page.goto(`${station.url}/#/find/space-pictures-437`);
  const space = page.getByTestId('space');
  await expect(space.getByRole('link', { name: 'announced days' })).toHaveAttribute('href', /^https:\/\/www\.ariss\.org\//);
  await space.getByRole('button', { name: 'Look for 10 min' }).click();
  await expect(space.getByRole('link').last()).toHaveAttribute('href', /#\/record\//, { timeout: 15_000 });
  await page.goto(`${station.url}/#/records?holds=pictures`);
  await ready(page, 'records');
  await expect(page.getByTestId('record')).toContainText('14 pictures from the space station');
  await page.getByTestId('record').getByRole('link').first().click();
  await ready(page, 'record');
  const all = page.getByTestId('picture');
  await expect(all).toHaveCount(14);
  await expect(all.first()).toContainText('Robot 36 · 437.55 MHz');
  await expect.poll(() => all.last().locator('img').evaluate((i) => i.naturalHeight)).toBe(240);
  const saved = page.waitForEvent('download');
  await all.first().getByRole('button', { name: 'Save' }).click();
  expect((await saved).suggestedFilename()).toMatch(/\.png$/);
});

test.describe('on a phone', () => {
  test.use({ viewport: { width: 360, height: 740 }, hasTouch: true, isMobile: true });

  test('the other frequency is empty, says so, and everything fits', async ({ page, station }) => {
    await station.idle();
    await open(page, station, 'live');
    await page.getByRole('button', { name: 'Look live on 145.8 MHz' }).click();
    const card = page.getByTestId('live-pictures');
    await expect(card).toContainText('Nothing on the air');
    await expect(card).toContainText('No picture yet');
    expect(await page.evaluate(() => document.documentElement.scrollWidth - innerWidth)).toBeLessThanOrEqual(0);
    await page.getByTestId('live-bar').getByRole('button', { name: 'Stop' }).click();
    await page.getByRole('link', { name: 'Open the record' }).click();
    await ready(page, 'record');
    await expect(page.getByTestId('contents')).toContainText('That does not mean that none was sent');
  });
});

test.describe('without a radio that can', () => {
  test.use({ flags: [] });

  test('the page says why', async ({ page, station }) => {
    await open(page, station, 'live');
    await expect(page.getByTestId('picture-chooser')).toContainText('No radio of this station can receive these pictures now');
    await open(page, station, 'find');
    await page.goto(`${station.url}/#/find/space-pictures-437`);
    await expect(page.getByText('No radio here can receive the pictures now')).toBeVisible();
  });
});

test.describe('asked of the local agent', () => {
  test.use({ flags: ['-model=agent', '-space'] });

  test('they grow above the chat', async ({ page, station }) => {
    await station.idle();
    await open(page, station);
    await page.getByRole('textbox', { name: 'Your question' }).fill('look for pictures from the space station');
    await page.getByRole('button', { name: 'Ask', exact: true }).click();
    const card = page.getByTestId('on-air').getByTestId('live-pictures');
    await expect(card).toContainText('Receiving picture 1');
    await expect.poll(() => lines(card.locator('canvas').first())).toBeGreaterThan(5);
    await expect(page.getByTestId('on-air').getByTestId('live-view')).toHaveCount(0);
    await expect(page).toHaveURL(/station$/);
  });
});
