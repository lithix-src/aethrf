const { test, expect, open, ready } = require('../fixture');

// Scenario AH: visuals that an agent chooses, and a person uses.
const look = (page) => page.getByTestId('look');
const writes = (traffic) => traffic.requests.filter((r) => r.method !== 'GET' && !r.url.includes('/v1/discussions'));

async function see(page, station, query) {
  await page.goto(`${station.url}/#/look?${query}`);
  await ready(page, 'look');
}

test('the link of an agent shows one visual alone, and the others that fit are one click away', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station);
  await see(page, station, 'frequency_hz=94900000');
  await expect(look(page)).toContainText('94.9 MHz');
  await expect(look(page).getByTestId('spectrum')).toBeVisible();
  await expect(look(page)).toContainText('How to read it');
  await expect(look(page)).toContainText('Analog');
  // Choosing another frequency says how strong it is there.
  const chart = await look(page).getByTestId('spectrum').boundingBox();
  await page.mouse.click(chart.x + chart.width * 0.8, chart.y + 100);
  await expect(look(page).getByTestId('picked')).toContainText('dB');
  await look(page).getByRole('radio', { name: 'Waterfall' }).check();
  const fall = look(page).getByTestId('waterfall');
  await expect(fall).toBeVisible();
  const box = await fall.boundingBox();
  await page.mouse.click(box.x + box.width / 2, box.y + box.height - 20);
  await expect(look(page).getByTestId('picked').getByRole('link', { name: 'Open the record' })).toBeVisible();
  await look(page).getByRole('radio', { name: 'Level over time' }).check();
  await expect(look(page).getByTestId('over-time')).toBeVisible();
  await look(page).getByRole('radio', { name: 'On and off' }).check();
  await expect(look(page).getByTestId('activity')).toBeVisible();
  await expect(look(page)).toContainText(/On in \d+ of \d+ scans/);
  await look(page).getByRole('radio', { name: 'Sound' }).check();
  await expect(look(page).getByTestId('missing')).toContainText('94.9 MHz');
  await expect(page).toHaveURL(/visual=sound/);
  expect(writes(traffic)).toEqual([]);
});

test('on and off tells a signal that began, the time before it, and when nobody watched', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  await see(page, station, 'visual=activity&frequency_hz=98500000'); // It is on for 6 hours.
  const activity = look(page).getByTestId('activity');
  await expect.poll(() => activity.locator('[data-state="on"]').count()).toBeGreaterThan(20);
  await expect.poll(() => activity.locator('[data-state="off"]').count()).toBeGreaterThan(20);
  await expect(activity.locator('[data-state="station_offline"], [data-state="hardware_fault"]').first()).toBeAttached();
  await page.getByLabel('Period').selectOption('1');
  await expect.poll(() => activity.locator('[data-state="off"]').count()).toBe(0);
});

test.describe('with senders', () => {
  test.use({ flags: ['-aircraft', '-model=agent'] });

  async function read(station, id) {
    await station.call('POST', '/v1/jobs', { profile_id: id, start_within_seconds: 60 }, { key: `read-${id}` });
    await expect.poll(async () => (await station.call('GET', `/v1/observations?profile_id=${id}`)).observations.length).toBe(1);
  }

  test('the local agent puts a map into the chat, which closes and comes back', async ({ page, station, traffic }) => {
    await station.idle();
    await read(station, 'find-aircraft-messages');
    await open(page, station);
    await expect(page.getByTestId('visuals')).toBeVisible();
    const chat = page.getByTestId('ask');
    const before = (await chat.boundingBox()).height;
    await page.getByRole('textbox', { name: 'Your question' }).fill('Show me {"visual":"map"}');
    await page.getByRole('button', { name: 'Ask', exact: true }).click();
    const shown = page.getByTestId('turn').last().getByTestId('in-chat');
    await expect(shown.getByTestId('map')).toBeInViewport();
    await shown.getByRole('button', { name: /KLM1023/ }).press('Enter');
    await expect(shown.getByTestId('picked')).toContainText('38,000 ft');
    expect((await chat.boundingBox()).height).toBe(before);
    // It stays while the talk goes on.
    await page.getByRole('textbox', { name: 'Your question' }).fill('What stands out?');
    await page.getByRole('button', { name: 'Ask', exact: true }).click();
    await expect(page.getByTestId('turn')).toHaveCount(2);
    await expect(page.getByTestId('turn').last()).toHaveAttribute('data-state', 'answered');
    const first = page.getByTestId('turn').first().getByTestId('in-chat');
    await expect(first.getByTestId('map')).toBeVisible();
    // The page keeps its spectrum, unless someone wants the map larger there.
    await expect(page.getByTestId('stage').getByTestId('map')).toHaveCount(0);
    await first.getByRole('button', { name: 'Larger, on the page' }).click();
    await expect(page.getByTestId('stage').getByTestId('map')).toBeVisible();
    await expect(page.getByTestId('shown')).toContainText('Map');
    await page.getByRole('button', { name: 'Back to the latest' }).click();
    await expect(page.getByTestId('stage').getByTestId('map')).toHaveCount(0);
    // Closed, the answer keeps a button for it.
    await first.getByRole('button', { name: 'Close it' }).click();
    await expect(first.getByTestId('map')).toHaveCount(0);
    await first.getByRole('button', { name: 'Show it here' }).click();
    await expect(first.getByTestId('map')).toBeVisible();
    expect(writes(traffic)).toEqual([]);
  });

  test('messages have a timeline with who was heard and when, and no code of a remote', async ({ page, station }) => {
    await station.idle();
    await read(station, 'find-devices-433');
    await open(page, station);
    await see(page, station, 'visual=messages&frequency_hz=433920000');
    await expect(look(page).getByTestId('heard-when')).toBeVisible();
    await expect(look(page).getByTestId('sensor')).toBeVisible();
    await expect(look(page)).toContainText('Digital');
    await see(page, station, 'visual=map');
    await expect(look(page)).toContainText('Nobody has looked');
  });
});

test.describe('simulated', () => {
  test.use({ flags: ['-mode=simulation'] });
  test('says that it is made up', async ({ page, station }) => {
    await open(page, station);
    await see(page, station, 'frequency_hz=94900000');
    await expect(look(page)).toContainText('Simulated');
  });
});

test('a link that asks for something else says why, and shows nothing', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  await see(page, station, 'visual=map&frequency_hz=94900000');
  await expect(page.locator('main')).toContainText('where');
  await expect(page.getByTestId('map')).toHaveCount(0);
  await see(page, station, 'observation_id=obs_none');
  await expect(page.getByRole('alert')).toBeVisible();
});
