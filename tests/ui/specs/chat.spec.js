const { test, expect, open } = require('../fixture');

// The chat on the first page is a window of one size. What is said in it scrolls inside, and
// neither it nor the page changes shape. It is the large block at the top of the page.
test.use({ flags: ['-model=agent'] });

const field = (page) => page.getByRole('textbox', { name: 'Your question' });
const ask = (page) => page.getByTestId('ask');
const endless = 'aetherrf_read_observations_'.repeat(20);

// long makes every answer of the station as long and as wide as it can get.
async function long(page) {
  await page.route(/\/v1\/discussions(\/dis_[a-z0-9]+(\/questions)?)?$/, async (route) => {
    const answer = await route.fetch();
    const d = await answer.json();
    if (d.turns) {
      const last = d.turns.at(-1);
      last.question = `${last.question} ${endless}`;
      if (last.state === 'answered') last.parts = [...last.parts, { kind: 'text', text: `${endless}\n${'A sentence that goes on. '.repeat(300)}` }];
      if (d.sources.length) d.sources = Array.from({ length: 40 }, (_, i) => ({ ...d.sources[0], number: i + 1, title: `Read ${endless}`, arguments: { profile_id: endless, limit: i } }));
    }
    await route.fulfill({ response: answer, json: d });
  });
}

const shape = (page) => page.evaluate(() => {
  const box = document.querySelector('[data-testid="ask"]').getBoundingClientRect();
  return { width: box.width, height: box.height, left: box.left, top: Math.round(box.top + scrollY), page: document.documentElement.scrollWidth, long: document.documentElement.scrollHeight };
});

for (const [name, size] of [['a computer', { width: 1360, height: 900 }], ['a small window', { width: 1100, height: 640 }], ['a phone', { width: 390, height: 844 }]]) {
  test.describe(name, () => {
    test.use({ viewport: size });
    test('a long answer with many sources changes neither the chat window nor the page', async ({ page, station }) => {
      await station.idle();
      await long(page);
      await open(page, station);
      await expect(ask(page)).toBeVisible();
      await expect(page.getByTestId('waterfall')).toBeVisible();
      await expect(page.getByRole('heading', { name: 'What changed' })).toBeVisible();
      const before = await shape(page);
      expect(before.page).toBeLessThanOrEqual(size.width);
      expect(before.height).toBeLessThanOrEqual(size.height - 60); // Under the bar that stays, all of it is seen at once.
      for (const [i, question] of ['What stands out?', 'And then?', 'And after that?'].entries()) {
        await field(page).fill(question);
        await page.getByRole('button', { name: 'Ask', exact: true }).click();
        expect(await shape(page)).toEqual(before);
        await expect(page.getByTestId('turn')).toHaveCount(i + 1);
        await expect(page.getByTestId('turn').last()).toHaveAttribute('data-state', 'answered');
        await expect(page.getByTestId('turn').last()).toContainText('A sentence that goes on.');
        expect(await shape(page)).toEqual(before);
      }
      await page.getByTestId('sources').locator('summary').click();
      await expect(page.getByTestId('sources').getByRole('listitem')).toHaveCount(40);
      expect(await shape(page)).toEqual(before);
      // A long question grows inside of the window too.
      await field(page).fill('One line\n'.repeat(30));
      expect(await shape(page)).toEqual(before);
      const talk = page.getByTestId('talk');
      expect(await talk.evaluate((el) => [el.scrollHeight > el.clientHeight, el.scrollWidth <= el.clientWidth, el.clientHeight > 100])).toEqual([true, true, true]);
      await expect(page.getByRole('button', { name: 'Ask', exact: true })).toBeInViewport();
    });
  });
}

test('the chat comes before the visuals, and what was said last is in sight', async ({ page, station }) => {
  await station.idle();
  await long(page);
  await open(page, station);
  const chat = await ask(page).boundingBox();
  expect(chat.y + chat.height).toBeLessThan((await page.getByTestId('spectrum').boundingBox()).y);
  await field(page).fill('What stands out?');
  await field(page).press('Enter');
  await expect(page.getByTestId('turn')).toHaveAttribute('data-state', 'answered');
  await field(page).fill('And then?');
  await field(page).press('Enter');
  await expect(page.getByTestId('turn')).toHaveCount(2);
  await expect(page.getByTestId('turn').last()).toHaveAttribute('data-state', 'answered');
  // The start of the answer, because that is where someone goes on reading.
  await expect(page.getByTestId('turn').last().locator('.asked')).toBeInViewport();
  // Whoever scrolled up to read stays there while the page looks for news.
  const talk = page.getByTestId('talk');
  await talk.evaluate((el) => { el.scrollTop = 0; });
  await page.waitForTimeout(1500);
  expect(await talk.evaluate((el) => el.scrollTop)).toBe(0);
});

// The station will say what an answer is about. These answers have it already.
async function pointing(page, look) {
  await page.route(/\/v1\/discussions(\/dis_[a-z0-9]+(\/questions)?)?$/, async (route) => {
    const answer = await route.fetch();
    const d = await answer.json();
    if (d.turns?.at(-1).state === 'answered') {
      d.turns.at(-1).show = look;
      d.sources[0].shows = look;
    }
    await route.fulfill({ response: answer, json: d });
  });
}

test('an answer shows what it is about in the chat, and leaves the page to the person', async ({ page, station, traffic }) => {
  await station.idle();
  const { observations } = await station.call('GET', '/v1/observations?limit=1&profile_id=local_sensors_433');
  await pointing(page, { observation_id: observations[0].id, frequency_hz: 433.9e6 });
  await open(page, station);
  await expect(page.getByTestId('visuals')).toContainText('88 – 108 MHz');
  const before = await ask(page).boundingBox();
  await field(page).fill('What is on 433.9 MHz?');
  await field(page).press('Enter');
  const shown = page.getByTestId('shown');
  const inside = page.getByTestId('turn').last().getByTestId('in-chat');
  await expect(inside).toContainText('433.9 MHz');
  await expect(inside.locator('svg').first()).toBeVisible();
  expect((await ask(page).boundingBox()).height).toBe(before.height);
  await expect(shown).toHaveCount(0);
  await expect(page.getByTestId('visuals')).toContainText('88 – 108 MHz');
  // Its source can be drawn on the page as well, for whoever asks for that.
  await page.getByTestId('sources').locator('summary').click();
  await page.getByTestId('sources').getByRole('button', { name: 'Show on the page' }).first().click();
  await expect(shown).toContainText('433.9 MHz');
  await expect(page.getByTestId('visuals')).toContainText('430 – 440 MHz');
  await expect(page.getByTestId('visuals')).toContainText('This record');
  await shown.getByRole('button', { name: 'Back to the latest' }).click();
  await expect(shown).toHaveCount(0);
  await expect(page.getByTestId('visuals')).toContainText('88 – 108 MHz');

  // What someone picked on the page while the model works stays picked.
  await field(page).fill('And now?');
  await field(page).press('Enter');
  await expect(page.getByTestId('turn')).toHaveCount(2);
  const picked = page.getByTestId('signals').locator('.signal').first();
  await picked.click();
  await expect(page.getByTestId('turn').last()).toHaveAttribute('data-state', 'answered');
  await expect(picked).toHaveAttribute('aria-pressed', 'true');

  // An old discussion changes nothing by itself.
  await page.reload();
  await expect(page.getByTestId('visuals')).toContainText('88 – 108 MHz');
  await page.getByTestId('earlier').locator('summary').click();
  await page.getByRole('button', { name: 'Open', exact: true }).click();
  await expect(page.getByTestId('turn')).toHaveCount(2);
  await expect(shown).toHaveCount(0);
  await expect(page.getByTestId('in-chat').locator('svg.chart, canvas, [data-testid="map"]')).toHaveCount(0);
  await expect(page.getByTestId('turn').last().getByRole('button', { name: 'Show it here' })).toBeVisible();
  expect(traffic.requests.filter((r) => r.method !== 'GET').every((r) => r.url.includes('/v1/discussions'))).toBe(true);
});

test('what cannot be drawn is said', async ({ page, station }) => {
  await station.idle();
  await pointing(page, { frequency_hz: 5.8e9 });
  await open(page, station);
  await field(page).fill('What is on 5.8 GHz?');
  await field(page).press('Enter');
  await expect(page.locator('main')).toContainText('Nobody has looked at 5800 MHz in the last 7 days');
  await expect(page.getByTestId('visuals')).toContainText('88 – 108 MHz');
});
