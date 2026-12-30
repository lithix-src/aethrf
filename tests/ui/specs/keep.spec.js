const { test, expect, open } = require('../fixture');

const posts = (traffic) => traffic.requests.filter((r) => r.method !== 'GET').length;
const newest = async (station) => (await station.call('GET', '/v1/observations?limit=1&profile_id=fm_baseline')).observations[0].id;
const card = (page) => page.getByTestId('interpretation');

async function see(page, station, id) {
  await page.goto(`${station.url}/#/record/${id}`);
  await expect(page.locator('main[data-view="record"][data-ready="true"]')).toBeVisible();
}

test.describe('with a model', () => {
  test.use({ flags: ['-model=agent'] });

  test('an answer is kept with its record, and the scan it recommends waits for a click', async ({ page, station, traffic }) => {
    await station.idle();
    const id = await newest(station);
    await open(page, station);
    await see(page, station, id);
    await expect(card(page)).toContainText('No agent has commented');
    await page.getByLabel('Let it start scans itself').uncheck();
    await page.getByRole('button', { name: 'What stands out here, and why?' }).click();
    await expect(page.getByTestId('turn')).toHaveAttribute('data-state', 'answered');
    await expect(page.getByTestId('keep')).toContainText('Everyone who may read the record');
    const before = posts(traffic);
    await page.getByRole('button', { name: 'Keep with this record' }).click();
    await expect(page.getByTestId('keep')).toContainText('Kept.');
    const kept = page.getByTestId('kept');
    await expect(kept).toHaveCount(1);
    await expect(card(page)).toContainText('Not evidence');
    await expect(kept).toContainText('Local agent');
    await expect(kept).toContainText('What stands out here, and why?');
    await expect(kept.locator('mark')).toHaveCount(1);
    expect(posts(traffic)).toBe(before + 1);

    const scans = (await station.call('GET', '/v1/jobs')).jobs.filter((j) => j.interpretation_id);
    expect(scans).toHaveLength(0);
    await kept.getByRole('button', { name: 'Approve this scan' }).click();
    await expect(kept.getByRole('link', { name: 'Open its record' })).toBeVisible();
    const [job] = (await station.call('GET', '/v1/jobs')).jobs.filter((j) => j.interpretation_id);
    expect(job.follow_up_depth).toBeGreaterThan(0);

    // It outlives the page, and goes on request.
    await page.reload();
    await expect(kept.getByRole('link', { name: 'Open its record' })).toBeVisible();
    await kept.getByRole('button', { name: 'Remove' }).click();
    await page.getByRole('button', { name: 'Remove it' }).click();
    await expect(kept).toHaveCount(0);
    await expect(card(page)).toContainText('No agent has commented');
  });

  test('an answer on the first page is kept with the record of its scan', async ({ page, station }) => {
    await station.idle();
    await open(page, station);
    await page.getByRole('textbox', { name: 'Your question' }).fill('Look again');
    await page.getByRole('button', { name: 'Ask', exact: true }).click();
    await expect(page.getByTestId('turn')).toHaveAttribute('data-state', 'answered');
    await page.getByRole('button', { name: 'Keep with its record' }).click();
    await page.getByTestId('keep').getByRole('link', { name: 'Open the record' }).click();
    await expect(page.getByTestId('kept')).toContainText('Look again');
  });
});

test('what an agent wrote is shown as text, and as its own opinion', async ({ page, station }) => {
  await station.idle();
  const id = await newest(station);
  await station.call('POST', `/v1/observations/${id}/interpretations`, { text: '<img src=x onerror=alert(1)> A steady carrier.' });
  await open(page, station);
  await see(page, station, id);
  await expect(page.getByTestId('kept')).toContainText('<img src=x onerror=alert(1)> A steady carrier.');
  await expect(page.getByTestId('kept')).toContainText('Nobody checked its figures');
  await expect(page.getByTestId('ask')).toHaveCount(0);
});
