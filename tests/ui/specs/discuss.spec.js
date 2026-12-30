const { test, expect, open } = require('../fixture');

const field = (page) => page.getByRole('textbox', { name: 'Your question' });
const posts = (traffic) => traffic.requests.filter((r) => r.method !== 'GET').length;
const newest = async (station) => (await station.call('GET', '/v1/observations?limit=1&profile_id=fm_baseline')).observations[0].id;

async function see(page, station, id) {
  await open(page, station);
  await page.goto(`${station.url}/#/record/${id}`);
  await expect(page.locator('main[data-view="record"][data-ready="true"]')).toBeVisible();
}

test('without a model a record has nothing to ask', async ({ page, station }) => {
  await see(page, station, await newest(station));
  await expect(page.getByTestId('highlights')).toBeVisible();
  await expect(page.getByTestId('ask')).toHaveCount(0);
  await expect(page.getByTestId('no-agent')).toHaveCount(0);
  await expect(page.getByRole('button', { name: 'Discuss it' })).toHaveCount(0);
});

test.describe('with a model', () => {
  test.use({ flags: ['-model=agent'] });

  test('a record, and then one of its highlights, is what the question is about', async ({ page, station, traffic }) => {
    await station.idle();
    const id = await newest(station);
    await see(page, station, id);
    await expect(page.getByTestId('about')).toContainText('this record');
    const row = page.getByTestId('highlights').getByRole('listitem').first();
    const title = await row.locator('strong').first().textContent();
    await row.getByRole('button', { name: 'Discuss it' }).click();
    await expect(page.getByTestId('about')).toContainText(title);
    await expect(field(page)).toBeFocused();
    expect(posts(traffic)).toBe(0);
    await page.getByRole('button', { name: 'What does this mean?' }).click();
    await expect(page.getByTestId('turn')).toHaveAttribute('data-state', 'answered');
    const { discussions } = await station.call('GET', `/v1/discussions?observation_id=${id}`);
    expect(discussions).toHaveLength(1);
    expect(discussions[0].about.highlight_id).toBeTruthy();

    // It stays with this record, and the first page starts empty.
    await page.reload();
    await expect(page.getByTestId('earlier')).toContainText('Earlier discussions');
    await page.goto(`${station.url}/#/station`);
    await expect(page.locator('main[data-view="station"][data-ready="true"]')).toBeVisible();
    await expect(page.getByTestId('turn')).toHaveCount(0);
    await page.getByTestId('earlier').locator('summary').click();
    await page.getByTestId('earlier').getByRole('button', { name: 'Open' }).click();
    await expect(page.getByTestId('about').getByRole('link')).toHaveAttribute('href', `#/record/${id}`);
  });

  test('a frequency is asked about from the chart, or not after all', async ({ page, station }) => {
    await station.idle();
    await open(page, station);
    await page.getByRole('button', { name: /^Ask about [\d.]+ MHz$/ }).click();
    await expect(page.getByTestId('about')).toContainText('MHz');
    await expect(page.getByRole('button', { name: 'What is this frequency for?' })).toBeVisible();
    await page.getByRole('button', { name: 'Ask about the station' }).click();
    await expect(page.getByTestId('about')).toHaveCount(0);
    await page.getByRole('button', { name: /^Ask about [\d.]+ MHz$/ }).click();
    await page.getByRole('button', { name: 'What is this frequency for?' }).click();
    await expect(page.getByTestId('turn')).toHaveAttribute('data-state', 'answered');
    const { discussions } = await station.call('GET', '/v1/discussions');
    expect(discussions[0].about.frequency_hz).toBeGreaterThan(88e6);
  });

  test('the history of a frequency leads to a question about it', async ({ page, station, traffic }) => {
    await station.idle();
    await open(page, station, 'history');
    await page.getByRole('link', { name: 'Ask about it' }).click();
    await expect(page.getByTestId('about')).toContainText('MHz');
    await expect(field(page)).toBeFocused();
    expect(posts(traffic)).toBe(0);
  });
});
