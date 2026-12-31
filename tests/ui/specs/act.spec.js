const { test, expect, open } = require('../fixture');

const turn = (page) => page.getByTestId('turn').last();
const box = (page) => page.getByRole('checkbox', { name: 'Let it start scans itself' });
const jobs = async (station) => (await station.call('GET', '/v1/jobs?limit=1000')).jobs.filter((j) => j.kind === 'commissioned');
async function ask(page, question) {
  await page.getByRole('textbox', { name: 'Your question' }).fill(question);
  await page.getByRole('button', { name: 'Ask', exact: true }).click();
  await expect(turn(page)).toHaveAttribute('data-state', 'answered');
}
// within says that the player is in the chat, in the answer that opened it, and that both can be seen.
const within = async (page, one) => {
  await expect(turn(page).getByTestId('in-chat')).toBeVisible();
  const [player, talk] = await Promise.all([one.boundingBox(), page.getByTestId('talk').boundingBox()]);
  expect(player.x).toBeGreaterThanOrEqual(talk.x);
  expect(player.x + player.width).toBeLessThanOrEqual(talk.x + talk.width + 1);
  await expect(one).toBeInViewport();
  await expect(page.getByTestId('ask')).toBeInViewport({ ratio: 1 });
};

test.use({ flags: ['-model=agent', '-aircraft'] });

test('“play 98.5” opens the player in the chat and plays, and “stop” ends it', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station);
  await ask(page, 'play 98.5');
  const player = page.getByTestId('on-air').getByTestId('listening');
  await expect(player).toContainText('98.5 MHz');
  await expect(player.getByRole('button', { name: 'Sound off' })).toBeVisible(); // So it is on.
  await expect(page.getByTestId('opened')).toContainText('Listen to 98.5 MHz');
  await expect(page).toHaveURL(/station$/);
  await within(page, player);
  expect(await jobs(station)).toMatchObject([{ live: true, profile_id: 'listen', state: 'running', tune: { frequency_hz: 98500000 } }]);

  await ask(page, 'stop');
  await expect.poll(async () => (await jobs(station))[0].state).toBe('succeeded');
  await expect(page.getByTestId('live-over')).toBeVisible();
  await page.getByRole('button', { name: 'Close it' }).click();
  await expect(page.getByTestId('on-air')).toHaveCount(0);
});

test('without permission a button waits, and a click plays', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  await box(page).uncheck();
  await ask(page, 'let me hear 98.5');
  await expect(page.getByTestId('on-air')).toHaveCount(0);
  expect(await jobs(station)).toHaveLength(0);
  await page.getByTestId('action').getByRole('button', { name: 'Listen to 98.5 MHz' }).click();
  await expect(page.getByTestId('listening')).toContainText('98.5 MHz');
  expect(await jobs(station)).toHaveLength(1);
});

test('a recording is played by its player, without the receiver', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  await ask(page, 'record 98.5 please');
  const recorded = page.getByTestId('recorded-sound');
  await expect(recorded.getByTestId('recording').getByRole('button', { name: /Play|Pause/ })).toBeVisible(); // The page's own player.
  await expect.poll(() => recorded.locator('audio').evaluate((a) => !a.paused || a.ended)).toBe(true);
  await within(page, recorded);
  const before = (await jobs(station)).length;
  await ask(page, 'play the last recording');
  await expect(recorded.getByTestId('recording').getByRole('button', { name: /Play|Pause/ })).toBeVisible();
  expect(await jobs(station)).toHaveLength(before);
});

test('“show me the planes live” opens the map and who is heard', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  await ask(page, 'show me the planes live');
  const live = page.getByTestId('on-air');
  await expect(live.getByTestId('live-bar').getByRole('status')).toHaveText('Live');
  await expect(live.locator('.map-frame')).toBeVisible();
  await expect(live).toContainText(/\d+ messages/);
  await live.getByRole('button', { name: 'Stop', exact: true }).click();
  await expect(page.getByTestId('live-over')).toBeVisible();
});

test('it leads to another page, and an older discussion opens nothing', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  await ask(page, 'play 98.5');
  await ask(page, 'open the settings');
  await page.getByTestId('action').last().getByRole('link', { name: 'Open Settings' }).click();
  await expect(page).toHaveURL(/#\/settings$/);
  await page.reload();
  await page.goto(`${station.url}/#/station`);
  await page.getByTestId('earlier').locator('summary').click();
  await page.getByTestId('earlier').getByRole('button', { name: 'Open' }).first().click();
  await expect(page.getByTestId('turn')).toHaveCount(2);
  await expect(page.getByTestId('on-air')).toHaveCount(0);
  await expect(page.getByTestId('action').first().getByRole('button', { name: 'Listen to 98.5 MHz' })).toBeVisible();
});

test.describe('in a browser that wants a click', () => {
  test('the player says so', async ({ page, station }) => {
    await page.addInitScript(() => { AudioContext.prototype.resume = () => new Promise(() => {}); Object.defineProperty(AudioContext.prototype, 'state', { get: () => 'suspended' }); });
    await station.idle();
    await open(page, station);
    await ask(page, 'play 98.5');
    await expect(page.getByTestId('needs-click')).toContainText('Turn sound on');
    await expect(page.getByRole('button', { name: 'Turn sound on' })).toBeVisible();
  });
});
