const { test, expect, open } = require('../fixture');

// Scenario BQ: the local agent knows the page. The model is scripted, so whatever happens here is the
// station's understanding of the words, and the page's own doing.
const turn = (page) => page.getByTestId('turn').last();
const jobs = async (station) => (await station.call('GET', '/v1/jobs?limit=1000')).jobs.filter((j) => j.kind === 'commissioned');
async function ask(page, question) {
  const sent = page.waitForRequest((r) => r.method() === 'POST' && r.url().includes('/v1/discussions'));
  await page.getByRole('textbox', { name: 'Your question' }).fill(question);
  await page.getByRole('button', { name: 'Ask', exact: true }).click();
  const body = (await sent).postDataJSON();
  await expect(turn(page)).toContainText(question);
  await expect(turn(page)).toHaveAttribute('data-state', 'answered');
  return body;
}

test.use({ flags: ['-model=agent', '-aircraft'] });

test('a station opens by its name, and words about its sound do what they say', async ({ page, station }) => {
  await station.idle();
  await station.call('PUT', '/v1/admin/channels/91700000', { name: 'KALW' });
  await open(page, station);
  await ask(page, 'connect us to target station KALW');
  const player = page.getByTestId('on-air').getByTestId('listening');
  await expect(player).toContainText('91.7 MHz');
  await expect(page.getByTestId('opened')).toContainText('Listen to KALW, 91.7 MHz');

  const body = await ask(page, 'mute');
  expect(body.page).toMatchObject({ screen: 'station', playing: { player: 'audio', state: 'playing', live: true, frequency_hz: 91700000 } });
  await expect(player.getByRole('button', { name: 'Sound on' })).toBeVisible();
  expect((await jobs(station))[0].state).toBe('running');
  await ask(page, 'unmute');
  await expect(player.getByRole('button', { name: 'Sound off' })).toBeVisible();
  await ask(page, 'set the volume to 30%');
  await expect(player.getByRole('slider', { name: 'Volume' })).toHaveValue(/^(30|0\.3)$/);
  await ask(page, 'record this');
  await expect(player.getByRole('button', { name: 'Stop recording' })).toBeVisible();
  await ask(page, 'stop recording');
  await expect(player.getByRole('button', { name: 'Record', exact: true })).toBeVisible();
  await ask(page, 'stop');
  await expect.poll(async () => (await jobs(station))[0].state).toBe('succeeded');
});

test('a visual opens by its name, and the page says with the next question what it shows', async ({ page, station }) => {
  await open(page, station);
  await ask(page, 'show me the level of 98.5 for the last 6 hours');
  await expect(turn(page).getByTestId('in-chat').getByTestId('over-time')).toBeVisible();
  const body = await ask(page, 'What am I looking at?');
  expect(body.page).toMatchObject({ screen: 'station', visual: 'level', frequency_hz: 98500000, panels: true });
  expect(await jobs(station)).toHaveLength(0);
});

test('a record says which one it is', async ({ page, station }) => {
  const { observations: [o] } = await station.call('GET', '/v1/observations?limit=1');
  await open(page, station);
  await page.goto(`${station.url}/#/record/${o.id}`);
  await expect(page.locator('main[data-view="record"][data-ready="true"]')).toBeVisible();
  const body = await ask(page, 'What does this show?');
  expect(body.page).toEqual({ screen: 'record', observation_id: o.id });
});
