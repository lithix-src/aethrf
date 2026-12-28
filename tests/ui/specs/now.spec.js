const { test, expect, open } = require('../fixture');

const writes = (traffic) => traffic.requests.filter((r) => r.method !== 'GET').map((r) => `${r.method} ${new URL(r.url).pathname}`);
const box = (page) => page.getByRole('checkbox', { name: 'Let it start scans itself' });
const turn = (page) => page.getByTestId('turn').last();
async function ask(page, question) {
  await page.getByRole('textbox', { name: 'Your question' }).fill(question);
  await page.getByRole('button', { name: 'Ask', exact: true }).click();
  await expect(turn(page)).toHaveAttribute('data-state', 'answered');
}

test.use({ flags: ['-model=agent'] });

test('a question about now makes the station look, and the answer says so', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station);
  await expect(box(page)).toBeChecked();
  expect(writes(traffic)).toEqual([]); // Opening the page asks and scans nothing.
  await ask(page, 'What is on the air?');
  await expect(page.getByTestId('looked')).toContainText('From a new scan for this question');
  await expect(page.getByTestId('started-scan').first()).toContainText('Reception check');
  expect(writes(traffic)).toEqual(['POST /v1/discussions']);
});

test('without scans allowed it proposes the look, and says that it answers from records', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  await box(page).uncheck();
  await ask(page, 'What is on the air?');
  await expect(page.getByTestId('looked')).toContainText('From older records, without a new look');
  await expect(page.getByTestId('started-scan')).toHaveCount(0);
  await expect(page.getByTestId('proposal').getByRole('button', { name: 'Start this scan' }).first()).toBeEnabled();
});

test('it answers from the live view that is open, and leaves it running', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  await box(page).uncheck();
  await page.getByRole('button', { name: 'Go live' }).click();
  const live = page.getByTestId('live-bar').getByRole('status');
  await expect(live).toHaveText('Live');
  await page.getByRole('navigation').getByRole('link', { name: 'Station', exact: true }).click();
  await ask(page, 'What do you see right now?');
  await expect(page.getByTestId('looked')).toContainText('From the live view');
  const { jobs } = await station.call('GET', '/v1/jobs?limit=1');
  expect(jobs[0]).toMatchObject({ live: true, state: 'running' });
});

test('the owner turns the default off under Models, and a choice next to the question still counts', async ({ page, station }) => {
  await open(page, station);
  await page.goto(`${station.url}/#/settings/models`);
  const sw = page.getByRole('switch', { name: 'Look at what is on the air' });
  await expect(sw).toBeChecked();
  await sw.click();
  await expect(sw).not.toBeChecked();
  await page.goto(`${station.url}/#/station`);
  await expect(box(page)).not.toBeChecked();
  await box(page).check();
  await page.reload();
  await expect(box(page)).toBeChecked();
});
