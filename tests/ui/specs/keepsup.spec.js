const { test, expect, open, ready } = require('../fixture');

// BG: television goes on, or the page says why it does not.
const watch = async (page, channel) => {
  await page.getByLabel('Television channel').fill(channel);
  await page.getByTestId('screen-tuner').getByRole('button', { name: 'Watch' }).click();
};

test.describe('a computer that is too slow', () => {
  test.use({ flags: ['-television', '-behind'] });

  test('is named while someone watches, and so is a recording that keeps nothing', async ({ page, station }) => {
    await station.idle();
    await open(page, station, 'live');
    await watch(page, '25');
    const watching = page.getByTestId('watching');
    await expect(watching).toContainText('This computer cannot keep up');
    await watching.getByRole('button', { name: 'Record', exact: true }).click();
    await expect(page.getByTestId('nothing-kept')).toContainText('Nothing is recorded yet');
  });
});

test.describe('the channels that are offered', () => {
  test.use({ flags: ['-television'] });

  const scan = async (page, station, kind) => {
    await page.goto(`${station.url}/#/find/${kind}`);
    await ready(page, 'find');
    await page.getByRole('button', { name: 'Scan once' }).click();
    await expect(page.getByTestId('reception')).toContainText(/just now|second|Active|now/i, { timeout: 20_000 });
  };

  test('come from all scans, and a lone line is no channel', async ({ page, station }) => {
    await station.idle();
    await open(page, station, 'find');
    await scan(page, station, 'television-uhf');
    await scan(page, station, 'television-low'); // The newest scan has only a line in channel 3.
    await expect(page.getByRole('button', { name: /^Watch channel/ })).toHaveCount(0);
    await page.goto(`${station.url}/#/live`);
    await ready(page, 'live');
    await watch(page, '25');
    const tuner = page.getByTestId('screen-tuner');
    await expect(tuner).toContainText('Channels that arrive here');
    await expect.poll(async () => (await tuner.locator('.signals button').allInnerTexts()).map((t) => t.split('\n')[0]).sort()).toEqual(['15', '25', '33']);
  });
});
