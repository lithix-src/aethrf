const { test, expect, open, go } = require('../fixture');

const writes = (traffic) => traffic.requests.filter((r) => r.method !== 'GET').map((r) => `${r.method} ${new URL(r.url).pathname.replace(/dis_[a-z0-9]+/, 'ID')}`);
const research = (page) => page.getByTestId('research');

test.describe('with a model', () => {
  test.use({ flags: ['-model=agent'] });

  test('nothing is searched until an owner turns it on, and then an answer shows it', async ({ page, station, traffic }) => {
    await station.idle();
    await open(page, station);
    await expect(page.getByTestId('ask')).not.toContainText('on the internet');
    await go(page, 'settings');
    await page.getByRole('link', { name: 'Models', exact: true }).click();
    await expect(research(page)).toContainText('Off');
    await expect(research(page)).toContainText('leaves your computer');
    await research(page).getByRole('heading', { name: 'Searching the internet' }).click();
    await expect(research(page).getByRole('switch', { name: 'Brave Search' })).toBeDisabled();
    await expect(research(page)).toContainText('AETHERRF_BRAVE_TOKEN');
    expect(writes(traffic)).toEqual([]);
    await research(page).getByRole('switch', { name: 'Wikipedia' }).click();
    await expect(research(page).getByRole('switch', { name: 'Wikipedia' })).toHaveAttribute('aria-checked', 'true');
    expect(writes(traffic)).toEqual(['PUT /v1/admin/research']);

    await go(page, 'station');
    const ask = page.getByTestId('ask');
    await expect(ask).toContainText('It may search Wikipedia on the internet.');
    await page.getByRole('checkbox', { name: 'Let it start scans itself' }).check();
    await page.getByRole('textbox', { name: 'Your question' }).fill('What is ACARS?');
    await page.getByRole('button', { name: 'Ask', exact: true }).click();
    await expect(page.getByTestId('turn')).toHaveAttribute('data-state', 'answered');
    await expect(page.getByTestId('search')).toContainText('It searched Wikipedia for “ACARS aircraft”');
    await expect(page.getByTestId('search').getByRole('link')).toHaveAttribute('href', /^https:\/\/en\.wikipedia\.org\//);
    await expect(page.getByTestId('from-outside')).toContainText('did not measure it');
    await expect(ask).toContainText('so nothing starts by itself here');
    await page.getByRole('button', { name: 'Source 4, from the internet' }).click();
    const source = page.getByRole('dialog', { name: 'Source 4' });
    await expect(source).toContainText('The station measured none of this');
    await expect(source.locator('pre')).toContainText('digital datalink');
    // The page itself connects to nothing but the station.
    expect(traffic.requests.filter((r) => !r.url.startsWith(new URL(page.url()).origin))).toEqual([]);
  });
});
