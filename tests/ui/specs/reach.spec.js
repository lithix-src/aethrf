const { test, expect, open } = require('../fixture');

// Scenarios AC and BN: the chat with the agent is in reach without scrolling.
test.use({ flags: ['-model=agent'] });

const chat = (page) => page.getByTestId('ask');
const field = (page) => page.getByRole('textbox', { name: 'Your question' });

test('the chat is the large block at the top, with what is detected to its right', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  for (const [width, height] of [[1360, 900], [1920, 1080], [1280, 720]]) {
    await page.setViewportSize({ width, height });
    await expect(field(page)).toBeInViewport({ ratio: 1 });
    await expect(chat(page)).toBeInViewport({ ratio: 1 });
    const [talk, now, chart] = await Promise.all([chat(page), page.getByTestId('signals'), page.getByTestId('spectrum')].map((one) => one.boundingBox()));
    expect(talk.width).toBeGreaterThan(now.width * 1.5);
    expect(now.x).toBeGreaterThan(talk.x + talk.width);
    expect(chart.y).toBeGreaterThan(talk.y + talk.height);
  }
});

test('folded away, the chat leaves its room to the panels, and stays so until someone wants it back', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  const chart = page.getByTestId('spectrum');
  const before = (await chart.boundingBox()).y;
  const board = async () => { return page.locator('.board').first().evaluate((el) => el.getBoundingClientRect().top + scrollY); };
  const top = await board();
  await page.getByRole('button', { name: 'Fold the chat away' }).click();
  await expect(page.getByTestId('talk')).toBeHidden();
  expect(await board()).toBeLessThan(top - 300);
  expect((await chart.boundingBox()).y).toBeLessThan(before - 300);
  await expect(field(page)).toBeInViewport({ ratio: 1 }); // One question is still only a click away.
  await page.reload();
  await expect(field(page)).toBeInViewport({ ratio: 1 });
  await expect(page.getByTestId('talk')).toBeHidden();
  await field(page).fill('What stands out?');
  await field(page).press('Enter');
  await expect(page.getByTestId('talk')).toBeVisible();
  await expect(page.getByTestId('turn')).toHaveAttribute('data-state', 'answered');
  expect((await chart.boundingBox()).y).toBeLessThan(before - 300); // It opens over the page and moves nothing.
  await page.getByRole('button', { name: 'Close the chat' }).click();
  await expect(page.getByTestId('talk')).toBeHidden();
  await field(page).click();
  await page.getByRole('button', { name: 'Keep it on the page' }).click();
  await expect(page.getByTestId('turn')).toBeVisible();
  await expect.poll(board).toBeCloseTo(top, 0);
  await page.reload();
  await expect(page.getByTestId('talk')).toBeVisible();
});

test('far down the page one button leads back to the chat', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  await expect(page.getByTestId('waterfall')).toBeVisible();
  const back = page.getByRole('button', { name: 'Back to the chat' });
  await expect(back).toBeHidden();
  await page.evaluate(() => scrollTo({ top: 1400, behavior: 'instant' }));
  await back.click();
  await expect(chat(page)).toBeInViewport({ ratio: 0.9 });
  await expect(back).toBeHidden();
});

for (const [name, viewport] of [['a phone', { width: 390, height: 844 }], ['a tablet', { width: 820, height: 1180 }]]) {
  test.describe(`on ${name}`, () => {
    test.use({ viewport, hasTouch: true, isMobile: true });

    test('the chat comes first, folds away to a bar at the bottom, and opens and closes there', async ({ page, station }) => {
      await station.idle();
      await open(page, station);
      await expect(chat(page)).toBeInViewport({ ratio: 1 });
      await expect(page.getByTestId('talk')).toBeVisible();
      await page.getByRole('button', { name: 'Fold the chat away' }).tap();
      await expect(field(page)).toBeInViewport({ ratio: 1 });
      const bar = await chat(page).boundingBox();
      expect(bar.height).toBeLessThan(90);
      expect(bar.y + bar.height).toBeGreaterThan(viewport.height - 40);
      await expect(page.getByTestId('talk')).toBeHidden();
      await field(page).tap();
      await expect(page.getByTestId('talk')).toBeVisible();
      await expect(chat(page)).toBeInViewport({ ratio: 1 });
      await expect(page.getByRole('button', { name: 'Emergency stop' })).toBeInViewport({ ratio: 1 });
      await field(page).fill('What stands out?');
      await page.getByRole('button', { name: 'Ask', exact: true }).tap();
      await expect(page.getByTestId('turn').last()).toHaveAttribute('data-state', 'answered');
      await page.getByRole('button', { name: 'Close the chat' }).tap();
      await expect(page.getByTestId('talk')).toBeHidden();
      // The end of the page is not below it.
      await page.evaluate(() => scrollTo(0, document.documentElement.scrollHeight));
      const [end, now] = await Promise.all([page.getByTestId('license').boundingBox(), chat(page).boundingBox()]);
      expect(end.y + end.height).toBeLessThanOrEqual(now.y);
    });

    test('a question about a frequency leads to it', async ({ page, station }) => {
      await station.idle();
      await open(page, station);
      await page.getByRole('button', { name: /^Ask about/ }).first().tap();
      await expect(page.getByTestId('talk')).toBeVisible();
      await expect(page.getByTestId('about')).toContainText('MHz');
    });
  });
}
