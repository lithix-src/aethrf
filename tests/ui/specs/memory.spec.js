const { test, expect, open } = require('../fixture');

// What the local agent remembers is seen, corrected and deleted on the page.
test.use({ flags: ['-model=agent'] });

const memory = (page) => page.getByTestId('memory');
const notes = (page) => page.getByTestId('note');
async function ask(page, question, count) {
  await page.getByRole('textbox', { name: 'Your question' }).fill(question);
  await page.getByRole('textbox', { name: 'Your question' }).press('Enter');
  await expect(page.getByTestId('turn')).toHaveCount(count);
  await expect(page.getByTestId('turn').last()).toHaveAttribute('data-state', 'answered');
}
const unfold = async (page) => { await memory(page).locator('summary').click(); await expect(page.getByTestId('lately')).toContainText('last 7 days'); };

test('what someone asks it to remember is there after a reload, and can be corrected and deleted', async ({ page, station, traffic }) => {
  await station.idle();
  await open(page, station);
  await ask(page, 'Remember that the antenna is on the roof', 1);
  await expect(page.getByTestId('turn')).toContainText('the antenna is on the roof');
  await expect(page.getByTestId('turn')).toContainText('The model was not asked');
  await page.reload();
  await expect(memory(page)).not.toHaveAttribute('open', '');
  await unfold(page);
  await expect(notes(page)).toHaveCount(1);

  await memory(page).getByRole('textbox', { name: 'Something to remember' }).fill('I like jazz');
  await memory(page).getByRole('button', { name: 'Remember it' }).click();
  await expect(notes(page)).toHaveCount(2);
  await expect(memory(page).getByRole('textbox', { name: 'Something to remember' })).toHaveValue('');
  await memory(page).getByRole('button', { name: 'Correct “the antenna is on the roof”' }).click();
  await memory(page).getByRole('textbox', { name: 'Correct the note' }).fill('the antenna is in the attic');
  await memory(page).getByRole('button', { name: 'Keep it' }).click();
  await expect(notes(page).first()).toContainText('in the attic');
  await memory(page).getByRole('textbox', { name: 'Something to remember' }).fill('at 51.4779, -0.0015');
  await memory(page).getByRole('button', { name: 'Remember it' }).click();
  await expect(memory(page).getByRole('alert')).toContainText('position');

  await ask(page, 'What stands out?', 1);
  await expect(page.getByTestId('from-memory')).toContainText('2 notes');
  await ask(page, 'Forget that I like jazz', 2);
  await expect(notes(page)).toHaveCount(1); // The open card follows.
  await memory(page).getByRole('button', { name: /^Delete the note/ }).click();
  await expect(notes(page)).toHaveCount(0);
  expect(traffic.requests.filter((r) => r.method !== 'GET' && /jobs/.test(r.url))).toEqual([]);
});

test('all notes go only after a question, and the card fits a phone', async ({ page, station }) => {
  await station.idle();
  await page.setViewportSize({ width: 360, height: 740 });
  await open(page, station);
  await ask(page, 'Remember that the antenna is on the roof', 1);
  await ask(page, 'Remember that I like jazz', 2);
  await unfold(page);
  await expect(notes(page)).toHaveCount(2);
  expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(360);
  await memory(page).getByRole('button', { name: 'Delete all' }).click();
  await page.getByRole('button', { name: 'Not now' }).click();
  await expect(notes(page)).toHaveCount(2);
  await memory(page).getByRole('button', { name: 'Delete all' }).click();
  await page.getByRole('dialog').getByRole('button', { name: 'Delete all' }).click();
  await expect(notes(page)).toHaveCount(0);
});
