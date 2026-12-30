const { test, expect, open } = require('../fixture');

// Scenarios AC and BN: the chat with the agent is in reach without scrolling.
test.use({ flags: ['-model=agent'] });

const chat = (page) => page.getByTestId('ask');
const field = (page) => page.getByRole('textbox', { name: 'Your question' });

test('on a computer the chat is next to the panels, whole, also far down the page', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  for (const [width, height] of [[1360, 900], [1920, 1080], [1280, 720]]) {
    await page.setViewportSize({ width, height });
    await expect(field(page)).toBeInViewport({ ratio: 1 });
    await expect(chat(page)).toBeInViewport({ ratio: 1 });
    const [talk, chart] = await Promise.all([chat(page).boundingBox(), page.getByTestId('spectrum').boundingBox()]);
    expect(talk.x).toBeGreaterThan(chart.x + chart.width);
  }
  await page.setViewportSize({ width: 1360, height: 900 });
  await page.evaluate(() => scrollTo(0, 900));
  await expect(chat(page)).toBeInViewport({ ratio: 1 });
  await expect(page.getByTestId('rail').getByRole('heading', { name: 'Receiver' })).toBeInViewport();
});

for (const [name, viewport] of [['a phone', { width: 390, height: 844 }], ['a tablet', { width: 820, height: 1180 }]]) {
  test.describe(`on ${name}`, () => {
    test.use({ viewport, hasTouch: true, isMobile: true });

    test('the chat is a bar at the bottom that opens, and closes again', async ({ page, station }) => {
      await station.idle();
      await open(page, station);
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

    test('a question about a frequency opens it', async ({ page, station }) => {
      await station.idle();
      await open(page, station);
      await page.getByRole('button', { name: /^Ask about/ }).first().tap();
      await expect(page.getByTestId('talk')).toBeVisible();
      await expect(page.getByTestId('about')).toContainText('MHz');
    });
  });
}
