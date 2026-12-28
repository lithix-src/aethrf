const { test, expect, open } = require('../fixture');

// The question box works like a terminal: Up brings back what was asked before.
test.use({ flags: ['-model=agent'] });

const field = (page) => page.getByRole('textbox', { name: 'Your question' });
const turns = (page) => page.getByTestId('turn');

async function ask(page, question, count) {
  await field(page).fill(question);
  await field(page).press('Enter');
  await expect(turns(page)).toHaveCount(count);
  await expect(turns(page).last()).toHaveAttribute('data-state', 'answered');
  await expect(field(page)).toHaveValue('');
}
async function press(page, key, value) {
  await field(page).press(key);
  await expect(field(page)).toHaveValue(value);
}

test('up and down go through earlier questions, and enter asks again', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station);
  await field(page).fill('Nothing was asked yet');
  await press(page, 'ArrowUp', 'Nothing was asked yet');
  await ask(page, 'First question', 1);
  await ask(page, 'Second question', 2);
  await ask(page, 'Second question', 3);

  await field(page).pressSequentially('half a thou');
  const before = traffic.requests.length;
  await press(page, 'ArrowUp', 'Second question');
  await press(page, 'ArrowUp', 'First question'); // The same question twice in a row counts once.
  await press(page, 'ArrowUp', 'First question');
  await field(page).pressSequentially(', changed');
  await press(page, 'ArrowDown', 'Second question');
  await press(page, 'ArrowUp', 'First question, changed');
  await press(page, 'ArrowDown', 'Second question');
  await press(page, 'ArrowDown', 'half a thou');
  await press(page, 'ArrowDown', 'half a thou');
  expect(traffic.requests.slice(before).filter((r) => r.method !== 'GET')).toEqual([]);

  await press(page, 'ArrowUp', 'Second question');
  await press(page, 'ArrowUp', 'First question, changed');
  await field(page).press('Enter');
  await expect(turns(page)).toHaveCount(4);
  await expect(turns(page).last()).toContainText('First question, changed');
  await expect(turns(page).last()).toHaveAttribute('data-state', 'answered');
  await press(page, 'ArrowUp', 'First question, changed');
  await press(page, 'ArrowUp', 'Second question');
  await press(page, 'ArrowUp', 'First question'); // What was asked is not what was changed later.
});

test('in a question of several lines the arrows move the cursor first', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  await ask(page, 'Earlier', 1);
  await field(page).fill('one\ntwo');
  await press(page, 'ArrowUp', 'one\ntwo');
  await press(page, 'ArrowUp', 'Earlier');
  await press(page, 'ArrowDown', 'one\ntwo');
  // A long line that the box breaks counts as several, too.
  const long = 'a word and '.repeat(20).trim();
  await field(page).fill(long);
  await press(page, 'ArrowUp', long);
  for (let i = 0; i < 8; i++) await field(page).press('ArrowUp');
  await expect(field(page)).toHaveValue('Earlier');
  await press(page, 'ArrowDown', long);
  // Selecting text with the arrows stays selecting.
  await field(page).fill('short');
  await press(page, 'Shift+ArrowUp', 'short');
});

test('earlier questions are there after a reload, and gone with their discussion', async ({ page, station }) => {
  await station.idle();
  await open(page, station);
  await ask(page, 'Only here', 1);
  await page.reload();
  await expect(page.getByTestId('earlier')).toBeVisible();
  await press(page, 'ArrowUp', 'Only here');
  await press(page, 'ArrowDown', '');
  await page.getByTestId('earlier').locator('summary').click();
  await page.getByRole('button', { name: 'Delete “Only here”' }).click();
  await page.getByRole('button', { name: 'Delete it' }).click();
  await expect(page.getByTestId('earlier')).toHaveCount(0);
  await press(page, 'ArrowUp', '');
  expect(await page.evaluate(() => JSON.stringify(localStorage))).not.toContain('Only here');
});
