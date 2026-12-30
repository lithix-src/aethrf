const path = require('node:path');
const { test, expect, open, ready } = require('../fixture');

test.use({ flags: ['-television'], launchOptions: { args: ['--autoplay-policy=user-gesture-required'] } });

// BI: a recording is easy to find right after it was made, and its owner can delete it.
const shot = (page, name) => process.env.SHOTS_DIR && page.screenshot({ path: path.join(process.env.SHOTS_DIR, `${name}.png`), fullPage: true });

async function savesAndDeletes(page, station, { card, player, what, folder }) {
  await card.getByRole('button', { name: 'Record', exact: true }).click();
  await expect(card.getByTestId('recorded')).toContainText('2 s recorded');
  await expect(card.getByTestId('keep-now')).toHaveCount(0);
  await card.getByRole('button', { name: 'Stop recording' }).click();
  await expect(card.getByTestId('keep-now')).toContainText('Your recording is ready to save');
  await shot(page, `keep-${what}`);
  await card.getByRole('button', { name: 'Stop, save and open it' }).click();
  await ready(page, 'record');
  await expect(page.getByTestId(player).getByRole('button', { name: 'Play' })).toBeVisible();
  await shot(page, `record-${what}`);

  const id = page.url().split('/').pop();
  await page.getByTestId(player).getByRole('button', { name: 'Delete' }).click();
  await page.getByRole('button', { name: 'Not now' }).click();
  expect((await station.call('GET', `/v1/observations/${id}`))[folder][0].state).toBe('available');
  await page.getByTestId(player).getByRole('button', { name: 'Delete' }).click();
  await page.getByRole('button', { name: 'Delete it' }).click();
  await expect(page.getByTestId('contents')).toContainText(`An owner deleted the ${what}.`); // The whole page knows it.
  await expect(page.getByTestId(player)).toContainText(`An owner deleted this ${what}`);
  await expect(page.getByTestId(player).getByRole('button')).toHaveCount(0);
  expect((await station.call('GET', `/v1/observations/${id}`))[folder][0].state).toBe('deleted');
  await shot(page, `deleted-${what}`);
}

test('sound: save it right after recording, open it, and delete it', async ({ page, station }) => {
  await station.idle();
  await open(page, station, 'live');
  await page.getByTestId('tuner').getByRole('button', { name: '103.7' }).click();
  const card = page.getByTestId('listening');
  await expect(card).toContainText('Station heard');
  await savesAndDeletes(page, station, { card, player: 'recording', what: 'sound', folder: 'recordings' });
});

test('television: save it right after recording, open it, and delete it', async ({ page, station }) => {
  await page.setViewportSize({ width: 390, height: 844 });
  await station.idle();
  await open(page, station, 'live');
  await page.getByLabel('Television channel').fill('25');
  await page.getByTestId('screen-tuner').getByRole('button', { name: 'Watch' }).click();
  const card = page.getByTestId('watching');
  await expect(card).toContainText('9.1 MADE-UP');
  await savesAndDeletes(page, station, { card, player: 'video', what: 'video', folder: 'videos' });
});
