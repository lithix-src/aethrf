const { test, expect, open, ready } = require('../fixture');

// BD: what a signal carries comes first and large. How strong it is comes after it, folded.
const above = async (one, other) => (await one.boundingBox()).y < (await other.boundingBox()).y;

test.describe('television', () => {
  test.use({ flags: ['-television'] });

  const watch = async (page, channel) => {
    await page.getByLabel('Television channel').fill(channel);
    await page.getByTestId('screen-tuner').getByRole('button', { name: 'Watch' }).click();
  };

  test('an empty channel has a screen that says why, and the next one plays in it', async ({ page, station }) => {
    await station.idle();
    await open(page, station, 'live');
    await watch(page, '24');
    const screen = page.getByTestId('watching').getByTestId('screen');
    await expect(screen).toBeVisible(); // Also while it is still looking.
    await expect(screen).toContainText('No television station arrives on channel 24');
    await expect(screen).toContainText('ATSC 3.0');
    expect((await screen.boundingBox()).height).toBeGreaterThan(250);
    const signal = page.getByTestId('its-spectrum');
    await expect(page.getByTestId('live-view')).toBeHidden();
    expect(await above(screen, signal)).toBe(true);
    await signal.locator('summary').first().click();
    await expect(page.getByTestId('live-view').locator('path.line.latest')).toBeVisible();

    await watch(page, '25');
    await expect(screen.getByTestId('live-video')).toBeVisible();
    await expect(screen).not.toContainText('No television station');
  });

  test('a live look at the whole band offers the channels', async ({ page, station }) => {
    await station.idle();
    await open(page, station, 'find');
    await page.goto(`${station.url}/#/find/television-uhf`);
    await ready(page, 'find');
    await expect(page.getByRole('button', { name: 'Find a channel and watch it' })).toBeVisible();
    await page.getByRole('button', { name: 'See the signal live' }).click();
    await ready(page, 'live');
    const offer = page.getByTestId('instead');
    await expect(offer).toContainText('This view shows how strong the signals are');
    await expect(offer).toContainText('Watch a channel');
    await expect.poll(() => above(offer, page.getByTestId('live-view')).catch(() => 'being drawn')).toBe(true);
    await offer.getByRole('button', { name: /^Watch channel \d+$/ }).first().click();
    await expect(page.getByTestId('watching').getByTestId('live-video')).toBeVisible();
  });

  test('Find looks for a channel and shows it with one click', async ({ page, station }) => {
    await station.idle();
    await open(page, station, 'find');
    await page.goto(`${station.url}/#/find/television-uhf`);
    await page.getByRole('button', { name: 'Find a channel and watch it' }).click();
    await expect(page.getByTestId('watching')).toContainText('Channel 25', { timeout: 20_000 });
    await expect(page.getByTestId('watching').getByTestId('live-video')).toBeVisible();
  });
});

test.describe('pictures from space', () => {
  test.use({ flags: ['-space'] });

  test('nothing on the air says so where the picture would be', async ({ page, station }) => {
    await station.idle();
    await open(page, station, 'live');
    await page.getByTestId('picture-chooser').getByRole('button', { name: 'Look live on 145.8 MHz' }).click();
    const card = page.getByTestId('live-pictures');
    const place = card.getByTestId('no-picture');
    await expect(place).toContainText('Nothing is being sent on 145.8 MHz right now');
    await expect(place).toContainText('announced days');
    expect((await place.boundingBox()).height).toBeGreaterThan(200);
    await expect(page.getByTestId('live-view')).toBeHidden();
  });
});

test('a link to photos without a radio for them says what it takes', async ({ page, station }) => {
  await open(page, station);
  await page.goto(`${station.url}/#/look?frequency_hz=437550000&visual=pictures`);
  await ready(page, 'look');
  await expect(page.locator('main')).toContainText('No radio of this station can receive these pictures now');
  await expect(page.locator('main')).not.toContainText('does not fit');
});
