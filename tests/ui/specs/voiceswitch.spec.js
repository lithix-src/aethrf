const { test, expect, ready } = require('../fixture');

// Speech is turned on in the page, also on a phone, and nobody needs a terminal.
const box = (page) => page.getByTestId('voice-off');
const settings = async (page, station) => { await page.goto(station.link('settings/voice')); await ready(page, 'settings'); };

test.use({ viewport: { width: 390, height: 800 } });

test.describe('with a slow connection', () => {
  test.use({ flags: ['-quiet=slow', '-hears=Play 90.3'] });
  test('an owner turns voice on, sees how far it is, and talks', async ({ page, station, traffic }) => {
    await settings(page, station);
    await expect(box(page)).toContainText('downloads the voices once');
    await expect(box(page)).not.toContainText('task ');
    expect(traffic.requests.filter((r) => r.url.endsWith('/admin/voice'))).toHaveLength(0);
    await page.getByRole('button', { name: 'Turn voice on' }).click();
    await expect(page.getByRole('progressbar', { name: 'Downloaded' })).toBeVisible();
    await expect(page.getByTestId('voice-bytes')).toContainText('of');
    expect(await page.evaluate(() => document.documentElement.scrollWidth - innerWidth)).toBeLessThanOrEqual(0);

    await expect(page.getByText('Key to talk')).toBeVisible({ timeout: 30_000 });
    await expect(box(page)).toHaveCount(0);
    await expect(page.getByTestId('mic')).toBeVisible();

    await page.getByRole('button', { name: 'Turn voice off' }).click();
    await expect(box(page)).toContainText('on the disk of the station already');
    await page.getByRole('button', { name: 'Delete the voices' }).click();
    await page.getByRole('button', { name: 'Delete them' }).click();
    await expect(box(page)).toContainText('downloads the voices once');
  });
});

test.describe('when the download fails', () => {
  test.use({ flags: ['-quiet=fails'] });
  test('the page says so, and it can be tried again or turned off', async ({ page, station }) => {
    await settings(page, station);
    await page.getByRole('button', { name: 'Turn voice on' }).click();
    await expect(box(page)).toContainText('the download did not work', { timeout: 20_000 });
    await expect(page.getByRole('button', { name: 'Try again' })).toBeVisible();
    await page.getByRole('button', { name: 'Turn voice off' }).click();
    await expect(page.getByRole('button', { name: 'Turn voice on' })).toBeVisible();
  });
});
